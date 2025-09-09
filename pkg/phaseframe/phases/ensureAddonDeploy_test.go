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
package phases

import (
	"context"
	"fmt"
	"testing"

	"go.uber.org/zap"
	confv1beta1 "gopkg.openfuyao.cn/bkecommon/cluster/api/v1beta1"
	bkenode "gopkg.openfuyao.cn/bkecommon/cluster/node"
	corev1 "k8s.io/api/core/v1"
	v12 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/tools/record"
	v1beta12 "sigs.k8s.io/cluster-api/api/v1beta1"

	"gopkg.openfuyao.cn/cluster-api-provider-bke/api/v1beta1"
	"gopkg.openfuyao.cn/cluster-api-provider-bke/pkg/phaseframe"
	"gopkg.openfuyao.cn/cluster-api-provider-bke/testutils"
	"gopkg.openfuyao.cn/cluster-api-provider-bke/utils/label"
)

var initNewBkeCluster = v1beta1.BKECluster{
	ObjectMeta: v12.ObjectMeta{
		Name:      "bkecluster",
		Namespace: "kube-system",
	},
	Spec: confv1beta1.BKEClusterSpec{
		ControlPlaneEndpoint: confv1beta1.APIEndpoint{
			Host: "localhost",
			Port: 6443,
		},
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
			Addons:      nil,
			CustomExtra: nil,
		},
	},
	Status: confv1beta1.BKEClusterStatus{
		NodesStatus: confv1beta1.NodesStates{
			{
				Node: confv1beta1.Node{
					Role: []string{bkenode.WorkerNodeRole, bkenode.MasterNodeRole},
					IP:   "127.0.0.1",
				},

				StateCode: 200,
			},
		},
	},
}
var initOldBkeCluster = v1beta1.BKECluster{
	ObjectMeta: v12.ObjectMeta{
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
				KubernetesVersion: "v1.24.17",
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
var initCluster = v1beta12.Cluster{
	ObjectMeta: v12.ObjectMeta{
		Name:      "bkecluster",
		Namespace: "kube-system",
	},
	Status: v1beta12.ClusterStatus{
		Conditions: v1beta12.Conditions{
			{
				Status: corev1.ConditionTrue,
			},
		},
	},
}

var initPhaseContext = &phaseframe.PhaseContext{
	BKECluster: &initNewBkeCluster,
	Cluster:    &initCluster,
	Context:    context.Background(),
	Log: &v1beta1.BKELogger{
		NormalLogger: &zap.SugaredLogger{},
	},
}

func init() {
	nodes := initNodes()
	secret := initKubeconfigSecret()
	k8sToken := initK8sSecret()
	client, scheme := testutils.TestGetManagerClient([]func(*runtime.Scheme) error{corev1.AddToScheme,
		v1beta1.AddToScheme, v1beta12.AddToScheme}, &initNewBkeCluster, &initCluster, secret, k8sToken, nodes)

	initPhaseContext.Client = client.GetClient()
	initPhaseContext.RestConfig = client.GetConfig()
	initPhaseContext.Log.Recorder = record.NewBroadcaster().NewRecorder(
		scheme,
		corev1.EventSource{Component: "ensure"},
	)
}

func initKubeconfigSecret() *corev1.Secret {
	return &corev1.Secret{
		ObjectMeta: v12.ObjectMeta{
			Name:      fmt.Sprintf("%s-kubeconfig", initNewBkeCluster.Name),
			Namespace: initNewBkeCluster.Namespace,
		},
		Data: map[string][]byte{
			"value": []byte("{}"),
		},
	}
}
func initK8sSecret() *corev1.Secret {
	return &corev1.Secret{
		ObjectMeta: v12.ObjectMeta{
			Name:      fmt.Sprintf("%s-k8s-token", initNewBkeCluster.Name),
			Namespace: initNewBkeCluster.Namespace,
		},
		Data: map[string][]byte{
			"token": []byte("ZXlKaGJHY2lPaUpTVXpJMU5pSXNJbXRwWkNJNkluZE9kMnBRUV" +
				"RKa2JHWnJWMVJKUjJ4cFFVWjFOVFpXY2tGdExXUnJNVWxJUkV0bU1FbHllbGRw" +
				"Y3pBaWZRLmV5SnBjM01pT2lKcmRXSmxjbTVsZEdWekwzTmxjblpwWTJWaFkyTn" +
				"ZkVzUwSWl3aWEzVmlaWEp1WlhSbGN5NXBieTl6WlhKMmFXTmxZV05qYjNWdWRD" +
				"OXVZVzFsYzNCaFkyVWlPaUpyZFdKbExYTjVjM1JsYlNJc0ltdDFZbVZ5Ym1WMF" +
				"pYTXVhVzh2YzJWeWRtbGpaV0ZqWTI5MWJuUXZjMlZqY21WMExtNWhiV1VpT2lK" +
				"dFlXNWhaMlZ0Wlc1MExXRmtiV2x1TFhSdmEyVnVMWEIzY1dweElpd2lhM1ZpWl" +
				"hKdVpYUmxjeTVwYnk5elpYSjJhV05sWVdOamIzVnVkQzl6WlhKMmFXTmxMV0Zq" +
				"WTI5MWJuUXVibUZ0WlNJNkltMWhibUZuWlcxbGJuUXRZV1J0YVc0aUxDSnJkV0" +
				"psY201bGRHVnpMbWx2TDNObGNuWnBZMlZoWTJOdmRXNTBMM05sY25acFkyVXRZ" +
				"V05qYjNWdWRDNTFhV1FpT2lJNU1qY3paVGRrTWkxaU0yVmlMVFJpTURBdFlXRT" +
				"RPQzAzTmpJME1qUmtPVGRqTjJVaUxDSnpkV0lpT2lKemVYTjBaVzA2YzJWeWRt" +
				"bGpaV0ZqWTI5MWJuUTZhM1ZpWlMxemVYTjBaVzA2YldGdVlXZGxiV1Z1ZEMxaF" +
				"pHMXBiaUo5LklGTzBTTEliejl4WHZDT09oQzk0U0k1X3ZXWTJVZDFtMzlrb2NR" +
				"OUktS1ZhY19EWGM0aWR2OTVEcE1kckh2S290dlZrU2o0WkxWS0Q4RXljaEQ3YV" +
				"FLd1dxZXdsRkxMVTVaM2hDRzd4OWl6Yko5SGxnQkgyc1dQRW9BWFV1TF9NV2Q1" +
				"UGIyQUVITGdTMklrcU8taUgwa1RpNDhDeV81b0V6b2lqS2V2dFNCdUdpMmlocT" +
				"BLQldQWER1ZHUwWGtrQzJvZlZhZG9nN1VSa1VNa2xHVFRnX3NnUmI3b3FDRTVH" +
				"T3FxY2R1dDVEWUxjRnhUbjB2TUtnbHFfMndrc3FxWE40V3NvaW5ORWJjRVlGYz" +
				"loc1ZLVi1WdG5COTFkS3d4OTZ1eDF4bld5ZVpSRlFRY3I0d1VCV00wWVJsRkRF" +
				"Vnh5QWExckEwX3d3ODV4dFMySHo3OEx2QQ=="),
		},
	}
}
func initNodes() *corev1.Node {
	return &corev1.Node{
		ObjectMeta: v12.ObjectMeta{
			Name: "node1",
			Labels: map[string]string{
				corev1.LabelHostname:      "",
				label.NodeRoleMasterLabel: "",
			},
		},
		Status: corev1.NodeStatus{
			NodeInfo: corev1.NodeSystemInfo{
				KernelVersion: "v1.29.1",
			},
			Addresses: []corev1.NodeAddress{
				{Address: "127.0.0.1"},
			},
			Conditions: []corev1.NodeCondition{
				{
					Type:   corev1.NodeReady,
					Status: corev1.ConditionTrue,
				},
			},
		},
	}
}
func TestEnsureAddonDeploy(t *testing.T) {
	t.Run("EnsureAddonDeploy", func(t *testing.T) {
		pp := NewEnsureAddonDeploy(initPhaseContext)

		if _, err := pp.Execute(); err != nil {
			t.Log(err)
		}

		pp.NeedExecute(&initOldBkeCluster, &initNewBkeCluster)

	})
}
