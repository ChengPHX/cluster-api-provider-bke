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
package kube

import (
	"context"
	"fmt"
	"os"
	"testing"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	clusterv1 "sigs.k8s.io/cluster-api/api/v1beta1"

	bkev1beta1 "gopkg.openfuyao.cn/cluster-api-provider-bke/api/v1beta1"
)

func TestMetricsKube(t *testing.T) {
	t.Run("Metricsube", func(t *testing.T) {
		bkeCluster := bkev1beta1.BKECluster{
			ObjectMeta: metav1.ObjectMeta{
				Name:      "bkecluster",
				Namespace: "kube-system",
				UID:       "test",
				OwnerReferences: []metav1.OwnerReference{
					{
						Kind:       "Cluster",
						APIVersion: fmt.Sprintf("%s/%s", clusterv1.GroupVersion.Group, clusterv1.GroupVersion.Version),
					},
				},
			},
		}

		_, err := NewRemoteClusterClient(context.Background(), initMgr.GetClient(), &bkeCluster)
		if err != nil {
			t.Log(err)
		}

		_, err = NewClientFromRestConfig(context.Background(), initMgr.GetConfig())
		if err != nil {
			t.Log(err)
		}
		cc := clusterv1.Cluster{}
		_, err = NewRemoteClientByCluster(context.Background(), initMgr.GetClient(), &cc)
		if err != nil {
			t.Log(err)
		}
		_, err = NewRemoteClientByBKECluster(context.Background(), initMgr.GetClient(), &bkeCluster)
		if err != nil {
			t.Log(err)
		}

		_, err = NewClientFromConfig(os.TempDir())
		if err != nil {
			t.Log(err)
		}
		_, err = NewClientFromKubeConfig([]byte(""))
		if err != nil {
			t.Log(err)
		}
		_, err = NewClientFromK8sToken("localhost", "6443", "")
		if err != nil {
			t.Log(err)
		}

		_, _, err = GetTargetClusterClient(context.Background(), initMgr.GetClient(), &bkeCluster)
		if err != nil {
			t.Log(err)
		}

		initClient.KubeClient()

		initClient.SetLogger(initLog)
		initClient.SetBKELogger(&bkev1beta1.BKELogger{})

		_, err = getRestConfigByToken(context.Background(), initMgr.GetClient(), &bkeCluster)
		if err != nil {
			t.Log(err)
		}
	})
}
