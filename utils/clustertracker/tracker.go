package clustertracker

import (
	confv1beta1 "gopkg.openfuyao.cn/bkecommon/cluster/api/v1beta1"
	
	bkev1beta1 "gopkg.openfuyao.cn/cluster-api-provider-bke/api/v1beta1"
	"gopkg.openfuyao.cn/cluster-api-provider-bke/utils/condition"
)

// AllowTrackerRemoteCluster 判断是否允许追踪远程集群
// 当集群暂停，删除，reset，agent切换监听状态为true时,加入节点时，不允许追踪
func AllowTrackerRemoteCluster(bkeCluster *bkev1beta1.BKECluster) bool {
	if bkeCluster == nil {
		return false
	}
	if bkeCluster.Spec.Pause || !bkeCluster.DeletionTimestamp.IsZero() || bkeCluster.Spec.Reset {
		return false
	}
	if condition.HasConditionStatus(bkev1beta1.SwitchBKEAgentCondition, bkeCluster, confv1beta1.ConditionTrue) {
		return false
	}
	if bkeCluster.Status.ClusterStatus == bkev1beta1.ClusterMasterScalingUp ||
		bkeCluster.Status.ClusterStatus == bkev1beta1.ClusterMasterScalingDown ||
		bkeCluster.Status.ClusterStatus == bkev1beta1.ClusterWorkerScalingUp ||
		bkeCluster.Status.ClusterStatus == bkev1beta1.ClusterWorkerScalingDown ||
		bkeCluster.Status.ClusterStatus == bkev1beta1.ClusterInitializing ||
		bkeCluster.Status.ClusterStatus == bkev1beta1.ClusterPaused ||
		bkeCluster.Status.ClusterStatus == bkev1beta1.ClusterUpgrading {
		return false
	}

	return condition.HasConditionStatus(bkev1beta1.TargetClusterReadyCondition, bkeCluster, confv1beta1.ConditionTrue)
}