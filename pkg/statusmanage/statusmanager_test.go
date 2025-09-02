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

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	
	bkenode "gopkg.openfuyao.cn/bkecommon/cluster/node"

	confv1beta1 "gopkg.openfuyao.cn/bkecommon/cluster/api/v1beta1"

	"gopkg.openfuyao.cn/cluster-api-provider-bke/utils/annotation"

	bkev1beta1 "gopkg.openfuyao.cn/cluster-api-provider-bke/api/v1beta1"
)

func TestStatusManager(t *testing.T) {
	hostName, err := os.Hostname()
	if err != nil {
		t.Log(err)
	}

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
					{
						Hostname: "localhost",
						Port:     "22",
						Role: []string{
							bkenode.MasterWorkerNodeRole,
							bkenode.EtcdNodeRole,
						},
					},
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
					StateCode: 1,
				},
			},
		},
	}
	sm := &StatusManager{}
	t.Run("ConfigurationFlag", func(t *testing.T) {
		sm = NewStatusManager()
		sm.SetStatus(bkeCluster)

		sm.RemoveClusterStatusManagerCache(bkeCluster)

		sm.GetNodesResult(bkeCluster, hostName)
		sm.GetCtrlResult(bkeCluster)
		sm.RemoveBKEClusterStatusCache(bkeCluster)
		sm.RemoveNodesStatusCache(bkeCluster)
		sm.RemoveSingleNodeStatusCache(bkeCluster, hostName)
	})
}
