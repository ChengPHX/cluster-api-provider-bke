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

	bkenode "gopkg.openfuyao.cn/bkecommon/cluster/node"
	"gopkg.openfuyao.cn/cluster-api-provider-bke/testutils"
	
	confv1beta1 "gopkg.openfuyao.cn/bkecommon/cluster/api/v1beta1"
	bkev1beta1 "gopkg.openfuyao.cn/cluster-api-provider-bke/api/v1beta1"
)

func TestMergeCluster(t *testing.T) {
	t.Run("MergeCluster", func(t *testing.T) {
		bn := bkeNodes{
			spec:   bkenode.Nodes{{}},
			status: confv1beta1.NodesStates{},
		}
		bn.toCMData()

		cxt := context.Background()
		bkeCluster := &bkev1beta1.BKECluster{
			ObjectMeta: v1.ObjectMeta{
				Name:      "bkecluster",
				Namespace: "kube-system",
			},
			Spec: confv1beta1.BKEClusterSpec{
				ClusterConfig: &confv1beta1.BKEConfig{
					Cluster: confv1beta1.Cluster{
						ImageRepo: confv1beta1.Repo{
							Domain: "deploy.bocloud.k8s",
							Port:   "40443",
							Prefix: "kubernetes",
						},
						KubernetesVersion: "v1.23.17",
					},
					Nodes: []confv1beta1.Node{
						{
							Hostname: "cluster",
							Port:     "22",
							Role:     []string{bkenode.MasterWorkerNodeRole, bkenode.EtcdNodeRole},
						},
					},
				},
			},
		}
		client, _ := testutils.TestGetRuntimeFakeClient(
			[]func(*runtime.Scheme) error{bkev1beta1.AddToScheme},
			bkeCluster)
		if err := SyncStatusUntilComplete(client, bkeCluster); err != nil {
			t.Error(err)
		}
		newBlankBKEConfigMap(bkeCluster)
		if _, err := GetLastUpdatedBKECluster(bkeCluster); err != nil {
			t.Error(err)
		}
		if _, err := ListCombinedBKECluster(cxt, client); err != nil {
			t.Error(err)
		}
		if err := DeleteCombinedBKECluster(cxt, client,
			bkeCluster.Namespace,
			bkeCluster.Name); err != nil {
			t.Error(err)
		}
		ph := confv1beta1.PhaseStatus{
			{Name: confv1beta1.BKEClusterPhase("asdf")},
		}
		deduplicatePhaseStatus(ph)
		getLastFailedEnsureClusterIndices(ph, 1)
		removeOldFailedEnsureCluster(ph, []int{1})
	})
}
