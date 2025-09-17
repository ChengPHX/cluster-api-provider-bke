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

package statusmanage

import (
	"os"
	"testing"

	confv1beta1 "gopkg.openfuyao.cn/bkecommon/cluster/api/v1beta1"
	bkenode "gopkg.openfuyao.cn/bkecommon/cluster/node"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	bkev1beta1 "gopkg.openfuyao.cn/cluster-api-provider-bke/api/v1beta1"
	"gopkg.openfuyao.cn/cluster-api-provider-bke/utils/annotation"
)

func TestStatusManager(t *testing.T) {
	hostName, err := os.Hostname()
	if err != nil {
		t.Log(err)
	}
	role := []string{bkenode.MasterWorkerNodeRole, bkenode.EtcdNodeRole}

	bkeCluster := &bkev1beta1.BKECluster{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "test",
			Namespace: "kube-system",
			Annotations: map[string]string{
				annotation.StatusRecordAnnotationKey: "true",
			},
		},
		Spec: confv1beta1.BKEClusterSpec{
			ClusterConfig: &confv1beta1.BKEConfig{
				Nodes: []confv1beta1.Node{
					{Hostname: hostName, Port: "1122", Role: role},
				},
			},
		},
		Status: confv1beta1.BKEClusterStatus{
			ClusterStatus: confv1beta1.ClusterStatus(bkev1beta1.ClusterAPIObjCondition),
			NodesStatus: confv1beta1.NodesStates{
				{
					State: bkev1beta1.NodeInitializing,
					Node: confv1beta1.Node{
						IP: hostName,
					},
					StateCode: 257,
				},
			},
		},
	}
	sm := &StatusManager{}
	t.Run("ConfigurationFlag", func(t *testing.T) {
		sm = NewStatusManager()

		nclusterforstatus := bkeCluster.DeepCopy()
		nclusterforstatus.Status.ClusterStatus = confv1beta1.ClusterStatus(bkev1beta1.ClusterPauseFailed)
		nclusterforstatus.Status.NodesStatus[0].State = confv1beta1.NodeStates(bkev1beta1.NodeInitFailed)
		sm.SetStatus(nclusterforstatus)
		nclusterforstatus.Status.ClusterHealthState = confv1beta1.ClusterHealthState(bkev1beta1.PhaseFailed)
		sm.SetStatus(nclusterforstatus)
		nclusterforstatus.SetAnnotations(map[string]string{})
		sm.SetStatus(nclusterforstatus)

		sm.GetCtrlResult(bkeCluster)
		ncluster := bkeCluster.DeepCopy()
		ncluster.SetName("")
		sm.GetCtrlResult(ncluster)

		ncluster.Status.ClusterStatus = bkev1beta1.ClusterPaused
		sm.GetCtrlResult(ncluster)

		sm.GetNodesResult(bkeCluster, hostName)

		nbkecluster := bkeCluster.DeepCopy()

		sm.GetNodesResult(nbkecluster, "127.0.0.100")

		//sm.RemoveSingleNodeStatusCache(nbkecluster, "22222222222")
		sm.RemoveSingleNodeStatusCache(nbkecluster, hostName)

		sm.RemoveClusterStatusManagerCache(bkeCluster)

		sm.GetNodesResult(nbkecluster, "127.0.0.101")

		sm.RemoveBKEClusterStatusCache(bkeCluster)
		sm.RemoveNodesStatusCache(bkeCluster)

		sm.RemoveSingleNodeStatusCache(nbkecluster, hostName)
	})
}
