package phases

import (
	"go/version"
	"strings"

	confv1beta1 "gopkg.openfuyao.cn/bkecommon/cluster/api/v1beta1"
	bkev1beta1 "gopkg.openfuyao.cn/cluster-api-provider-bke/api/v1beta1"
	"gopkg.openfuyao.cn/cluster-api-provider-bke/pkg/kube"
	"gopkg.openfuyao.cn/cluster-api-provider-bke/pkg/phaseframe"
	ctrl "sigs.k8s.io/controller-runtime"
)

const (
	EnsurePatchName confv1beta1.BKEClusterPhase = "EnsurePatch"
)

type EnsurePatch struct {
	phaseframe.BasePhase
	remoteClient kube.RemoteKubeClient
}

func NewEnsurePatch(ctx *phaseframe.PhaseContext) phaseframe.Phase {
	base := phaseframe.NewBasePhase(ctx, EnsurePatchName)
	return &EnsurePatch{BasePhase: base}
}

// Execute 执行具体的升级操作
func (e *EnsurePatch) Execute() (_ ctrl.Result, err error) {
	return ctrl.Result{}, nil
}

func (e *EnsurePatch) isNewClusterCreate(old *bkev1beta1.BKECluster, new *bkev1beta1.BKECluster) bool {
	if new.Status.OpenfuyaoVersion != "" { // 已经写入到Status中，说明已经安装了
		return false
	}
	openFuyaoVersion := new.Spec.ClusterConfig.Cluster.OpenfuyaoVersion
	if len(openFuyaoVersion) > 0 && openFuyaoVersion[0] == 'v' {
		openFuyaoVersion = openFuyaoVersion[1:]
	}

	if version.IsValid(openFuyaoVersion) {
		parts := strings.Split(openFuyaoVersion, ".")
		if len(parts) == 3 { // 直接安装的补丁版本
			return true
		}
	}
	return false
}

// NeedExecute 这个阶段，只有在初始新建补丁版本时才需要执行，如何判断是初始新建补丁版本？old为空，new中openFuyao version带小版本
func (e *EnsurePatch) NeedExecute(old *bkev1beta1.BKECluster, new *bkev1beta1.BKECluster) (needExecute bool) {
	if !e.BasePhase.DefaultNeedExecute(old, new) {
		return false
	}
	if !e.isNewClusterCreate(old, new) {
		return false
	}
	e.SetStatus(bkev1beta1.PhaseWaiting)
	return true
}
