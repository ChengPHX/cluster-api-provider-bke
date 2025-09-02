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
package clusterutil

import (
	"testing"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"gopkg.openfuyao.cn/bkecommon"
	bkenode "gopkg.openfuyao.cn/bkecommon/cluster/node"

	confv1beta1 "gopkg.openfuyao.cn/bkecommon/cluster/api/v1beta1"

	"gopkg.openfuyao.cn/cluster-api-provider-bke/utils/annotation"

	bkev1beta1 "gopkg.openfuyao.cn/cluster-api-provider-bke/api/v1beta1"
)

var initAddonName = "test"
var initBkeCluster = &bkev1beta1.BKECluster{
	ObjectMeta: metav1.ObjectMeta{
		Annotations: map[string]string{},
	},
	Spec: confv1beta1.BKEClusterSpec{
		ClusterConfig: &confv1beta1.BKEConfig{
			Cluster: confv1beta1.Cluster{
				ImageRepo: confv1beta1.Repo{
					Domain: "deploy.bocloud.k8s",
					//Ip:     "10.10.21.61",
					Port:   "40443",
					Prefix: "kubernetes",
				},
				KubernetesVersion: "v1.23.17",
			},
			Nodes: []confv1beta1.Node{
				{
					Hostname: "cluster",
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
		Conditions: []confv1beta1.ClusterCondition{
			{
				Type:      bkev1beta1.ClusterAddonCondition,
				AddonName: initAddonName,
			},
		},
	},
}

func TestClusterutilHelperFullyControlled(t *testing.T) {

	t.Run("FullyControlled", func(t *testing.T) {
		initBkeCluster.ObjectMeta.Annotations = map[string]string{
			annotation.KONKFullManagementClusterAnnotationKey: "true",
			bkecommon.BKEClusterFromAnnotationKey:             "true",
		}
		FullyControlled(initBkeCluster)
	})
}
func TestClusterutilHelperGetClusterType(t *testing.T) {
	t.Run("GetClusterType", func(t *testing.T) {
		initBkeCluster.ObjectMeta.Annotations = map[string]string{}
		GetClusterType(initBkeCluster)

		initBkeCluster.ObjectMeta.Annotations = map[string]string{
			bkecommon.BKEClusterFromAnnotationKey: "bke",
		}
		GetClusterType(initBkeCluster)
	})
}
func TestClusterutilHelperClusterInfoHasCollected(t *testing.T) {
	t.Run("ClusterInfoHasCollected", func(t *testing.T) {
		ClusterInfoHasCollected(initBkeCluster)

		initBkeCluster.ObjectMeta.Annotations = map[string]string{
			annotation.ClusterCollectdAnnotationKey: "agent",
		}
		ClusterInfoHasCollected(initBkeCluster)

		initBkeCluster.ObjectMeta.Annotations = map[string]string{
			annotation.ClusterCollectdAnnotationKey: "base",
		}
		ClusterInfoHasCollected(initBkeCluster)
	})
}
func TestClusterutilHelperMarkClusterBaseInfoCollected(t *testing.T) {
	t.Run("MarkClusterBaseInfoCollected", func(t *testing.T) {
		initBkeCluster.ObjectMeta.Annotations = map[string]string{
			annotation.ClusterCollectdAnnotationKey: "base",
		}
		MarkClusterBaseInfoCollected(initBkeCluster)

		initBkeCluster.ObjectMeta.Annotations = map[string]string{}
		MarkClusterBaseInfoCollected(initBkeCluster)

		initBkeCluster.ObjectMeta.Annotations = map[string]string{
			annotation.ClusterCollectdAnnotationKey: "agent",
		}
		MarkClusterBaseInfoCollected(initBkeCluster)
	})
}
func TestClusterutilHelperMarkClusterAgentInfoCollected(t *testing.T) {
	t.Run("MarkClusterAgentInfoCollected", func(t *testing.T) {
		MarkClusterAgentInfoCollected(initBkeCluster)

		initBkeCluster.ObjectMeta.Annotations = map[string]string{
			annotation.ClusterCollectdAnnotationKey: "base",
		}
		MarkClusterAgentInfoCollected(initBkeCluster)
	})
}

func TestClusterutilHelperMarkClusterFullyControlled(t *testing.T) {
	t.Run("MarkClusterFullyControlled", func(t *testing.T) {
		MarkClusterFullyControlled(initBkeCluster)
	})
}
