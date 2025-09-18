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

	confv1beta1 "gopkg.openfuyao.cn/bkecommon/cluster/api/v1beta1"
	bkenode "gopkg.openfuyao.cn/bkecommon/cluster/node"
	v12 "k8s.io/api/core/v1"
	v1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"

	"gopkg.openfuyao.cn/bkecommon"
	"gopkg.openfuyao.cn/bkecommon/cluster/initialize"
	"gopkg.openfuyao.cn/cluster-api-provider-bke/api/v1beta1"
	"gopkg.openfuyao.cn/cluster-api-provider-bke/testutils"
	"gopkg.openfuyao.cn/cluster-api-provider-bke/utils/annotation"
	"os"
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
			ClusterHealthState: v1beta1.Deploying,
		},
		ObjectMeta: v1.ObjectMeta{
			Name:      "bke-config",
			Namespace: "cluster-system",
			Annotations: map[string]string{
				annotation.AtPrecheckPhaseAnnotationKey: "true",
			},
		},
		Spec: confv1beta1.BKEClusterSpec{
			Pause:                true,
			ControlPlaneEndpoint: confv1beta1.APIEndpoint{},
			ClusterConfig: &confv1beta1.BKEConfig{
				CustomExtra: map[string]string{
					"containerd": "containerd-1-7-1.tar.gz",
				},
				Cluster: confv1beta1.Cluster{
					ControlPlane: confv1beta1.ControlPlane{
						Etcd: &confv1beta1.Etcd{DataDir: os.TempDir()},
					},
					Networking: confv1beta1.Networking{
						PodSubnet:     "127.0.0.1/32",
						ServiceSubnet: "127.0.0.1/32",
						DNSDomain:     "deploy.bocloud.k8s",
					},
					CertificatesDir: os.TempDir(),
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
					{IP: initIp, Port: initPortStr, Username: initPortStr, Password: initPortStr, Role: []string{bkenode.MasterNodeRole}},
					{IP: initIp1, Port: initPortStr, Username: initPortStr, Password: initPortStr, Role: []string{bkenode.EtcdNodeRole}},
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
	initMgr, _ = testutils.TestGetManagerClient([]func(*runtime.Scheme) error{v1beta1.AddToScheme}, &initCm, initBkeCluster)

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

func TestWebhooksDefault(t *testing.T) {
	t.Run("Default", func(t *testing.T) {
		hook := BKECluster{
			Client: initMgr.GetClient(),
		}
		//if err := hook.SetupWebhookWithManager(initManager); err != nil {
		//	t.Log(err)
		//}

		if err := hook.Default(initCxt, nil); err != nil {
			t.Log(err)
		}
		nbkeClu := initBkeCluster.DeepCopy()
		if err := hook.Default(initCxt, nbkeClu); err != nil {
			t.Log(err)
		}
		if err := hook.Default(initCxt, nbkeClu); err != nil {
			t.Log(err)
		}

		nbkeClu.Spec.ControlPlaneEndpoint = confv1beta1.APIEndpoint{Host: initIp2}
		if err := hook.Default(initCxt, nbkeClu); err != nil {
			t.Log(err)
		}

		nbkeClu.Spec.ControlPlaneEndpoint.Port = 6443
		if err := hook.Default(initCxt, nbkeClu); err != nil {
			t.Log(err)
		}

		nbkeClu.Spec.ControlPlaneEndpoint.Port = initialize.DefaultLoadBalancerBindPort
		if err := hook.Default(initCxt, nbkeClu); err != nil {
			t.Log(err)
		}
		nbkeClu.ObjectMeta.Annotations[bkecommon.BKEClusterFromAnnotationKey] = "asdf"
		if err := hook.Default(initCxt, nbkeClu); err != nil {
			t.Log(err)
		}
		nbkeClu.Spec.ClusterConfig.Nodes[0].Password = "1234567890-=asdf,./"
		nbkeClu.Spec.ClusterConfig.Nodes[1].Password = "1234567890-=asdf,./"
		if err := hook.Default(initCxt, nbkeClu); err != nil {
			t.Log(err)
		}

		nbkeClu.Spec.ClusterConfig = nil
		if err := hook.Default(initCxt, nbkeClu); err != nil {
			t.Log(err)
		}
	})
}
func TestWebhooksValidateCreate(t *testing.T) {
	t.Run("ValidateCreate", func(t *testing.T) {
		hook := BKECluster{
			Client: initMgr.GetClient(),
		}
		//if err := hook.SetupWebhookWithManager(initManager); err != nil {
		//	t.Log(err)
		//}

		newValidateCreate := initBkeCluster.DeepCopy()
		newValidateCreate.SetName("asdfasdf")
		if _, err := hook.ValidateCreate(initCxt, newValidateCreate); err != nil {
			t.Log(err)
		}

		newValidateCreate.SetName(initBkeCluster.Name)
		//newValidateCreate.Spec.DryRun = false
		newValidateCreate.Spec.ClusterConfig.Nodes = nil
		if _, err := hook.ValidateCreate(initCxt, newValidateCreate); err != nil {
			t.Log(err)
		}

		newValidateCreate.Spec.ControlPlaneEndpoint.Host = "localhosasdasdft"
		newValidateCreate.Spec.ClusterConfig.Nodes = initBkeCluster.Spec.ClusterConfig.Nodes
		newValidateCreate.Spec.ClusterConfig.Nodes = append(newValidateCreate.Spec.ClusterConfig.Nodes,
			confv1beta1.Node{IP: initIp2, Username: initPortStr, Password: initPortStr, Port: initPortStr, Role: []string{bkenode.WorkerNodeRole}})
		if _, err := hook.ValidateCreate(initCxt, newValidateCreate); err != nil {
			t.Log(err)
		}

		newValidateCreate.ObjectMeta.Annotations[bkecommon.BKEClusterFromAnnotationKey] = "dd"
		newValidateCreate.Spec.DryRun = true
		if _, err := hook.ValidateCreate(initCxt, newValidateCreate); err != nil {
			t.Log(err)
		}

		if _, err := hook.ValidateCreate(initCxt, nil); err != nil {
			t.Log(err)
		}
	})
}
func TestWebhooksValidateUpdate(t *testing.T) {
	t.Run("ValidateUpdate", func(t *testing.T) {
		hook := BKECluster{
			Client: initMgr.GetClient(),
		}
		//if err := hook.SetupWebhookWithManager(initManager); err != nil {
		//	t.Log(err)
		//}

		bkeClusterNew := initBkeCluster.DeepCopy()

		bkeClusterNew.SetAnnotations(map[string]string{})
		if _, err := hook.ValidateUpdate(initCxt, initBkeCluster, bkeClusterNew); err != nil {
			t.Log(err)
		}
		bkeClusterNew.Status.ClusterStatus = v1beta1.ClusterDeployingAddon
		if _, err := hook.ValidateUpdate(initCxt, initBkeCluster, bkeClusterNew); err != nil {
			t.Log(err)
		}

		bkeClusterNew.SetAnnotations(map[string]string{annotation.AtPrecheckPhaseAnnotationKey: "true"})
		bkeClusterNew.Spec.Pause = true
		if _, err := hook.ValidateUpdate(initCxt, initBkeCluster, bkeClusterNew); err != nil {
			t.Log(err)
		}

		bkeClusterNew.Status.ClusterStatus = v1beta1.ClusterDeployAddonFailed
		if _, err := hook.ValidateUpdate(initCxt, initBkeCluster, bkeClusterNew); err != nil {
			t.Log(err)
		}

		if _, err := hook.ValidateUpdate(initCxt, nil, bkeClusterNew); err != nil {
			t.Log(err)
		}
		if _, err := hook.ValidateUpdate(initCxt, initBkeCluster, nil); err != nil {
			t.Log(err)
		}
		if _, err := hook.ValidateDelete(initCxt, initBkeCluster); err != nil {
			t.Log(err)
		}
	})
}
func TestWebhooksValidateControlPlaneEndpoint(t *testing.T) {
	t.Run("ValidateControlPlaneEndpoint", func(t *testing.T) {
		hook := BKECluster{
			Client: initMgr.GetClient(),
		}
		//if err := hook.SetupWebhookWithManager(initManager); err != nil {
		//	t.Log(err)
		//}

		bkeClusterNew := initBkeCluster.DeepCopy()

		if err := hook.ValidateBKEClustersNodesUnique(initBkeCluster); err != nil {
			t.Log(err)
		}
		bkeClusterNew.SetAnnotations(map[string]string{})
		if err := hook.ValidateBKEClustersNodesUnique(bkeClusterNew); err != nil {
			t.Log(err)
		}

		newBkeClusterVCPE := initBkeCluster.DeepCopy()
		newBkeClusterVCPE.Spec.ControlPlaneEndpoint.Host = "sadf"
		if err := hook.ValidateControlPlaneEndpoint(newBkeClusterVCPE); err != nil {
			t.Log(err)
		}

		newBkeClusterVCPE.Spec.ControlPlaneEndpoint = confv1beta1.APIEndpoint{}
		if err := hook.ValidateControlPlaneEndpoint(newBkeClusterVCPE); err != nil {
			t.Log(err)
		}

		newBkeClusterVCPE.Spec.ControlPlaneEndpoint.Host = initIp
		newBkeClusterVCPE.Spec.ControlPlaneEndpoint.Port = 0
		if err := hook.ValidateControlPlaneEndpoint(newBkeClusterVCPE); err != nil {
			t.Log(err)
		}
		newBkeClusterVCPE.Spec.ControlPlaneEndpoint.Host = ""
		newBkeClusterVCPE.Spec.ControlPlaneEndpoint.Port = -1 // 端口号
		if err := hook.ValidateControlPlaneEndpoint(newBkeClusterVCPE); err != nil {
			t.Log(err)
		}

		newBkeClusterVCPE.Spec.ControlPlaneEndpoint.Host = initIp
		newBkeClusterVCPE.Spec.ControlPlaneEndpoint.Port = -1 // 端口号
		if err := hook.ValidateControlPlaneEndpoint(newBkeClusterVCPE); err != nil {
			t.Log(err)
		}

		newBkeClusterVCPE.Spec.ControlPlaneEndpoint.Port = 6443 // 端口号
		if err := hook.ValidateControlPlaneEndpoint(newBkeClusterVCPE); err != nil {
			t.Log(err)
		}
	})
}
func TestWebhooksValidateVersionUpdate(t *testing.T) {
	t.Run("validateVersionUpdate", func(t *testing.T) {
		hook := BKECluster{
			Client: initMgr.GetClient(),
		}
		//if err := hook.SetupWebhookWithManager(initManager); err != nil {
		//	t.Log(err)
		//}

		oldbkeClusterVUP := initBkeCluster.DeepCopy()
		newbkeClusterVUP := initBkeCluster.DeepCopy()
		oldbkeClusterVUP.Spec.ClusterConfig.Cluster.KubernetesVersion = ""
		if err := hook.validateVersionUpdate(newbkeClusterVUP, oldbkeClusterVUP); err != nil {
			t.Log(err)
		}

		oldbkeClusterVUP.Spec.ClusterConfig.Cluster.KubernetesVersion = "-29-2"
		if err := hook.validateVersionUpdate(newbkeClusterVUP, oldbkeClusterVUP); err != nil {
			t.Log(err)
		}

		oldbkeClusterVUP.Spec.ClusterConfig.Cluster.KubernetesVersion = "v1.24.1"
		newbkeClusterVUP.Spec.ClusterConfig.Cluster.KubernetesVersion = "-29-2"
		if err := hook.validateVersionUpdate(newbkeClusterVUP, oldbkeClusterVUP); err != nil {
			t.Log(err)
		}

		oldbkeClusterVUP.Spec.ClusterConfig.Cluster.KubernetesVersion = "v1.29.2"
		newbkeClusterVUP.Spec.ClusterConfig.Cluster.KubernetesVersion = "v1.29.2"
		if err := hook.validateVersionUpdate(newbkeClusterVUP, oldbkeClusterVUP); err != nil {
			t.Log(err)
		}

		oldbkeClusterVUP.Spec.ClusterConfig.Cluster.KubernetesVersion = "v1.24.2"
		newbkeClusterVUP.Spec.ClusterConfig.Cluster.KubernetesVersion = "v1.23.2"
		if err := hook.validateVersionUpdate(newbkeClusterVUP, oldbkeClusterVUP); err != nil {
			t.Log(err)
		}

		oldbkeClusterVUP.Spec.ClusterConfig.Cluster.KubernetesVersion = "v1.24.2"
		newbkeClusterVUP.Spec.ClusterConfig.Cluster.KubernetesVersion = "v1.24.3"
		newbkeClusterVUP.SetAnnotations(map[string]string{
			bkecommon.BKEClusterFromAnnotationKey: bkecommon.BKEClusterFromAnnotationValueOther})
		if err := hook.validateVersionUpdate(newbkeClusterVUP, oldbkeClusterVUP); err != nil {
			t.Log(err)
		}

		//oldbkeClusterVUP.Spec.ClusterConfig.Cluster.KubernetesVersion = "v1.26.2"
		newbkeClusterVUP.Spec.ClusterConfig.Cluster.KubernetesVersion = "v1.26.9"
		newbkeClusterVUP.SetAnnotations(map[string]string{})
		oldbkeClusterVUP.SetAnnotations(map[string]string{})
		if err := hook.validateVersionUpdate(newbkeClusterVUP, oldbkeClusterVUP); err != nil {
			t.Log(err)
		}

		newbkeClusterVUP.Spec.ClusterConfig.Cluster.KubernetesVersion = "v1.29.9"
		if err := hook.validateVersionUpdate(newbkeClusterVUP, oldbkeClusterVUP); err != nil {
			t.Log(err)
		}

		newbkeClusterVUP.Spec.ClusterConfig.Cluster.KubernetesVersion = "v1.29.7"
		newbkeClusterVUP.Status.ClusterHealthState = v1beta1.Unhealthy
		if err := hook.validateVersionUpdate(newbkeClusterVUP, oldbkeClusterVUP); err != nil {
			t.Log(err)
		}

		newbkeClusterVUP.Status.ClusterHealthState = v1beta1.Healthy
		newbkeClusterVUP.Spec.ClusterConfig.Nodes = append(newbkeClusterVUP.Spec.ClusterConfig.Nodes,
			confv1beta1.Node{IP: initIp2, Username: initPortStr, Password: initPortStr, Port: initPortStr, Role: []string{bkenode.WorkerNodeRole}})
		if err := hook.validateVersionUpdate(newbkeClusterVUP, oldbkeClusterVUP); err != nil {
			t.Log(err)
		}

		newbkeClusterVUP.Spec.ClusterConfig.Nodes = initBkeCluster.Spec.ClusterConfig.Nodes
		newbkeClusterVUP.Status.NodesStatus = confv1beta1.NodesStates{
			{Node: confv1beta1.Node{IP: initIp}, StateCode: 129},
		}
		if err := hook.validateVersionUpdate(newbkeClusterVUP, oldbkeClusterVUP); err != nil {
			t.Log(err)
		}
		newbkeClusterVUP.Status.NodesStatus[0].StateCode = 1
		if err := hook.validateVersionUpdate(newbkeClusterVUP, oldbkeClusterVUP); err != nil {
			t.Log(err)
		}
	})
}
func TestWebhooks(t *testing.T) {
	t.Run("BKECluster", func(t *testing.T) {
		hook := BKECluster{
			Client: initMgr.GetClient(),
		}
		//if err := hook.SetupWebhookWithManager(initManager); err != nil {
		//	t.Log(err)
		//}

		newBkeClusterDr := initBkeCluster.DeepCopy()
		newBkeClusterDr.Spec.DryRun = true
		newBkeClusterDr.SetAnnotations(map[string]string{
			bkecommon.BKEClusterFromAnnotationKey: "def",
		})

		oldBkeClusterDr := initBkeCluster.DeepCopy()
		if err := hook.validateDryRun(newBkeClusterDr, oldBkeClusterDr); err != nil {
			t.Log(err)
		}

		if err := hook.validateStandBKECluster(newBkeClusterDr, oldBkeClusterDr); err != nil {
			t.Log(err)
		}

		newBkeClusterDr.SetAnnotations(map[string]string{})
		oldBkeClusterDr.SetAnnotations(map[string]string{})
		if err := hook.validateStandBKECluster(newBkeClusterDr, oldBkeClusterDr); err != nil {
			t.Log(err)
		}
		oldBkeClusterDr.Spec.ClusterConfig.Cluster.KubernetesVersion = "v1-29-9"
		if err := hook.validateStandBKECluster(newBkeClusterDr, oldBkeClusterDr); err != nil {
			t.Log(err)
		}
		oldBkeClusterDr.Spec.ClusterConfig.Cluster.KubernetesVersion = ""

		newBkeClusterDr.Spec.ClusterConfig = initBkeCluster.Spec.ClusterConfig
		newBkeClusterDr.Spec.ClusterConfig.Nodes = append(newBkeClusterDr.Spec.ClusterConfig.Nodes,
			confv1beta1.Node{IP: initIp2, Username: initPortStr, Password: initPortStr, Port: initPortStr, Role: []string{bkenode.WorkerNodeRole}})
		oldBkeClusterDr.Spec.ClusterConfig.Nodes = append(oldBkeClusterDr.Spec.ClusterConfig.Nodes,
			confv1beta1.Node{IP: initIp2, Username: initPortStr, Password: initPortStr, Port: initPortStr, Role: []string{bkenode.WorkerNodeRole}})
		if err := hook.validateStandBKECluster(newBkeClusterDr, oldBkeClusterDr); err != nil {
			t.Log(err)
		}

		if err := hook.validateNonStandBKECluster(newBkeClusterDr, oldBkeClusterDr); err != nil {
			t.Log(err)
		}

		if err := hook.validateFieldUpdate(newBkeClusterDr, oldBkeClusterDr, [][]string{}); err != nil {
			t.Log(err)
		}
	})
}
