package phases

import (
	"fmt"
	"regexp"

	confv1beta1 "gopkg.openfuyao.cn/bkecommon/cluster/api/v1beta1"
	bkenode "gopkg.openfuyao.cn/bkecommon/cluster/node"
	bkev1beta1 "gopkg.openfuyao.cn/cluster-api-provider-bke/api/v1beta1"
	"gopkg.openfuyao.cn/cluster-api-provider-bke/pkg/command"
	"gopkg.openfuyao.cn/cluster-api-provider-bke/pkg/kube"
	"gopkg.openfuyao.cn/cluster-api-provider-bke/pkg/phaseframe"
	"gopkg.openfuyao.cn/cluster-api-provider-bke/pkg/phaseframe/phaseutil"
	"gopkg.openfuyao.cn/cluster-api-provider-bke/utils"
	"gopkg.openfuyao.cn/cluster-api-provider-bke/utils/clusterutil"
	"gopkg.openfuyao.cn/cluster-api-provider-bke/utils/constant"
	ctrl "sigs.k8s.io/controller-runtime"
)

const (
	EnsureConatinerdPatchName confv1beta1.BKEClusterPhase = "EnsureConatinerdPatch"
)

type EnsureContainerdPatch struct {
	phaseframe.BasePhase
}

func NewEnsureContainerdPatch(ctx *phaseframe.PhaseContext) phaseframe.Phase {
	base := phaseframe.NewBasePhase(ctx, EnsureConatinerdPatchName)
	return &EnsureContainerdPatch{BasePhase: base}
}

// Execute 执行具体的升级操作
func (e *EnsureContainerdPatch) Execute() (_ ctrl.Result, err error) {
	return e.rolloutContainerd()
}

func (e *EnsureContainerdPatch) getCommand() *command.ENV {
	ctx, c, bkeCluster, scheme, log := e.Ctx.Untie()
	nodes := phaseutil.GetNeedInitEnvNodes(bkeCluster)
	exceptEnvNodes := bkenode.Nodes{}
	for _, node := range nodes {
		if !bkeCluster.GetNodeStateFlag(node.IP, bkev1beta1.NodeAgentReadyFlag) {
			continue
		}
		exceptEnvNodes = append(exceptEnvNodes, node)
		bkeCluster.SetNodeStateWithMessage(node.IP, bkev1beta1.NodeInitializing, "Initializing node env")
	}

	if exceptEnvNodes.Length() == 0 {
		log.Info("k8sContainerdReset", "No more node need to init env")
		return nil
	}
	var extra []string
	var extraHosts []string
	if clusterutil.AvailableLoadBalancerEndPoint(bkeCluster.Spec.ControlPlaneEndpoint, bkeCluster.Spec.ClusterConfig.Nodes) {
		extra = append(extra, bkeCluster.Spec.ControlPlaneEndpoint.Host)
		extraHosts = append(extraHosts, fmt.Sprintf("%s:%s", constant.MasterHADomain, bkeCluster.Spec.ControlPlaneEndpoint.Host))
	}
	ingressVip, _ := clusterutil.GetIngressConfig(bkeCluster.Spec.ClusterConfig.Addons)
	if ingressVip != "" && ingressVip != bkeCluster.Spec.ControlPlaneEndpoint.Host {
		extra = append(extra, ingressVip)
	}
	timeOut, err := phaseutil.GetBootTimeOut(bkeCluster)
	if err != nil {
		log.Warn("k8sContainerdReset", "Get boot timeout failed. err: %v", err)
	}
	return &command.ENV{
		BaseCommand: command.BaseCommand{
			Ctx:             ctx,
			NameSpace:       bkeCluster.Namespace,
			Client:          c,
			Scheme:          scheme,
			OwnerObj:        bkeCluster,
			ClusterName:     bkeCluster.Name,
			Unique:          true,
			RemoveAfterWait: true,
			WaitTimeout:     timeOut,
		},
		Nodes:         exceptEnvNodes,
		BkeConfigName: bkeCluster.Name,
		Extra:         extra,
		ExtraHosts:    extraHosts,
		DryRun:        bkeCluster.Spec.DryRun,
		DeepRestore:   false,
	}
}

func (e *EnsureContainerdPatch) resetContainerd() error {
	_, _, _, _, log := e.Ctx.Untie()
	envCommand := e.getCommand()
	if envCommand == nil {
		return fmt.Errorf("new containerd command fail")
	}
	if err := envCommand.NewConatinerdReset(); err != nil {
		errInfo := fmt.Sprintf("failed to create k8s containerd reset: %v", err)
		log.Error(constant.MasterUpgradeFailedReason, errInfo)
		return err
	}

	log.Info(constant.MasterUpgradeFailedReason, "Waiting for the k8s containerd reset to complete")
	err, successNodes, failedNodes := envCommand.Wait()
	if err != nil || len(failedNodes) > 0 {
		errInfo := fmt.Sprintf("failed to reset k8s containerd: %d/%d", len(successNodes), len(failedNodes)+len(successNodes))
		log.Error(constant.MasterUpgradeFailedReason, errInfo)
		return err
	}
	return nil
}

func (e *EnsureContainerdPatch) redeployContainerd() error {
	_, _, _, _, log := e.Ctx.Untie()
	envCommand := e.getCommand()
	if envCommand == nil {
		return fmt.Errorf("new containerd command fail")
	}
	if err := envCommand.NewConatinerdRedeploy(); err != nil {
		errInfo := fmt.Sprintf("failed to create k8s containerd redeploy: %v", err)
		log.Error(constant.MasterUpgradeFailedReason, errInfo)
		return err
	}

	log.Info(constant.MasterUpgradeFailedReason, "Waiting for the k8s containerd redeploy to complete")
	err, successNodes, failedNodes := envCommand.Wait()
	if err != nil || len(failedNodes) > 0 {
		errInfo := fmt.Sprintf("failed to redeploy k8s containerd: %d/%d", len(successNodes), len(failedNodes)+len(successNodes))
		log.Error(constant.MasterUpgradeFailedReason, errInfo)
		return err
	}
	return nil
}

func (e *EnsureContainerdPatch) rolloutContainerd() (ctrl.Result, error) {
	err := e.resetContainerd()
	if err != nil {
		return ctrl.Result{}, err
	}
	err = e.redeployContainerd()
	if err != nil {
		return ctrl.Result{}, err
	}
	return ctrl.Result{}, nil
}

func (e *EnsureContainerdPatch) isContainerdNeedUpgrade() bool {
	ctx, c, bkeCluster, _, log := e.Ctx.Untie()
	openFuyaoVersion := bkeCluster.Spec.ClusterConfig.Cluster.OpenfuyaoVersion
	remoteClient, err := kube.NewRemoteClientByBKECluster(ctx, c, bkeCluster)
	if err != nil {
		log.Error(constant.ContainerdUpgradeFailed, "get remote client for BKECluster %q failed", utils.ClientObjNS(bkeCluster))
		return false
	}
	clientSet, _ := remoteClient.KubeClient()
	config, err := phaseutil.GetRemoteBKEConfigCM(ctx, clientSet)
	if err != nil {
		log.Error(constant.ContainerdUpgradeFailed, "failed to get BKECluster %q remote cluster bke-config cm, err: %v", utils.ClientObjNS(bkeCluster), err)
		return false
	}
	log.Info(constant.ContainerdUpgrade, "get patch config file: %v", config.Data[openFuyaoVersion])
	cfg, err := phaseutil.GetPatchConfig(config.Data[openFuyaoVersion])
	if err != nil {
		return false
	}

	if bkeCluster.Spec.ClusterConfig.Cluster.ContainerdVersion != cfg.ContainerdVersion {
		oldContainerd := bkeCluster.Spec.ClusterConfig.CustomExtra["containerd"]
		re := regexp.MustCompile(`\d+\.\d+\.\d+`)
		newContainerd := re.ReplaceAllString(oldContainerd, cfg.ContainerdVersion)
		bkeCluster.Spec.ClusterConfig.CustomExtra["containerd"] = newContainerd
		return true
	}
	return false
}

// NeedExecute 这个阶段，只有在初始新建补丁版本时才需要执行，如何判断是初始新建补丁版本？old为空，new中openFuyao version带小版本
func (e *EnsureContainerdPatch) NeedExecute(old *bkev1beta1.BKECluster, new *bkev1beta1.BKECluster) (needExecute bool) {
	if !e.BasePhase.DefaultNeedExecute(old, new) {
		return false
	}
	if !e.isContainerdNeedUpgrade() {
		return false
	}
	e.SetStatus(bkev1beta1.PhaseWaiting)
	return true
}
