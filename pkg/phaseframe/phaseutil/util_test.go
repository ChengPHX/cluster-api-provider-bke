/*
 *
 * Copyright (c) 2025 Bocloud Technologies Co., Ltd.
 * installer is licensed under Mulan PSL v2.
 * You can use this software according to the terms and conditions of the Mulan PSL v2.
 * You may obtain n copy of Mulan PSL v2 at:
 *          http://license.coscl.org.cn/MulanPSL2
 * THIS SOFTWARE IS PROVIDED ON AN "AS IS" BASIS, WITHOUT WARRANTIES OF ANY KIND,
 * EITHER EXPRESS OR IMPLIED, INCLUDING BUT NOT LIMITED TO NON-INFRINGEMENT,
 * MERCHANTABILITY OR FIT FOR A PARTICULAR PURPOSE.
 * See the Mulan PSL v2 for more details.
 *
 */
package phaseutil

import (
	"testing"

	confv1beta1 "gopkg.openfuyao.cn/bkecommon/cluster/api/v1beta1"
	bkenode "gopkg.openfuyao.cn/bkecommon/cluster/node"
	
	"gopkg.openfuyao.cn/cluster-api-provider-bke/utils/constant"
)

var initNodesStatus = confv1beta1.NodesStates{
	{
		State:     constant.NodeBootStrapFailedReason,
		StateCode: 1,
	},
}
var initBkeNodes = bkenode.Nodes{}

func TestPhaseUtil(t *testing.T) {
	t.Run("Util", func(t *testing.T) {

		NodeInfo(initNode)
		NodeRoleString(initNode)
		IsMasterNode(&initNode)
		IsWorkerNode(&initNode)
		IsEtcdNode(&initNode)
		GetBKENodesFromNodesStatus(initNodesStatus)
		ConvertELBNodesToBKENodes([]string{}, initBkeNodes)
		GetNeedPushAgentNodes(initBkeCluster)
		GetAgentPushedNodes(initBkeCluster)
		GetNeedInitEnvNodes(initBkeCluster)
		GetNeedJoinNodes(initBkeCluster)
		GetNeedJoinMasterNodes(initBkeCluster)
		GetNeedJoinWorkerNodes(initBkeCluster)
		GetAppointmentAddNodes(initBkeCluster)
		ComputeFinalAddNodes(initBkeNodes, initBkeNodes)
		GetNeedDeleteNodes(initBkeCluster)
		GetNeedDeleteWorkerNodes(initBkeCluster)
		GetNeedDeleteMasterNodes(initBkeCluster)
		GetAppointmentDeletedNodes(initBkeCluster)
		RemoveAppointmentDeletedNodes(initBkeCluster, initHostName)
		ComputeFinalDeleteNodes(initBkeNodes, initBkeNodes)
		GetNeedUpgradeNodes(initBkeCluster)
		GetNeedUpgradeMasterNodes(initBkeCluster)
		GetNeedUpgradeWorkerNodes(initBkeCluster)
		GetNeedLoadBalanceNodes(initBkeCluster)
		GetBKEConfigCMData(initCxt, initClient)
		//GetRemoteBKEConfigCM(initCxt, initMgr.GetClient())
		//MigrateBKEConfigCM(initCxt, initMgr.GetClient())
		//GetRemoteNodeByBKENode(initCxt, initBkeNodes)
		GetReadyBootstrapNodes(initBkeCluster)

		if _, err := GetClusterAPIClusterByBKECluster(initCxt, initClient, initBkeCluster); err != nil {
			t.Error(err)
		}
	})
}
