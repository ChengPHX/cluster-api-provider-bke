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

	"gopkg.openfuyao.cn/cluster-api-provider-bke/utils/annotation"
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
		nNode := getInitNode()
		NodeInfo(nNode)

		nNode.Hostname = initHostName
		NodeInfo(nNode)

		nNode.IP = initHostName
		NodeInfo(nNode)

		initNode := getInitNode()
		NodeRoleString(initNode)
		IsMasterNode(&initNode)
		IsWorkerNode(&initNode)
		IsEtcdNode(&initNode)
		GetBKENodesFromNodesStatus(initNodesStatus)

		// ConvertELBNodesToBKENodes
		bkenodeElb := bkenode.Nodes{{IP: initHostName}}
		ConvertELBNodesToBKENodes([]string{initHostName}, bkenodeElb)

		// GetNeedPushAgentNodes
		nbkeclusterpan := initBkeCluster.DeepCopy()
		GetNeedPushAgentNodes(nbkeclusterpan)

		nbkeclusterpan.Status.NodesStatus[0].StateCode = 193
		GetNeedPushAgentNodes(nbkeclusterpan)

		nbkeclusterpan.Status.NodesStatus[0].StateCode = 65
		GetNeedPushAgentNodes(nbkeclusterpan)

		nbkeclusterpan.Status.NodesStatus[0].StateCode = 2
		GetNeedPushAgentNodes(nbkeclusterpan)

		nbkeclusterpan.SetAnnotations(map[string]string{
			annotation.AppointmentAddNodesAnnotationKey: initHostName,
		})
		GetNeedPushAgentNodes(nbkeclusterpan)

		GetAgentPushedNodes(initBkeCluster)

		nbkecluster := initBkeCluster.DeepCopy()
		GetNeedInitEnvNodes(nbkecluster)

		nbkecluster.Status.NodesStatus[0].StateCode = 129
		GetNeedInitEnvNodes(nbkecluster)

		nbkecluster.Status.NodesStatus[0].StateCode = 65
		GetNeedInitEnvNodes(nbkecluster)

		nbkecluster.Status.NodesStatus[0].StateCode = 5
		GetNeedInitEnvNodes(nbkecluster)

		nbkecluster.SetAnnotations(map[string]string{
			annotation.AppointmentAddNodesAnnotationKey: nbkecluster.Status.NodesStatus[0].Node.IP,
		})
		nbkecluster.Status.NodesStatus[0].StateCode = 1
		GetNeedInitEnvNodes(nbkecluster)
	})
}

func TestPhaseUtil1(t *testing.T) {
	t.Run("Util1", func(t *testing.T) {

		GetNeedJoinNodes(initBkeCluster)

		// GetNeedJoinMasterNodes
		nbkeclusterjmn := initBkeCluster.DeepCopy()
		GetNeedJoinMasterNodes(nbkeclusterjmn)

		nbkeclusterjmn.Status.NodesStatus[0].StateCode = 193
		GetNeedJoinMasterNodes(nbkeclusterjmn)

		GetNeedJoinWorkerNodes(initBkeCluster)
		GetAppointmentAddNodes(initBkeCluster)

		// ComputeFinalAddNodes
		bkenodeCf := bkenode.Nodes{{IP: initHostName}}
		ComputeFinalAddNodes(bkenodeCf, bkenodeCf)

		GetNeedDeleteNodes(initBkeCluster)

		// GetNeedDeleteWorkerNodes
		nbkeclusterdwn := initBkeCluster.DeepCopy()
		GetNeedDeleteWorkerNodes(nbkeclusterdwn)

		nbkeclusterdwn.SetAnnotations(map[string]string{
			annotation.AppointmentDeletedNodesAnnotationKey: initHostName,
		})
		GetNeedDeleteWorkerNodes(nbkeclusterdwn)

		nbkeclusterdwn.Spec.ClusterConfig.Nodes[0].Hostname = initHostName
		GetNeedDeleteWorkerNodes(nbkeclusterdwn)

		// GetNeedDeleteMasterNodes
		nbkeclusterdmn := initBkeCluster.DeepCopy()
		GetNeedDeleteMasterNodes(nbkeclusterdmn)

		nbkeclusterdmn.SetAnnotations(map[string]string{
			annotation.AppointmentDeletedNodesAnnotationKey: initHostName,
		})
		GetNeedDeleteMasterNodes(nbkeclusterdmn)

		// GetAppointmentDeletedNodes
		nbkeclusterDeletedNodes := initBkeCluster.DeepCopy()
		GetAppointmentDeletedNodes(nbkeclusterDeletedNodes)

		nbkeclusterDeletedNodes.SetAnnotations(map[string]string{
			annotation.AppointmentDeletedNodesAnnotationKey: initHostName,
		})
		GetAppointmentDeletedNodes(nbkeclusterDeletedNodes)
	})
}

func TestPhaseUtil12(t *testing.T) {
	t.Run("Util2", func(t *testing.T) {

		// RemoveAppointmentDeletedNodes
		nbkeclusteramdd := initBkeCluster.DeepCopy()
		RemoveAppointmentDeletedNodes(nbkeclusteramdd, initHostName)

		nbkeclusteramdd.SetAnnotations(map[string]string{
			annotation.AppointmentDeletedNodesAnnotationKey: initHostName,
		})
		RemoveAppointmentDeletedNodes(nbkeclusteramdd, initHostName)

		ComputeFinalDeleteNodes(initBkeNodes, initBkeNodes)

		// GetNeedUpgradeNodes
		nbkeclusterun := initBkeCluster.DeepCopy()
		GetNeedUpgradeNodes(nbkeclusterun)

		nbkeclusterun.Status.KubernetesVersion = "v1.29.9"
		GetNeedUpgradeNodes(nbkeclusterun)

		nbkeclusterun.Status.KubernetesVersion = "v1.29-9"
		GetNeedUpgradeNodes(nbkeclusterun)

		nbkeclusterun.Status.KubernetesVersion = "v1.29.8"
		nbkeclusterun.Spec.ClusterConfig.Cluster.KubernetesVersion = "v1.29-9"
		GetNeedUpgradeNodes(nbkeclusterun)

		nbkeclusterun.Spec.ClusterConfig.Cluster.KubernetesVersion = "v1.29.9"
		nbkeclusterun.Status.NodesStatus[0].StateCode = 129
		GetNeedUpgradeNodes(nbkeclusterun)

		nbkeclusterun.Status.KubernetesVersion = "v1.29.9"
		GetNeedUpgradeNodes(nbkeclusterun)

		nbkeclusterun.Spec.ClusterConfig.Cluster.KubernetesVersion = "v1.29.8"
		GetNeedUpgradeNodes(nbkeclusterun)

		GetRemoteBKEConfigCM(initCxt, initClientset)
		MigrateBKEConfigCM(initCxt, initClient, initClientset)
		GetRemoteNodeByBKENode(initCxt, initClientset, confv1beta1.Node{})

		GetNeedUpgradeMasterNodes(initBkeCluster)
		GetNeedUpgradeWorkerNodes(initBkeCluster)
		GetNeedLoadBalanceNodes(initBkeCluster)
		GetBKEConfigCMData(initCxt, initClient)
		GetReadyBootstrapNodes(initBkeCluster)

		if _, err := GetClusterAPIClusterByBKECluster(initCxt, initClient, initBkeCluster); err != nil {
			t.Error(err)
		}
	})
}
