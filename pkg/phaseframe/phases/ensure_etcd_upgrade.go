/******************************************************************
 * Copyright (c) 2025 Bocloud Technologies Co., Ltd.
 * installer is licensed under Mulan PSL v2.
 * You can use this software according to the terms and conditions of the Mulan PSL v2.
 * You may obtain n copy of Mulan PSL v2 at:
 *          http://license.coscl.org.cn/MulanPSL2
 * THIS SOFTWARE IS PROVIDED ON AN "AS IS" BASIS, WITHOUT WARRANTIES OF ANY KIND,
 * EITHER EXPRESS OR IMPLIED, INCLUDING BUT NOT LIMITED TO NON-INFRINGEMENT,
 * MERCHANTABILITY OR FIT FOR A PARTICULAR PURPOSE.
 * See the Mulan PSL v2 for more details.
 ******************************************************************/

package phases

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/pkg/errors"
	"gopkg.openfuyao.cn/bkeagent/utils/mfutil"
	confv1beta1 "gopkg.openfuyao.cn/bkecommon/cluster/api/v1beta1"
	bkenode "gopkg.openfuyao.cn/bkecommon/cluster/node"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/util/wait"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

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
	// EnsureEtcdUpgradeName represents the phase name for etcd upgrade operations
	EnsureEtcdUpgradeName confv1beta1.BKEClusterPhase = "EnsureEtcdUpgrade"
	// PollImmeInternal is used to define internal time for wait.PollImmediate, 500ms
	PollImmeInternal = 500 * time.Millisecond
	// PollImmeTimeout is used to define timeout time for wait.PollImmediate, min
	PollImmeTimeout = 3 * time.Minute
)

const (
	// EtcdHealthCheckInterval defines the interval between etcd health check attempts
	EtcdHealthCheckInterval = 2 * time.Second
	// EtcdHealthCheckTimeout defines the maximum time to wait for etcd to become healthy
	EtcdHealthCheckTimeout = 5 * time.Minute
)

// EnsureEtcdUpgrade is a phase implementation that handles etcd upgrade operations.
// It manages the rolling upgrade of etcd components across cluster nodes,
// including backup, version verification, and health checks.
type EnsureEtcdUpgrade struct {
	phaseframe.BasePhase
}

// NewEnsureEtcdUpgrade creates a new EnsureEtcdUpgrade phase instance.
// It initializes the phase with the provided context and sets up the logger
// with the phase name.
func NewEnsureEtcdUpgrade(ctx *phaseframe.PhaseContext) phaseframe.Phase {
	ctx.Log.NormalLogger = l.Named(EnsureEtcdUpgradeName.String())
	base := phaseframe.NewBasePhase(ctx, EnsureEtcdUpgradeName)
	return &EnsureEtcdUpgrade{BasePhase: base}
}

// Execute performs the etcd upgrade phase execution.
// It orchestrates the reconciliation process for upgrading etcd components
// across the cluster nodes according to the specified version in the cluster configuration.
// Returns a ctrl.Result for requeueing if needed and any error encountered during execution.
func (e *EnsureEtcdUpgrade) Execute() (ctrl.Result, error) {
	return e.reconcileEtcdUpgrade()
}

// NeedExecute determines whether the etcd upgrade phase needs to be executed.
// It compares the old and new BKECluster configurations to check if the etcd version
// has changed and requires an upgrade operation.
// Returns true if upgrade is needed, false otherwise.
func (e *EnsureEtcdUpgrade) NeedExecute(old *bkev1beta1.BKECluster, new *bkev1beta1.BKECluster) bool {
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

	needUpgradeNodes, err := e.filterUpgradeableNodes(bkeCluster, log)
	if err != nil {
		return ctrl.Result{Requeue: true}, err
	}

	needBackupEtcd, backEtcdNode := e.determineBackupNode(bkeCluster, log)

	log.Info(constant.MasterUpgradingReason, "Start upgrade etcd nodes process, upgrade policy: rollingUpgrade")

	if err := e.upgradeNodes(c, bkeCluster, needUpgradeNodes, needBackupEtcd, backEtcdNode, log); err != nil {
		return ctrl.Result{}, err
	}

	return e.finalizeUpgrade(c, bkeCluster, log)
}

func (e *EnsureEtcdUpgrade) filterUpgradeableNodes(bkeCluster *bkev1beta1.BKECluster, log *bkev1beta1.BKELogger) (bkenode.Nodes, error) {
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
		return nil, errors.New("all the master node BKEAgent is not ready")
	}

	return needUpgradeNodes, nil
}

func (e *EnsureEtcdUpgrade) determineBackupNode(bkeCluster *bkev1beta1.BKECluster, log *bkev1beta1.BKELogger) (bool, confv1beta1.Node) {
	specNodes := bkenode.Nodes(bkeCluster.Spec.ClusterConfig.Nodes)
	etcdNodes := specNodes.Etcd()

	if etcdNodes.Length() == 0 {
		return false, confv1beta1.Node{}
	}

	backEtcdNode := etcdNodes[0]
	log.Info(constant.EtcdUpgradingReason, "backup etcd data to node %s", phaseutil.NodeInfo(backEtcdNode))
	return true, backEtcdNode
}

func (e *EnsureEtcdUpgrade) upgradeNodes(c client.Client, bkeCluster *bkev1beta1.BKECluster, nodes bkenode.Nodes, needBackup bool, backupNode confv1beta1.Node, log *bkev1beta1.BKELogger) error {
	for _, node := range nodes {
		if err := e.upgradeSingleNode(c, bkeCluster, node, needBackup, backupNode, log); err != nil {
			return err
		}
	}
	log.Info(constant.EtcdUpgradeSuccess, "upgrade all etcd success")
	return nil
}

func (e *EnsureEtcdUpgrade) upgradeSingleNode(c client.Client,
	bkeCluster *bkev1beta1.BKECluster, node confv1beta1.Node,
	needBackup bool, backupNode confv1beta1.Node, log *bkev1beta1.BKELogger) error {
	if skip, err := e.shouldSkipNode(bkeCluster, node, log); err != nil {
		return err
	} else if skip {
		return nil
	}

	if err := e.markNodeUpgrading(c, bkeCluster, node); err != nil {
		return err
	}

	if err := e.upgradeEtcd(needBackup, backupNode, node,
		bkeCluster.Spec.ClusterConfig.Cluster.EtcdVersion); err != nil {
		return e.handleUpgradeFailure(c, bkeCluster, node, err, log)
	}

	return e.markNodeUpgradeSuccess(c, bkeCluster, node)
}

func (e *EnsureEtcdUpgrade) shouldSkipNode(bkeCluster *bkev1beta1.BKECluster, node confv1beta1.Node, log *bkev1beta1.BKELogger) (bool, error) {
	version, err := e.getEtcdImageVersion(node)
	if err != nil {
		log.Error(constant.EtcdUpgradeFailed, "get remote cluster pod resource failed, err: %v", err)
		return false, errors.Errorf("get remote cluster pod resource failed, err: %v", err)
	}

	if version == bkeCluster.Spec.ClusterConfig.Cluster.EtcdVersion {
		log.Info(constant.EtcdUpgradeSuccess, "etcd %q is already the expected version %q,skip upgrade",
			phaseutil.NodeInfo(node), bkeCluster.Spec.ClusterConfig.Cluster.EtcdVersion)
		return true, nil
	}

	return false, nil
}

func (e *EnsureEtcdUpgrade) markNodeUpgrading(c client.Client, bkeCluster *bkev1beta1.BKECluster, node confv1beta1.Node) error {
	bkeCluster.SetNodeStateWithMessage(node.IP, bkev1beta1.EtcdUpgrading, "Upgrading")
	return mergecluster.SyncStatusUntilComplete(c, bkeCluster)
}

func (e *EnsureEtcdUpgrade) markNodeUpgradeSuccess(c client.Client, bkeCluster *bkev1beta1.BKECluster, node confv1beta1.Node) error {
	bkeCluster.SetNodeStateWithMessage(node.IP, bkev1beta1.EtcdUpgrading, "Upgrading success")
	return mergecluster.SyncStatusUntilComplete(c, bkeCluster)
}

func (e *EnsureEtcdUpgrade) handleUpgradeFailure(c client.Client, bkeCluster *bkev1beta1.BKECluster,
	node confv1beta1.Node, upgradeErr error, log *bkev1beta1.BKELogger) error {
	log.Error(constant.EtcdUpgradeFailed, "upgrade node %q failed: %v", phaseutil.NodeInfo(node), upgradeErr)
	bkeCluster.SetNodeStateWithMessage(node.IP, bkev1beta1.EtcdUpgradeFailed, upgradeErr.Error())
	if err := mergecluster.SyncStatusUntilComplete(c, bkeCluster); err != nil {
		return errors.Errorf("upgrade node %q failed: %v", phaseutil.NodeInfo(node), err)
	}
	return errors.Errorf("upgrade node %q failed: %v", phaseutil.NodeInfo(node), upgradeErr)
}

func (e *EnsureEtcdUpgrade) finalizeUpgrade(c client.Client, bkeCluster *bkev1beta1.BKECluster, log *bkev1beta1.BKELogger) (ctrl.Result, error) {
	bkeCluster.Status.EtcdVersion = bkeCluster.Spec.ClusterConfig.Cluster.EtcdVersion
	var patchFuncs []mergecluster.PatchFunc

	if err := mergecluster.SyncStatusUntilComplete(c, bkeCluster, patchFuncs...); err != nil {
		return ctrl.Result{}, errors.Errorf("failed to upgrade addon version, err: %v", err)
	}
	return ctrl.Result{}, nil
}

func (e *EnsureEtcdUpgrade) upgradeEtcd(needBackupEtcd bool,
	backEtcdNode confv1beta1.Node,
	node confv1beta1.Node,
	version string) error {
	ctx, c, bkeCluster, scheme, log := e.Ctx.Untie()

	upgrade := e.createUpgradeCommand(ctx, c, bkeCluster, scheme, node, needBackupEtcd, backEtcdNode)

	if err := e.executeUpgradeCommand(&upgrade, node, log); err != nil {
		return err
	}

	if err := e.waitForUpgradeComplete(&upgrade, bkeCluster, node, log); err != nil {
		return err
	}

	if err := e.waitForEtcdHealthCheck(ctx, node, version, log); err != nil {
		return err
	}

	log.Info(constant.EtcdUpgradingReason, "upgrade etcd %q success", phaseutil.NodeInfo(node))
	return nil
}

func (e *EnsureEtcdUpgrade) createUpgradeCommand(ctx context.Context, c client.Client,
	bkeCluster *bkev1beta1.BKECluster, scheme *runtime.Scheme,
	node confv1beta1.Node, needBackupEtcd bool, backEtcdNode confv1beta1.Node) command.Upgrade {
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

	return upgrade
}

func (e *EnsureEtcdUpgrade) executeUpgradeCommand(upgrade *command.Upgrade,
	node confv1beta1.Node, log *bkev1beta1.BKELogger) error {
	log.Info(constant.EtcdUpgradedReason, "start upgrade etcd %s", phaseutil.NodeInfo(node))

	if err := upgrade.New(); err != nil {
		log.Error(constant.EtcdUpgradeFailed, "upgrade etcd %q failed: %v", phaseutil.NodeInfo(node), err)
		return errors.Errorf("create upgrade command，etcd: %q failed: %v", phaseutil.NodeInfo(node), err)
	}

	return nil
}

func (e *EnsureEtcdUpgrade) waitForUpgradeComplete(upgrade *command.Upgrade,
	bkeCluster *bkev1beta1.BKECluster, node confv1beta1.Node,
	log *bkev1beta1.BKELogger) error {
	log.Info(constant.EtcdUpgradingReason, "wait upgrade etcd %s finish", phaseutil.NodeInfo(node))

	err, _, failedNodes := upgrade.Wait()
	if err != nil {
		log.Error(constant.EtcdUpgradeFailed, "wait upgrade command complete failed，"+
			"etcd: %q, err: %v", phaseutil.NodeInfo(node), err)
		return errors.Errorf("wait upgrade command complete failed，"+
			"etcd: %q, err: %v", phaseutil.NodeInfo(node), err)
	}

	if len(failedNodes) != 0 {
		log.Error(constant.EtcdUpgradeFailed, "upgrade etcd %q failed: %v", phaseutil.NodeInfo(node), err)
		commandErrs, err := phaseutil.LogCommandFailed(*upgrade.Command, failedNodes, log, constant.EtcdUpgradingReason)
		phaseutil.MarkNodeStatusByCommandErrs(bkeCluster, commandErrs)
		return errors.Errorf("upgrade etcd %q failed: %v", phaseutil.NodeInfo(node), err)
	}

	log.Info(constant.EtcdUpgradingReason, "upgrade etcd %q operation succeed", phaseutil.NodeInfo(node))
	return nil
}

func (e *EnsureEtcdUpgrade) waitForEtcdHealthCheck(ctx context.Context,
	node confv1beta1.Node, version string, log *bkev1beta1.BKELogger) error {
	log.Info(constant.EtcdUpgradingReason, "wait for etcd %q pass healthy check", phaseutil.NodeInfo(node))

	err := wait.PollWithContext(ctx, EtcdHealthCheckInterval, EtcdHealthCheckTimeout, func(ctx context.Context) (bool, error) {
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
