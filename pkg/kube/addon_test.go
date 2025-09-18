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
	"path/filepath"
	"testing"
	"net/http/httptest"
	"time"

	"go.etcd.io/etcd/server/v3/embed"
	bkeaddon "gopkg.openfuyao.cn/bkecommon/cluster/addon"
	"gopkg.openfuyao.cn/bkecommon/cluster/api/v1beta1"
	bkenode "gopkg.openfuyao.cn/bkecommon/cluster/node"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	v1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/dynamic"
	"k8s.io/client-go/kubernetes"
	testing2 "k8s.io/client-go/testing"
	v12 "k8s.io/api/rbac/v1"
	"k8s.io/client-go/rest"

	bkev1beta1 "gopkg.openfuyao.cn/cluster-api-provider-bke/api/v1beta1"
	bkemetrics "gopkg.openfuyao.cn/cluster-api-provider-bke/pkg/metrics"
	"gopkg.openfuyao.cn/cluster-api-provider-bke/testutils"
	"gopkg.openfuyao.cn/cluster-api-provider-bke/utils/constant"
	"gopkg.openfuyao.cn/cluster-api-provider-bke/utils/label"
	"gopkg.openfuyao.cn/cluster-api-provider-bke/utils/log"
)

var initGpuYaml = `apiVersion: bke.bocloud.com/v1beta1
kind: BKECluster
metadata:
  name: bkecluster-sample
spec:`

var (
	initNamespace  = "kube-system"
	initAddress    = "localhost"
	initLabels     = map[string]string{}
	initObjectMeta = v1.ObjectMeta{
		Name:        "bkecluster-sample",
		Namespace:   initNamespace,
		Labels:      initLabels,
		Annotations: initLabels,
	}

	initCluster = &bkev1beta1.BKECluster{
		ObjectMeta: initObjectMeta,
		Spec: v1beta1.BKEClusterSpec{
			ClusterConfig: &v1beta1.BKEConfig{
				Cluster: v1beta1.Cluster{
					ImageRepo: v1beta1.Repo{
						Domain: "deploy.bocloud.k8s",
						Port:   "40443",
						Prefix: "kubernetes",
					},
					KubernetesVersion: "v1.29.1",
				},
				Nodes: []v1beta1.Node{
					{
						Role:     []string{bkenode.MasterWorkerNodeRole},
						IP:       initAddress,
						Port:     "6443",
						Username: "root",
						Password: "root#11",
					},
				},
				Addons:      nil,
				CustomExtra: nil,
			},
		},
	}

	initGpuAddon = v1beta1.Product{
		Name:    "kube-gpu",
		Version: "1.0.0",
		Block:   false,
		Param: map[string]string{
			"excludeIps": "127.0.0.1-127.0.0.3",
		},
	}

	initUns = unstructured.Unstructured{
		Object: map[string]interface{}{
			"apiVersion": "bke.bocloud.com/v1beta1",
			"kind":       "BKECluster",
			"metadata": map[string]interface{}{
				"name":      "bkecluster-1",
				"namespace": "default",
			},
		},
	}

	initCxt       = context.Background()
	initListKinds = map[schema.GroupVersionResource]string{
		{Group: "bke.bocloud.com", Version: "v1beta1", Resource: "bkeclusters"}: "BKEClusterList",
	}
	initApiResource = []*v1.APIResourceList{
		{
			GroupVersion: "bke.bocloud.com/v1beta1",
			APIResources: []v1.APIResource{
				{
					Name:       "bkeclusters",
					Namespaced: false,
					Kind:       "BKECluster",
					Verbs:      []string{"create", "delete", "get", "list"},
				},
			},
		},
		{
			GroupVersion: "v1",
			APIResources: []v1.APIResource{
				{
					Name:       "management-admin",
					Namespaced: true,
					Kind:       "Secret",
					Verbs:      []string{"create", "delete", "get", "list"},
				},
			},
		},
	}
	initKubernetesClient *kubernetes.Clientset
	initRconfig          *rest.Config
	initTServer          *httptest.Server
	initDynamiClient     dynamic.Interface
	initMgr              *testutils.BocloudFakeManager
	initClient           *Client
	initLog              = log.SugareLogger
)

func initKubernetesClientFun() {

	objMap := initListNodesFun(nil)
	objMap = initListPodsFun(objMap)
	objMap = initGetSecretsFun(objMap)
	initKubernetesClient, initRconfig, initTServer = testutils.TestGetClientGoFakeClient(objMap)

}

func addKubeControllerManagerPod(podList *corev1.PodList) {
	kubeControllerManagerPodNamespace := initObjectMeta.Namespace
	kubeControllerManagerPodLabels := map[string]string{}
	podList.Items = append(podList.Items, corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "kube-controller-manager-localhost",
			Namespace: kubeControllerManagerPodNamespace,
			Labels:    kubeControllerManagerPodLabels,
			Annotations: map[string]string{
				"bkeagent.bocloud.com/etcd.advertise-client-urls": embed.DefaultListenClientURLs,
			},
		},
		Status: corev1.PodStatus{
			Phase: corev1.PodRunning,
		},
	}, corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "kube-controller-manager-node1",
			Namespace: kubeControllerManagerPodNamespace,
			Labels:    kubeControllerManagerPodLabels,
			Annotations: map[string]string{
				"bkeagent.bocloud.com/etcd.advertise-client-urls": embed.DefaultListenClientURLs,
			},
		},
		Status: corev1.PodStatus{
			Phase: corev1.PodRunning,
		},
	})

}
func addKubeApiserverPod(podList *corev1.PodList) {
	kubeApiserverPodNamespace := initObjectMeta.Namespace
	kubeApiserverPodLabels := map[string]string{}
	podList.Items = append(podList.Items, corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "kube-apiserver-node1",
			Namespace: kubeApiserverPodNamespace,
			Labels:    kubeApiserverPodLabels,
			Annotations: map[string]string{
				"bkeagent.bocloud.com/etcd.advertise-client-urls": embed.DefaultListenClientURLs,
			},
		},
		Status: corev1.PodStatus{
			Phase: corev1.PodRunning,
		},
	}, corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "kube-apiserver-localhost",
			Namespace: kubeApiserverPodNamespace,
			Labels:    kubeApiserverPodLabels,
			Annotations: map[string]string{
				"bkeagent.bocloud.com/etcd.advertise-client-urls": embed.DefaultListenClientURLs,
			},
		},
		Status: corev1.PodStatus{
			Phase: corev1.PodRunning,
		},
	})
}
func addEtcdPod(podList *corev1.PodList) {
	etcdPodNamespace := initObjectMeta.Namespace
	etcdPodLabels := map[string]string{}

	podList.Items = append(podList.Items, corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "etcd-localhost",
			Namespace: etcdPodNamespace,
			Labels:    etcdPodLabels,
			Annotations: map[string]string{
				"bkeagent.bocloud.com/etcd.advertise-client-urls": embed.DefaultListenClientURLs,
			},
		},
		Status: corev1.PodStatus{
			Phase: corev1.PodRunning,
		},
	})
}
func addKubeSchedulerPod(podList *corev1.PodList) {
	kubeSchedulerPodNamespace := initObjectMeta.Namespace
	kubeSchedulerPodLabels := map[string]string{}
	podList.Items = append(podList.Items, corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "kube-scheduler-node1",
			Namespace: kubeSchedulerPodNamespace,
			Labels:    kubeSchedulerPodLabels,
			Annotations: map[string]string{
				"bkeagent.bocloud.com/etcd.advertise-client-urls": embed.DefaultListenClientURLs,
			},
		},
		Status: corev1.PodStatus{
			Phase: corev1.PodRunning,
		},
	})
}

func callbackFun(action testing2.Action) (bool, runtime.Object, error) {
	obj := &corev1.PodList{
		Items: []corev1.Pod{},
	}
	addKubeApiserverPod(obj)
	addKubeSchedulerPod(obj)
	addEtcdPod(obj)
	return true, obj, nil
}

func initListPodsFun(objMap map[string]interface{}) map[string]interface{} {
	if objMap == nil {
		objMap = map[string]interface{}{}
	}
	pod := &corev1.Pod{
		ObjectMeta: v1.ObjectMeta{
			Name:      "etcd-localhost",
			Namespace: "kube-system",
		},
		Spec: corev1.PodSpec{
			Containers: []corev1.Container{
				{
					Name:    "test",
					Command: []string{},
					Image:   "",
				},
			},
		},
	}
	testPod := pod.DeepCopy()
	testPod.SetName("test")

	kubeApiserverNode1 := pod.DeepCopy()
	kubeApiserverNode1.SetName("kube-apiserver-node1")

	kubeControllerNode1 := pod.DeepCopy()
	kubeControllerNode1.SetName("kube-controller-manager-node1")

	kubeschedulerNode1 := pod.DeepCopy()
	kubeschedulerNode1.SetName("kube-scheduler-node1")

	kubeControllerManagerLocalhostPod := pod.DeepCopy()
	kubeControllerManagerLocalhostPod.SetName("kube-controller-manager-localhost")

	kubeApiserverLocalhostPod := pod.DeepCopy()
	kubeApiserverLocalhostPod.SetName("kube-apiserver-localhost")

	testSa := corev1.ServiceAccountList{
		Items: []corev1.ServiceAccount{
			{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "bke-config",
					Namespace: "kube-system",
				},
			},
		},
	}
	clusterrolebindings := v12.ClusterRoleBindingList{
		Items: []v12.ClusterRoleBinding{
			{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "bke-config",
					Namespace: "kube-system",
				},
			},
		},
	}
	secrets := corev1.SecretList{
		Items: []corev1.Secret{
			{
				ObjectMeta: v1.ObjectMeta{
					Name:      "management-admin",
					Namespace: "kube-system",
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
			},
		},
	}
	objMap["/api/v1/namespaces/kube-system/pods/test"] = testPod
	objMap["/api/v1/namespaces/kube-system/pods/etcd-localhost"] = pod
	objMap["/api/v1/namespaces/kube-system/pods/kube-apiserver-node1"] = kubeApiserverNode1
	objMap["/api/v1/namespaces/kube-system/pods/kube-controller-manager-node1"] = kubeControllerNode1
	objMap["/api/v1/namespaces/kube-system/pods/kube-scheduler-node1"] = kubeschedulerNode1
	objMap["/api/v1/namespaces/kube-system/pods/kube-controller-manager-localhost"] = kubeControllerManagerLocalhostPod
	objMap["/api/v1/namespaces/kube-system/pods/kube-apiserver-localhost"] = kubeApiserverLocalhostPod

	objMap["/api/v1/namespaces/kube-system/serviceaccounts"] = testSa
	objMap["/api/v1/namespaces/kube-system/secrets"] = secrets
	objMap["/apis/rbac.authorization.k8s.io/v1/clusterrolebindings"] = clusterrolebindings

	objMap["/api/v1/namespaces/kube-system/pods"] = corev1.PodList{
		Items: []corev1.Pod{*pod, *testPod, *kubeApiserverNode1, *kubeControllerNode1,
			*kubeschedulerNode1, *kubeControllerManagerLocalhostPod, *kubeApiserverLocalhostPod},
	}

	return objMap
}

func initListNodesFun(objMap map[string]interface{}) map[string]interface{} {
	if objMap == nil {
		objMap = map[string]interface{}{}
	}
	objMap["/api/v1/nodes"] = &corev1.NodeList{
		Items: []corev1.Node{
			{
				ObjectMeta: v1.ObjectMeta{
					Name: "node1",
					Labels: map[string]string{
						corev1.LabelHostname:      initAddress,
						label.NodeRoleMasterLabel: "",
					},
				},
				Status: corev1.NodeStatus{
					NodeInfo: corev1.NodeSystemInfo{
						KernelVersion: "v1.29.1",
					},
					Addresses: []corev1.NodeAddress{
						{
							Type:    corev1.NodeInternalIP,
							Address: initNode.Status.Addresses[0].Address,
						},
					},
					Conditions: []corev1.NodeCondition{
						{
							Type:   corev1.NodeReady,
							Status: corev1.ConditionTrue,
						},
					},
				},
			},
		},
	}
	return objMap
	//initKubernetesClient.(*fake.Clientset).Fake.PrependReactor("list",
	//	"nodes", func(action testing2.Action) (bool, runtime.Object, error) {
	//		obj := &corev1.NodeList{
	//			Items: []corev1.Node{
	//				{
	//					ObjectMeta: v1.ObjectMeta{
	//						Name: "node1",
	//						Labels: map[string]string{
	//							corev1.LabelHostname:      initAddress,
	//							label.NodeRoleMasterLabel: "",
	//						},
	//					},
	//					Status: corev1.NodeStatus{
	//						NodeInfo: corev1.NodeSystemInfo{
	//							KernelVersion: "v1.29.1",
	//						},
	//						Addresses: []corev1.NodeAddress{
	//							{
	//								Type:    corev1.NodeInternalIP,
	//								Address: initNode.Status.Addresses[0].Address,
	//							},
	//						},
	//						Conditions: []corev1.NodeCondition{
	//							{
	//								Type:   corev1.NodeReady,
	//								Status: corev1.ConditionTrue,
	//							},
	//						},
	//					},
	//				},
	//			},
	//		}
	//		return true, obj, nil
	//	})
}
func initGetSecretsFun(objMap map[string]interface{}) map[string]interface{} {
	if objMap == nil {
		objMap = map[string]interface{}{}
	}
	objMap["/api/v1/namespaces/kube-system/secrets/management-admin"] = &corev1.Secret{
		ObjectMeta: v1.ObjectMeta{
			Name:      "management-admin",
			Namespace: "kube-system",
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
	return objMap
	//initKubernetesClient.(*fake.Clientset).Fake.PrependReactor("get",
	//	"secrets", func(action testing2.Action) (bool, runtime.Object, error) {
	//		namespace := "kube-system"
	//		labels := map[string]string{}
	//		obj := &corev1.Secret{
	//			ObjectMeta: v1.ObjectMeta{
	//				Name:      "management-admin",
	//				Namespace: namespace,
	//				Labels:    labels,
	//			},
	//			Data: map[string][]byte{
	//				"token": []byte("ZXlKaGJHY2lPaUpTVXpJMU5pSXNJbXRwWkNJNkluZE9kMnBRUV" +
	//					"RKa2JHWnJWMVJKUjJ4cFFVWjFOVFpXY2tGdExXUnJNVWxJUkV0bU1FbHllbGRw" +
	//					"Y3pBaWZRLmV5SnBjM01pT2lKcmRXSmxjbTVsZEdWekwzTmxjblpwWTJWaFkyTn" +
	//					"ZkVzUwSWl3aWEzVmlaWEp1WlhSbGN5NXBieTl6WlhKMmFXTmxZV05qYjNWdWRD" +
	//					"OXVZVzFsYzNCaFkyVWlPaUpyZFdKbExYTjVjM1JsYlNJc0ltdDFZbVZ5Ym1WMF" +
	//					"pYTXVhVzh2YzJWeWRtbGpaV0ZqWTI5MWJuUXZjMlZqY21WMExtNWhiV1VpT2lK" +
	//					"dFlXNWhaMlZ0Wlc1MExXRmtiV2x1TFhSdmEyVnVMWEIzY1dweElpd2lhM1ZpWl" +
	//					"hKdVpYUmxjeTVwYnk5elpYSjJhV05sWVdOamIzVnVkQzl6WlhKMmFXTmxMV0Zq" +
	//					"WTI5MWJuUXVibUZ0WlNJNkltMWhibUZuWlcxbGJuUXRZV1J0YVc0aUxDSnJkV0" +
	//					"psY201bGRHVnpMbWx2TDNObGNuWnBZMlZoWTJOdmRXNTBMM05sY25acFkyVXRZ" +
	//					"V05qYjNWdWRDNTFhV1FpT2lJNU1qY3paVGRrTWkxaU0yVmlMVFJpTURBdFlXRT" +
	//					"RPQzAzTmpJME1qUmtPVGRqTjJVaUxDSnpkV0lpT2lKemVYTjBaVzA2YzJWeWRt" +
	//					"bGpaV0ZqWTI5MWJuUTZhM1ZpWlMxemVYTjBaVzA2YldGdVlXZGxiV1Z1ZEMxaF" +
	//					"pHMXBiaUo5LklGTzBTTEliejl4WHZDT09oQzk0U0k1X3ZXWTJVZDFtMzlrb2NR" +
	//					"OUktS1ZhY19EWGM0aWR2OTVEcE1kckh2S290dlZrU2o0WkxWS0Q4RXljaEQ3YV" +
	//					"FLd1dxZXdsRkxMVTVaM2hDRzd4OWl6Yko5SGxnQkgyc1dQRW9BWFV1TF9NV2Q1" +
	//					"UGIyQUVITGdTMklrcU8taUgwa1RpNDhDeV81b0V6b2lqS2V2dFNCdUdpMmlocT" +
	//					"BLQldQWER1ZHUwWGtrQzJvZlZhZG9nN1VSa1VNa2xHVFRnX3NnUmI3b3FDRTVH" +
	//					"T3FxY2R1dDVEWUxjRnhUbjB2TUtnbHFfMndrc3FxWE40V3NvaW5ORWJjRVlGYz" +
	//					"loc1ZLVi1WdG5COTFkS3d4OTZ1eDF4bld5ZVpSRlFRY3I0d1VCV00wWVJsRkRF" +
	//					"Vnh5QWExckEwX3d3ODV4dFMySHo3OEx2QQ=="),
	//			},
	//		}
	//		return true, obj, nil
	//	})
}

var fileMode = 0664 // 0664文件权限
var initPerm = os.FileMode(fileMode)

func init() {
	nodes := initNodes()
	initKubernetesClientFun()
	initDynamiClient, _ = testutils.TestGetSimpleDynamicClientWithCustomListKinds(bkev1beta1.AddToScheme,
		initListKinds, initCluster)
	initMgr, _ = testutils.TestGetManagerClient([]func(*runtime.Scheme) error{bkev1beta1.AddToScheme}, nodes)

	bkeLog := bkev1beta1.NewBKELogger(initLog, initMgr.GetEventRecorderFor("bke-cluster"), initCluster)
	initClient = &Client{
		ClientSet:     initKubernetesClient,
		DynamicClient: initDynamiClient,
		RestConfig:    initMgr.GetConfig(),
		Ctx:           initCxt,
		Log:           initLog,
		BKELog:        bkeLog,
	}

	gpuFilePath := filepath.Join(constant.K8sManifestsDir, initGpuAddon.Name, initGpuAddon.Version)
	if _, err := os.Stat(gpuFilePath); os.IsNotExist(err) {
		err := os.MkdirAll(gpuFilePath, initPerm)
		if err != nil {
			fmt.Println(err)
		}
	}

	gpuYamlFile := filepath.Join(gpuFilePath, fmt.Sprintf("%s.yaml", initGpuAddon.Name))

	err := os.WriteFile(gpuYamlFile, []byte(initGpuYaml), initPerm)
	if err != nil {
		fmt.Println(err)
	}
}
func initNodes() *corev1.Node {
	return &corev1.Node{
		ObjectMeta: v1.ObjectMeta{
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

func TestKube(t *testing.T) {
	t.Run("AddonRecorder", func(t *testing.T) {
		at := &bkeaddon.AddonTransfer{
			Addon:   &initGpuAddon,
			Operate: bkeaddon.CreateAddon,
		}
		ar := NewAddonRecorder(at)

		ar.Record(&initUns)
	})

	t.Run("NewAddonObject", func(t *testing.T) {
		NewAddonObject(&initUns)
	})

	t.Run("Task", func(t *testing.T) {
		name := "test"

		timeOut := 10 * time.Second //10秒钟
		filePath := filepath.Join(os.TempDir(), "ut_cluster_api_provider_bke")
		p := map[string]interface{}{}
		tk := NewTask(name, filePath, p)

		tk.SetWaiter(false, timeOut, timeOut)

		repo := "harbor.openfuyao.com/openfuyao"
		tk.AddRepo(repo)

		tk.SetOperate(bkeaddon.CreateAddon)

		tk.RegisAddonRecorder(&AddonRecorder{})
	})
	t.Run("Client", func(t *testing.T) {

		initClient.Collect()
		if _, err := initClient.ListNodes(&v1.ListOptions{}); err != nil {
			t.Log(err)
		}

		if _, err := initClient.GetPod("kube-system", "test"); err != nil {
			t.Log(err)
		}
		key := fmt.Sprintf("%s/%s", initCluster.GetNamespace(), initCluster.GetName())
		bkemetrics.MetricRegister.Register(key)
		err := initClient.InstallAddon(initCluster, &bkeaddon.AddonTransfer{
			Addon:   &initGpuAddon,
			Operate: bkeaddon.CreateAddon,
		}, nil)
		if err != nil {
			t.Skip(err)
		}
	})

	t.Run("getBocDefaultParam", func(t *testing.T) {
		if _, err := getBocDefaultParam(initCluster, &initGpuAddon); err != nil {
			t.Error(err)
		}
	})
	t.Run("parseFabricParam", func(t *testing.T) {
		if _, err := parseFabricParam(&initGpuAddon); err != nil {
			t.Error(err)
		}
	})
}
