package phases

import (
	"context"
	"fmt"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"strings"
	"time"

	"github.com/pkg/errors"
	"gopkg.openfuyao.cn/bkeagent/utils/mfutil"
	confv1beta1 "gopkg.openfuyao.cn/bkecommon/cluster/api/v1beta1"
	bkenode "gopkg.openfuyao.cn/bkecommon/cluster/node"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/wait"
	ctrl "sigs.k8s.io/controller-runtime"

	bkev1beta1 "gopkg.openfuyao.cn/cluster-api-provider-bke/api/v1beta1"
	"gopkg.openfuyao.cn/cluster-api-provider-bke/pkg/command"
	"gopkg.openfuyao.cn/cluster-api-provider-bke/pkg/kube"
	"gopkg.openfuyao.cn/cluster-api-provider-bke/pkg/mergecluster"
	"gopkg.openfuyao.cn/cluster-api-provider-bke/pkg/phaseframe"
	"gopkg.openfuyao.cn/cluster-api-provider-bke/pkg/phaseframe/phaseutil"
	"gopkg.openfuyao.cn/cluster-api-provider-bke/utils"
	"gopkg.openfuyao.cn/cluster-api-provider-bke/utils/constant"
	l "gopkg.openfuyao.cn/cluster-api-provider-bke/utils/log"
)

const (
	// etcd upgrade phase
	EnsureEtcdUpgradeName confv1beta1.BKEClusterPhase = "EnsureEtcdUpgrade"
	// PollImmeInternal is used to define internal time for wait.PollImmediate, 500ms
	PollImmeInternal = 500 * time.Millisecond
	// PollImmeTimeout is used to define timeout time for wait.PollImmediate, min
	PollImmeTimeout = 3 * time.Minute
)

type EnsureEtcdUpgrade struct {
	phaseframe.BasePhase
}

func NewEnsureEtcdUpgrade(ctx *phaseframe.PhaseContext) phaseframe.Phase {
	ctx.Log.NormalLogger = l.Named(EnsureEtcdUpgradeName.String())
	base := phaseframe.NewBasePhase(ctx, EnsureEtcdUpgradeName)
	return &EnsureEtcdUpgrade{BasePhase: base}
}

func (e *EnsureEtcdUpgrade) Execute() (_ ctrl.Result, err error) {
	return e.reconcileEtcdUpgrade()
}

func (e *EnsureEtcdUpgrade) NeedExecute(old *bkev1beta1.BKECluster, new *bkev1beta1.BKECluster) (needExecute bool) {
	if !e.BasePhase.DefaultNeedExecute(old, new) {
		return false
	}

	if old.Spec.ClusterConfig.Cluster.EtcdVersion == new.Spec.ClusterConfig.Cluster.EtcdVersion ||
		new.Spec.ClusterConfig.Cluster.EtcdVersion == new.Status.EtcdVersion {
		return false
	}

	e.SetStatus(bkev1beta1.PhaseWaiting)
	return true
}

func (e *EnsureEtcdUpgrade) reconcileEtcdUpgrade() (ctrl.Result, error) {
	_, _, bkeCluster, _, log := e.Ctx.Untie()
	if bkeCluster.Spec.ClusterConfig.Cluster.EtcdVersion != bkeCluster.Status.EtcdVersion {
		ret, err := e.rolloutUpgrade()
		if err != nil {
			return ret, err
		}
	}

	log.Info(constant.EtcdUpgradedReason, "etcd version same, not need to upgrade")
	return ctrl.Result{}, nil
}

func (e *EnsureEtcdUpgrade) rolloutUpgrade() (ctrl.Result, error) {
	_, c, bkeCluster, _, log := e.Ctx.Untie()

	needUpgradeNodes := bkenode.Nodes{}

	nodes := phaseutil.GetNeedUpgradeEtcds(bkeCluster)
	for _, node := range nodes {
		if !bkeCluster.GetNodeStateFlag(node.IP, bkev1beta1.NodeAgentReadyFlag) {
			log.Info(constant.EtcdUpgradingReason, "agent is not ready at node %s, skip upgrade", phaseutil.NodeInfo(node))
			continue
		}
		needUpgradeNodes = append(needUpgradeNodes, node)
	}

	if len(needUpgradeNodes) == 0 {
		log.Info(constant.EtcdUpgradingReason, "all the master node BKEAgent is not ready")
		return ctrl.Result{Requeue: true}, errors.New("all the master node BKEAgent is not ready")
	}

	specNodes := bkenode.Nodes(bkeCluster.Spec.ClusterConfig.Nodes)

	needBackupEtcd := false
	backEtcdNode := confv1beta1.Node{}
	etcdNodes := specNodes.Etcd()
	if etcdNodes.Length() != 0 {
		needBackupEtcd = true
		backEtcdNode = etcdNodes[0]
		log.Info(constant.EtcdUpgradingReason, "backup etcd data to node %s", phaseutil.NodeInfo(backEtcdNode))
	}

	// 对节点依次升级
	log.Info(constant.MasterUpgradingReason, "Start upgrade etcd nodes process, upgrade policy: rollingUpgrade")

	for _, node := range needUpgradeNodes {
		version, err := e.getEtcdImageVersion(node)
		if err != nil {
			log.Error(constant.EtcdUpgradeFailed, "get remote cluster pod resource failed, err: %v", err)
			return ctrl.Result{}, errors.Errorf("get remote cluster pod resource failed, err: %v", err)
		}
		// 已经是期望版本的节点不需要升级
		if version == bkeCluster.Spec.ClusterConfig.Cluster.EtcdVersion {
			log.Info(constant.EtcdUpgradeSuccess, "etcd %q is already the expected version %q,skip upgrade", phaseutil.NodeInfo(node), bkeCluster.Spec.ClusterConfig.Cluster.EtcdVersion)
			continue
		}

		// mark node as upgrading
		bkeCluster.SetNodeStateWithMessage(node.IP, bkev1beta1.EtcdUpgrading, "Upgrading")
		if err := mergecluster.SyncStatusUntilComplete(c, bkeCluster); err != nil {
			return ctrl.Result{}, err
		}

		if err := e.upgradeEtcd(needBackupEtcd, backEtcdNode, node, bkeCluster.Spec.ClusterConfig.Cluster.EtcdVersion); err != nil {
			// master node block until upgrade success
			log.Error(constant.EtcdUpgradeFailed, "upgrade node %q failed: %v", phaseutil.NodeInfo(node), err)
			bkeCluster.SetNodeStateWithMessage(node.IP, bkev1beta1.EtcdUpgradeFailed, err.Error())
			if err = mergecluster.SyncStatusUntilComplete(c, bkeCluster); err != nil {
				return ctrl.Result{}, errors.Errorf("upgrade node %q failed: %v", phaseutil.NodeInfo(node), err)
			}
			return ctrl.Result{}, errors.Errorf("upgrade node %q failed: %v", phaseutil.NodeInfo(node), err)
		}
		// mark node as upgrading success
		bkeCluster.SetNodeStateWithMessage(node.IP, bkev1beta1.EtcdUpgrading, "Upgrading success")
		if err := mergecluster.SyncStatusUntilComplete(c, bkeCluster); err != nil {
			return ctrl.Result{}, err
		}
	}
	log.Info(constant.EtcdUpgradeSuccess, "upgrade all etcd success")
	bkeCluster.Status.EtcdVersion = bkeCluster.Spec.ClusterConfig.Cluster.EtcdVersion

	patchFuncs := []mergecluster.PatchFunc{}

	if err := mergecluster.SyncStatusUntilComplete(c, bkeCluster, patchFuncs...); err != nil {
		return ctrl.Result{}, errors.Errorf("failed to upgrade addon version, err: %v", err)
	}
	return ctrl.Result{}, nil
}

func (e *EnsureEtcdUpgrade) upgradeEtcd(needBackupEtcd bool, backEtcdNode confv1beta1.Node, node confv1beta1.Node, version string) error {
	ctx, c, bkeCluster, scheme, log := e.Ctx.Untie()
	upgrade := command.Upgrade{
		BaseCommand: command.BaseCommand{
			Ctx:         ctx,
			NameSpace:   bkeCluster.Namespace,
			Client:      c,
			Scheme:      scheme,
			OwnerObj:    bkeCluster,
			ClusterName: bkeCluster.Name,
			Unique:      true,
		},
		Node:      &node,
		BKEConfig: bkeCluster.Name,
		Phase:     bkev1beta1.UpgradeEtcd,
	}

	if needBackupEtcd && node.IP == backEtcdNode.IP {
		upgrade.BackUpEtcd = true
	}

	log.Info(constant.EtcdUpgradedReason, "start upgrade etcd %s", phaseutil.NodeInfo(node))
	if err := upgrade.New(); err != nil {
		log.Error(constant.EtcdUpgradeFailed, "upgrade etcd %q failed: %v", phaseutil.NodeInfo(node), err)
		return errors.Errorf("create upgrade command，etcd: %q failed: %v", phaseutil.NodeInfo(node), err)
	}
	log.Info(constant.EtcdUpgradingReason, "wait upgrade etcd %s finish", phaseutil.NodeInfo(node))
	err, _, failedNodes := upgrade.Wait()
	if err != nil {
		log.Error(constant.EtcdUpgradeFailed, "wait upgrade command complete failed，etcd: %q, err: %v", phaseutil.NodeInfo(node), err)
		return errors.Errorf("wait upgrade command complete failed，etcd: %q, err: %v", phaseutil.NodeInfo(node), err)
	}
	if len(failedNodes) != 0 {
		log.Error(constant.EtcdUpgradeFailed, "upgrade etcd %q failed: %v", phaseutil.NodeInfo(node), err)
		commandErrs, err := phaseutil.LogCommandFailed(*upgrade.Command, failedNodes, log, constant.EtcdUpgradingReason)
		phaseutil.MarkNodeStatusByCommandErrs(bkeCluster, commandErrs)
		return errors.Errorf("upgrade etcd %q failed: %v", phaseutil.NodeInfo(node), err)
	}
	log.Info(constant.EtcdUpgradingReason, "upgrade etcd %q operation succeed", phaseutil.NodeInfo(node))

	// wait for etcd pass healthy check
	log.Info(constant.EtcdUpgradingReason, "wait for etcd %q pass healthy check", phaseutil.NodeInfo(node))
	err = wait.PollWithContext(ctx, 2*time.Second, 5*time.Minute, func(ctx context.Context) (bool, error) {
		if utils.CtxDone(ctx) {
			return false, nil
		}
		currentVersion, err := e.getEtcdImageVersion(node)
		if err != nil {
			return false, nil
		}
		if currentVersion != version {
			return false, nil
		}

		return true, nil
	})

	if err != nil {
		log.Error(constant.EtcdUpgradeFailed, "upgrade etcd %q failed: %v", phaseutil.NodeInfo(node), err)
		return errors.Errorf("wait for etcd %q pass healthy check failed: %v", phaseutil.NodeInfo(node), err)
	}
	log.Info(constant.EtcdUpgradingReason, "upgrade  etcd %q success", phaseutil.NodeInfo(node))
	return nil
}

// Extract the image version number from the pod
func (e *EnsureEtcdUpgrade) getEtcdImageVersion(node confv1beta1.Node) (string, error) {
	ctx, c, bkeCluster, _, _ := e.Ctx.Untie()
	clientSet, _, err := kube.GetTargetClusterClient(ctx, c, bkeCluster)
	if err != nil {
		return "", err
	}

	etcdPodName := kube.StaticPodName(mfutil.Etcd, node.Hostname)
	podClient := clientSet.CoreV1().Pods(metav1.NamespaceSystem)

	err = wait.PollImmediate(PollImmeInternal, PollImmeTimeout, func() (bool, error) {
		pod, err := podClient.Get(ctx, etcdPodName, metav1.GetOptions{})
		if err != nil {
			if apierrors.IsNotFound(err) {
				return false, nil
			}
			return false, err
		}

		if pod.Status.Phase != corev1.PodRunning {
			return false, nil
		}

		for _, condition := range pod.Status.Conditions {
			if condition.Type == corev1.PodReady && condition.Status == corev1.ConditionTrue {
				return true, nil
			}
		}

		return false, nil
	})
	if err != nil {
		return "", fmt.Errorf("failed waiting for etcd pod %s to be ready: %w", etcdPodName, err)
	}

	pod, err := podClient.Get(ctx, etcdPodName, metav1.GetOptions{})
	if err != nil {
		return "", err
	}

	for _, container := range pod.Spec.Containers {
		if container.Name == "etcd" {
			return extractVersionFromImage(container.Image), nil
		}
	}

	return "", errors.Errorf("etcd container not found in pod %s", etcdPodName)
}

// Extract the version number from the image string.
func extractVersionFromImage(image string) string {
	var version string
	parts := strings.Split(image, ":")
	if len(parts) > 1 {
		//return parts[len(parts)-1]
		version = parts[len(parts)-1]
	}

	if strings.Contains(version, "-") {
		parts = strings.Split(version, "-")
	} else {
		return version
	}

	if len(parts) > 1 {
		version = parts[len(parts)-1]
		return version
	}

	return "unknown"
}
