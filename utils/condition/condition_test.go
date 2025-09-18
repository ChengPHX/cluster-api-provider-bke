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

package condition

import (
	"testing"

	bkecommonv1beta1 "gopkg.openfuyao.cn/bkecommon/cluster/api/v1beta1"
	bkenode "gopkg.openfuyao.cn/bkecommon/cluster/node"

	bkev1beta1 "gopkg.openfuyao.cn/cluster-api-provider-bke/api/v1beta1"
)

var (
	addonName     = "test"
	imageRepoPort = "40443"
	cluster       = &bkev1beta1.BKECluster{
		Spec: bkecommonv1beta1.BKEClusterSpec{
			ClusterConfig: &bkecommonv1beta1.BKEConfig{
				Cluster: bkecommonv1beta1.Cluster{
					ImageRepo: bkecommonv1beta1.Repo{
						Domain: "deploy.bocloud.k8s",
						Port:   imageRepoPort,
						Prefix: "kubernetes",
					},
					KubernetesVersion: "v1.23.17",
				},
				Nodes: []bkecommonv1beta1.Node{
					{
						Hostname: "cluster",
						Port:     "1122",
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
		Status: bkecommonv1beta1.BKEClusterStatus{
			Conditions: []bkecommonv1beta1.ClusterCondition{
				{
					Type:      bkev1beta1.ClusterAddonCondition,
					AddonName: addonName,
				},
			},
		},
	}
	cct    = bkev1beta1.ClusterAddonCondition
	cs     = bkecommonv1beta1.ConditionStatus("complate")
	reason = ""
)

func TestConditionConditionMark(t *testing.T) {

	t.Run("ConditionMark", func(t *testing.T) {
		newClusterConditionMark := cluster.DeepCopy()
		ConditionMark(newClusterConditionMark, cct, cs, reason, reason)
	})
}
func TestConditionAddonConditionMark(t *testing.T) {

	t.Run("AddonConditionMark", func(t *testing.T) {
		newClusterAddonConditionMark := cluster.DeepCopy()

		AddonConditionMark(newClusterAddonConditionMark, cct, cs, reason, reason, addonName)

		newClusterAddonConditionMark.Status.Conditions = nil
		AddonConditionMark(newClusterAddonConditionMark, cct, cs, reason, reason, addonName)

	})
}
func TestConditionHasConditionStatus(t *testing.T) {

	t.Run("HasConditionStatus", func(t *testing.T) {

		newClusterHasConditionStatus := cluster.DeepCopy()
		HasConditionStatus(cct, newClusterHasConditionStatus, cs)

		newClusterHasConditionStatus.Status.Conditions = nil
		HasConditionStatus(cct, newClusterHasConditionStatus, cs)

	})
}

func TestConditionHasAddonCondition(t *testing.T) {

	t.Run("HasAddonCondition", func(t *testing.T) {

		newClusterHasAddonCondition := cluster.DeepCopy()

		HasAddonCondition(newClusterHasAddonCondition, addonName)

		newClusterHasAddonCondition.Status.Conditions = nil
		HasAddonCondition(newClusterHasAddonCondition, addonName)

	})
}
func TestConditionRemoveCondition(t *testing.T) {
	t.Run("RemoveCondition", func(t *testing.T) {
		RemoveCondition(cct, cluster)
	})
}
