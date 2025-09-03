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

package mergecluster

import (
	"context"
	"testing"

	v1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	bkenode "gopkg.openfuyao.cn/bkecommon/cluster/node"

	commonv1beta1 "gopkg.openfuyao.cn/bkecommon/cluster/api/v1beta1"

	"gopkg.openfuyao.cn/cluster-api-provider-bke/testutils"
	
	bkev1beta1 "gopkg.openfuyao.cn/cluster-api-provider-bke/api/v1beta1"
)

var (
	bn = bkeNodes{
		spec:   bkenode.Nodes{{}},
		status: commonv1beta1.NodesStates{},
	}
	cxt        = context.Background()
	bkeCluster = &bkev1beta1.BKECluster{
		ObjectMeta: v1.ObjectMeta{
			Name:      "bke-cluster",
			Namespace: "kube-system",
		},
		Spec: commonv1beta1.BKEClusterSpec{
			ClusterConfig: &commonv1beta1.BKEConfig{
				Cluster: commonv1beta1.Cluster{
					ImageRepo: commonv1beta1.Repo{
						Domain: "deploy.bocloud.k8s",
						Port:   "40443",
						Prefix: "kubernetes",
					},
					KubernetesVersion: "v1.23.17",
				},
				Nodes: []commonv1beta1.Node{
					{
						Hostname: "cluster",
						Port:     "22",
						Role:     []string{bkenode.MasterWorkerNodeRole, bkenode.EtcdNodeRole},
					},
				},
			},
		},
	}
)
var initClient client.Client

func init() {
	initClient, _ = testutils.TestGetRuntimeFakeClient(
		[]func(*runtime.Scheme) error{bkev1beta1.AddToScheme},
		bkeCluster)
}

func TestMergeClusterSyncStatusUntilComplete(t *testing.T) {
	t.Run("SyncStatusUntilComplete", func(t *testing.T) {
		bn.toCMData()
		if err := SyncStatusUntilComplete(initClient, bkeCluster); err != nil {
			t.Error(err)
		}
	})
}
func TestMergeClusterNewBlankBKEConfigMap(t *testing.T) {
	t.Run("NewBlankBKEConfigMap", func(t *testing.T) {
		newBlankBKEConfigMap(bkeCluster)
	})
}

func TestMergeClusterGetLastUpdatedBKECluster(t *testing.T) {
	t.Run("GetLastUpdatedBKECluster", func(t *testing.T) {
		if _, err := GetLastUpdatedBKECluster(bkeCluster); err != nil {
			t.Error(err)
		}
	})
}
func TestMergeClusterListCombinedBKECluster(t *testing.T) {
	t.Run("ListCombinedBKECluster", func(t *testing.T) {
		if _, err := ListCombinedBKECluster(cxt, initClient); err != nil {
			t.Error(err)
		}
	})
}
func TestMergeClusterDeleteCombinedBKECluster(t *testing.T) {
	t.Run("DeleteCombinedBKECluster", func(t *testing.T) {
		if err := DeleteCombinedBKECluster(cxt, initClient,
			bkeCluster.Namespace,
			bkeCluster.Name); err != nil {
			t.Error(err)
		}
	})
}
func TestMergeClusterDeduplicatePhaseStatus(t *testing.T) {
	t.Run("DeduplicatePhaseStatus", func(t *testing.T) {
		ph := commonv1beta1.PhaseStatus{
			{Name: commonv1beta1.BKEClusterPhase("asdf")},
		}
		deduplicatePhaseStatus(ph)
		getLastFailedEnsureClusterIndices(ph, 1)
		removeOldFailedEnsureCluster(ph, []int{1})
	})
}
