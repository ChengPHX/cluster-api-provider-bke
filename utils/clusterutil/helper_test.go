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
	confv1beta1 "gopkg.openfuyao.cn/bkecommon/cluster/api/v1beta1"
	bkenode "gopkg.openfuyao.cn/bkecommon/cluster/node"
	bkev1beta1 "gopkg.openfuyao.cn/cluster-api-provider-bke/api/v1beta1"
	"gopkg.openfuyao.cn/cluster-api-provider-bke/utils/annotation"
)

func TestClusterutil_helper(t *testing.T) {
	addonName := "test"
	bkeCluster := &bkev1beta1.BKECluster{
		ObjectMeta: metav1.ObjectMeta{
			Annotations: map[string]string{},
		},
		Spec: confv1beta1.BKEClusterSpec{
			ClusterConfig: &confv1beta1.BKEConfig{
				Cluster: confv1beta1.Cluster{
					ImageRepo: confv1beta1.Repo{
						Domain: "deploy.bocloud.k8s",
						Ip:     "10.10.21.61",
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
				Addons:      nil,
				CustomExtra: nil,
			},
		},
		Status: confv1beta1.BKEClusterStatus{
			Conditions: []confv1beta1.ClusterCondition{
				{
					Type:      bkev1beta1.ClusterAddonCondition,
					AddonName: addonName,
				},
			},
		},
	}

	t.Run("FullyControlled", func(t *testing.T) {
		bkeCluster.ObjectMeta.Annotations = map[string]string{
			annotation.KONKFullManagementClusterAnnotationKey: "true",
			bkecommon.BKEClusterFromAnnotationKey:             "true",
		}
		FullyControlled(bkeCluster)
	})
	t.Run("GetClusterType", func(t *testing.T) {
		bkeCluster.ObjectMeta.Annotations = map[string]string{}
		GetClusterType(bkeCluster)

		bkeCluster.ObjectMeta.Annotations = map[string]string{
			bkecommon.BKEClusterFromAnnotationKey: "bke",
		}
		GetClusterType(bkeCluster)
	})
	t.Run("ClusterInfoHasCollected", func(t *testing.T) {
		ClusterInfoHasCollected(bkeCluster)

		bkeCluster.ObjectMeta.Annotations = map[string]string{
			annotation.ClusterCollectdAnnotationKey: "agent",
		}
		ClusterInfoHasCollected(bkeCluster)

		bkeCluster.ObjectMeta.Annotations = map[string]string{
			annotation.ClusterCollectdAnnotationKey: "base",
		}
		ClusterInfoHasCollected(bkeCluster)
	})
	t.Run("MarkClusterBaseInfoCollected", func(t *testing.T) {
		bkeCluster.ObjectMeta.Annotations = map[string]string{
			annotation.ClusterCollectdAnnotationKey: "base",
		}
		MarkClusterBaseInfoCollected(bkeCluster)

		bkeCluster.ObjectMeta.Annotations = map[string]string{}
		MarkClusterBaseInfoCollected(bkeCluster)

		bkeCluster.ObjectMeta.Annotations = map[string]string{
			annotation.ClusterCollectdAnnotationKey: "agent",
		}
		MarkClusterBaseInfoCollected(bkeCluster)
	})
	t.Run("MarkClusterAgentInfoCollected", func(t *testing.T) {
		MarkClusterAgentInfoCollected(bkeCluster)

		bkeCluster.ObjectMeta.Annotations = map[string]string{
			annotation.ClusterCollectdAnnotationKey: "base",
		}
		MarkClusterAgentInfoCollected(bkeCluster)
	})
	t.Run("MarkClusterFullyControlled", func(t *testing.T) {
		MarkClusterFullyControlled(bkeCluster)
	})
}
