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
package webhooks

import (
	"context"
	"gopkg.openfuyao.cn/bkecommon"
	confv1beta1 "gopkg.openfuyao.cn/bkecommon/cluster/api/v1beta1"
	bkenode "gopkg.openfuyao.cn/bkecommon/cluster/node"
	"gopkg.openfuyao.cn/cluster-api-provider-bke/api/v1beta1"
	bkev1beta1 "gopkg.openfuyao.cn/cluster-api-provider-bke/api/v1beta1"
	"gopkg.openfuyao.cn/cluster-api-provider-bke/testutils"
	v12 "k8s.io/api/core/v1"
	v1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	ctrl "sigs.k8s.io/controller-runtime"
	"testing"
)

func TestWebhooks(t *testing.T) {
	t.Run("BKECluster", func(t *testing.T) {
		cxt := context.Background()
		ip := "127.0.0.1"
		ip1 := "127.0.0.2"
		ip2 := "127.0.0.3"
		password := "127.0.0.1"
		port := int32(123)
		portStr := "6443"

		cm := v12.ConfigMap{
			ObjectMeta: v1.ObjectMeta{
				Name:      "bke-config",
				Namespace: "cluster-system",
			},
			Data: map[string]string{
				"yumRepoPort":     portStr,
				"imageRepoPort":   portStr,
				"imageRepoPrefix": "ad",
				"ntpServer":       "ntp.aliyun.com:123",
				"containerd":      "containerd",
				"host":            "ad",
			},
		}
		mgr, _ := testutils.TestGetManagerClient(v1beta1.AddToScheme, &cm)

		options := ctrl.Options{
			Scheme: mgr.GetScheme(),
			Logger: mgr.GetLogger(),
		}
		manager, err := ctrl.NewManager(mgr.GetConfig(), options)
		if err != nil {
			t.Error(err)
		}
		hook := BKECluster{
			Client: mgr.GetClient(),
		}
		if err := hook.SetupWebhookWithManager(manager); err != nil {
			t.Error(err)
		}

		bkeCluster := &bkev1beta1.BKECluster{
			Status: confv1beta1.BKEClusterStatus{
				ClusterHealthState: bkev1beta1.Healthy,
			},
			ObjectMeta: v1.ObjectMeta{
				Annotations: map[string]string{
					bkecommon.BKEClusterFromAnnotationKey: bkecommon.BKEClusterFromAnnotationValueBKE,
				},
			},
			Spec: confv1beta1.BKEClusterSpec{
				ControlPlaneEndpoint: confv1beta1.APIEndpoint{
					Host: ip,
					Port: port,
				},
				ClusterConfig: &confv1beta1.BKEConfig{
					CustomExtra: map[string]string{
						"containerd": "containerd-1-7-1.tar.gz",
					},
					Cluster: confv1beta1.Cluster{
						HTTPRepo: confv1beta1.Repo{
							Ip:   ip,
							Port: portStr,
						},
						ImageRepo: confv1beta1.Repo{
							Ip:     ip,
							Prefix: "kubernetes",
							Port:   portStr,
						},
						NTPServer:         "ntp.aliyun.com:123",
						KubernetesVersion: "v1.29.1",
					},
					Nodes: []confv1beta1.Node{
						{
							IP:       ip,
							Password: password,
							Role: []string{
								bkenode.MasterNodeRole,
							},
						},
						{
							IP:       ip1,
							Password: password,
							Role: []string{
								bkenode.EtcdNodeRole,
							},
						},
						{
							IP:       ip2,
							Password: password,
							Role: []string{
								bkenode.WorkerNodeRole,
							},
						},
					},
				},
			},
		}

		if err := hook.Default(cxt, bkeCluster); err != nil {
			t.Error(err)
		}

		if _, err := hook.ValidateCreate(cxt, bkeCluster); err != nil {
			t.Error(err)
		}

		//bkeClusterOld := &bkev1beta1.BKECluster{
		//	ObjectMeta: v1.ObjectMeta{
		//		Annotations: map[string]string{
		//			bkecommon.BKEClusterFromAnnotationKey: bkecommon.BKEClusterFromAnnotationValueBKE,
		//		},
		//	},
		//	Spec: confv1beta1.BKEClusterSpec{
		//		ClusterConfig: &confv1beta1.BKEConfig{
		//			Cluster: confv1beta1.Cluster{
		//				KubernetesVersion: "v1.29.1",
		//			},
		//		},
		//	},
		//}
		bkeClusterNew := bkeCluster.DeepCopy()
		bkeClusterNew.Spec.ClusterConfig.Cluster.KubernetesVersion = "v1.29.2"
		if _, err := hook.ValidateUpdate(cxt, bkeCluster, bkeClusterNew); err != nil {
			t.Error(err)
		}

		if _, err := hook.ValidateDelete(cxt, bkeCluster); err != nil {
			t.Error(err)
		}

		if err := hook.ValidateBKEClustersNodesUnique(bkeCluster); err != nil {
			t.Error(err)
		}

		if err := hook.ValidateControlPlaneEndpoint(bkeCluster); err != nil {
			t.Error(err)
		}

		if err := hook.validateVersionUpdate(bkeClusterNew, bkeCluster); err != nil {
			t.Error(err)
		}

		if err := hook.validateDryRun(bkeClusterNew, bkeCluster); err != nil {
			t.Error(err)
		}

		if err := hook.validateStandBKECluster(bkeClusterNew, bkeCluster); err != nil {
			t.Error(err)
		}

		if err := hook.validateNonStandBKECluster(bkeClusterNew, bkeCluster); err != nil {
			t.Error(err)
		}

		if err := hook.validateFieldUpdate(bkeClusterNew, bkeCluster, [][]string{}); err != nil {
			t.Error(err)
		}
	})
}
