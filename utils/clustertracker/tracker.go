/******************************************************************
 * Copyright (c) 2024 Bocloud Technologies Co., Ltd.
 * installer is licensed under Mulan PSL v2.
 * You can use this software according to the terms and conditions of the Mulan PSL v2.
 * You may obtain n copy of Mulan PSL v2 at:
 *          http://license.coscl.org.cn/MulanPSL2
 * THIS SOFTWARE IS PROVIDED ON AN "AS IS" BASIS, WITHOUT WARRANTIES OF ANY KIND,
 * EITHER EXPRESS OR IMPLIED, INCLUDING BUT NOT LIMITED TO NON-INFRINGEMENT,
 * MERCHANTABILITY OR FIT FOR A PARTICULAR PURPOSE.
 * See the Mulan PSL v2 for more details.
 ******************************************************************/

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

	// 检查集群基本状态
	if isClusterInInvalidState(bkeCluster) {
		return false
	}

	// 检查集群操作状态
	if isClusterInOperationState(bkeCluster) {
		return false
	}

	return condition.HasConditionStatus(bkev1beta1.TargetClusterReadyCondition, bkeCluster, confv1beta1.ConditionTrue)
}

// isClusterInInvalidState 检查集群是否处于无效状态（暂停、删除中、重置中）
func isClusterInInvalidState(bkeCluster *bkev1beta1.BKECluster) bool {
	return bkeCluster.Spec.Pause ||
		!bkeCluster.DeletionTimestamp.IsZero() ||
		bkeCluster.Spec.Reset ||
		condition.HasConditionStatus(bkev1beta1.SwitchBKEAgentCondition, bkeCluster, confv1beta1.ConditionTrue)
}

// isClusterInOperationState 检查集群是否处于操作状态（扩缩容、初始化、暂停、升级中）
func isClusterInOperationState(bkeCluster *bkev1beta1.BKECluster) bool {
	// 定义不允许追踪的集群状态集合
	invalidStates := map[confv1beta1.ClusterStatus]bool{
		bkev1beta1.ClusterMasterScalingUp:   true,
		bkev1beta1.ClusterMasterScalingDown: true,
		bkev1beta1.ClusterWorkerScalingUp:   true,
		bkev1beta1.ClusterWorkerScalingDown: true,
		bkev1beta1.ClusterInitializing:      true,
		bkev1beta1.ClusterPaused:            true,
		bkev1beta1.ClusterUpgrading:         true,
	}

	return invalidStates[bkeCluster.Status.ClusterStatus]
}
