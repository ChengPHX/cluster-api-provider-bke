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
	"os"
	"context"
	"fmt"
	"testing"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	clusterv1 "sigs.k8s.io/cluster-api/api/v1beta1"
	client2 "sigs.k8s.io/controller-runtime/pkg/client"

	bkev1beta1 "gopkg.openfuyao.cn/cluster-api-provider-bke/api/v1beta1"
)

var initBkeCluster = bkev1beta1.BKECluster{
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

func TestMetricsKube(t *testing.T) {
	t.Run("Metricsube", func(t *testing.T) {
		var client client2.Client
		if initMgr != nil {
			client = initMgr.GetClient()
		}

		if _, err := NewRemoteClusterClient(context.Background(), client, &initBkeCluster); err != nil {
			t.Log(err)
		}

		if _, err := NewClientFromRestConfig(context.Background(), initMgr.GetConfig()); err != nil {
			t.Log(err)
		}
		cc := clusterv1.Cluster{}

		if _, err := NewRemoteClientByCluster(context.Background(), client, &cc); err != nil {
			t.Log(err)
		}

		if _, err := NewRemoteClientByBKECluster(context.Background(), client, &initBkeCluster); err != nil {
			t.Log(err)
		}

		if _, err := NewClientFromConfig(os.TempDir()); err != nil {
			t.Log(err)
		}

		if _, err := NewClientFromKubeConfig([]byte("")); err != nil {
			t.Log(err)
		}

		if _, err := NewClientFromK8sToken("localhost", "6443", ""); err != nil {
			t.Log(err)
		}

		if _, _, err := GetTargetClusterClient(context.Background(), client, &initBkeCluster); err != nil {
			t.Log(err)
		}

		initClient.KubeClient()
		initClient.SetLogger(initLog)
		initClient.SetBKELogger(&bkev1beta1.BKELogger{})

		if _, err := getRestConfigByToken(context.Background(), client, &initBkeCluster); err != nil {
			t.Log(err)
		}
	})
}
