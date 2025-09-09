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
	"fmt"
	"testing"

	"gopkg.openfuyao.cn/bkecommon"
	confv1beta1 "gopkg.openfuyao.cn/bkecommon/cluster/api/v1beta1"
	bkenode "gopkg.openfuyao.cn/bkecommon/cluster/node"
	v12 "k8s.io/api/core/v1"
	v1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	ctrl "sigs.k8s.io/controller-runtime"

	"gopkg.openfuyao.cn/cluster-api-provider-bke/api/v1beta1"
	"gopkg.openfuyao.cn/cluster-api-provider-bke/testutils"
	"k8s.io/apimachinery/pkg/runtime"
)

var (
	initCxt        = context.Background()
	initIp         = "127.0.0.1"
	initIp1        = "127.0.0.2"
	initIp2        = "127.0.0.3"
	initPort       = int32(123)
	initPortStr    = "6443"
	initBkeCluster = &v1beta1.BKECluster{
		Status: confv1beta1.BKEClusterStatus{
			ClusterHealthState: v1beta1.Healthy,
		},
		ObjectMeta: v1.ObjectMeta{
			Name:      "bke-config",
			Namespace: "cluster-system",
			Annotations: map[string]string{
				bkecommon.BKEClusterFromAnnotationKey: bkecommon.BKEClusterFromAnnotationValueBKE,
			},
		},
		Spec: confv1beta1.BKEClusterSpec{
			ControlPlaneEndpoint: confv1beta1.APIEndpoint{
				Host: initIp,
				Port: initPort,
			},
			ClusterConfig: &confv1beta1.BKEConfig{
				CustomExtra: map[string]string{
					"containerd": "containerd-1-7-1.tar.gz",
				},
				Cluster: confv1beta1.Cluster{
					HTTPRepo: confv1beta1.Repo{
						Ip:   initIp,
						Port: initPortStr,
					},
					ImageRepo: confv1beta1.Repo{
						Ip:     initIp,
						Prefix: "kubernetes",
						Port:   initPortStr,
					},
					NTPServer:         "ntp.aliyun.com:123",
					KubernetesVersion: "v1.29.1",
				},
				Nodes: []confv1beta1.Node{
					{
						IP:       initIp,
						Password: "Admin@1233",
						Role: []string{
							bkenode.MasterNodeRole,
						},
					},
					{
						IP:       initIp1,
						Password: "Beyond#11",
						Role: []string{
							bkenode.EtcdNodeRole,
						},
					},
					{
						IP:       initIp2,
						Password: "mesh#11",
						Role: []string{
							bkenode.WorkerNodeRole,
						},
					},
				},
			},
		},
	}
	initCm = v12.ConfigMap{
		ObjectMeta: v1.ObjectMeta{
			Name:      "bke-config",
			Namespace: "cluster-system",
		},
		Data: map[string]string{
			"yumRepoPort":     initPortStr,
			"imageRepoPort":   initPortStr,
			"imageRepoPrefix": "ad",
			"ntpServer":       "ntp.aliyun.com:123",
			"containerd":      "containerd",
			"host":            "ad",
		},
	}
	initMgr     = &testutils.BocloudFakeManager{}
	initManager ctrl.Manager
)

func init() {
	initMgr, _ = testutils.TestGetManagerClient([]func(*runtime.Scheme) error{v1beta1.AddToScheme}, &initCm)

	options := ctrl.Options{
		Scheme: initMgr.GetScheme(),
		Logger: initMgr.GetLogger(),
	}
	var err error
	initManager, err = ctrl.NewManager(initMgr.GetConfig(), options)
	if err != nil {
		fmt.Println(err)
	}
}

func TestWebhooks(t *testing.T) {
	t.Run("BKECluster", func(t *testing.T) {
		hook := BKECluster{
			Client: initMgr.GetClient(),
		}
		/*if err := hook.SetupWebhookWithManager(initManager); err != nil {
			t.Error(err)
		}*/

		if err := hook.Default(initCxt, initBkeCluster); err != nil {
			t.Error(err)
		}

		if _, err := hook.ValidateCreate(initCxt, initBkeCluster); err != nil {
			t.Error(err)
		}

		bkeClusterNew := initBkeCluster.DeepCopy()
		bkeClusterNew.Spec.ClusterConfig.Cluster.KubernetesVersion = "v1.29.2"
		if _, err := hook.ValidateUpdate(initCxt, initBkeCluster, bkeClusterNew); err != nil {
			t.Error(err)
		}

		if _, err := hook.ValidateDelete(initCxt, initBkeCluster); err != nil {
			t.Error(err)
		}

		if err := hook.ValidateBKEClustersNodesUnique(initBkeCluster); err != nil {
			t.Error(err)
		}

		if err := hook.ValidateControlPlaneEndpoint(initBkeCluster); err != nil {
			t.Error(err)
		}

		if err := hook.validateVersionUpdate(bkeClusterNew, initBkeCluster); err != nil {
			t.Error(err)
		}

		if err := hook.validateDryRun(bkeClusterNew, initBkeCluster); err != nil {
			t.Error(err)
		}

		if err := hook.validateStandBKECluster(bkeClusterNew, initBkeCluster); err != nil {
			t.Error(err)
		}

		if err := hook.validateNonStandBKECluster(bkeClusterNew, initBkeCluster); err != nil {
			t.Error(err)
		}

		if err := hook.validateFieldUpdate(bkeClusterNew, initBkeCluster, [][]string{}); err != nil {
			t.Error(err)
		}
	})
}
