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

package phaseutil

import (
	"context"
	"fmt"
	"os"
	"testing"

	agentv1beta1 "gopkg.openfuyao.cn/bkeagent/api/v1beta1"
	confv1beta1 "gopkg.openfuyao.cn/bkecommon/cluster/api/v1beta1"
	bkenode "gopkg.openfuyao.cn/bkecommon/cluster/node"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	clusterschema "k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/dynamic"
	"k8s.io/client-go/kubernetes"
	clusterv1beta1 "sigs.k8s.io/cluster-api/api/v1beta1"
	bootstrapv1 "sigs.k8s.io/cluster-api/bootstrap/kubeadm/api/v1beta1"
	"sigs.k8s.io/cluster-api/controlplane/kubeadm/api/v1beta1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	bkev1beta1 "gopkg.openfuyao.cn/cluster-api-provider-bke/api/v1beta1"
	"gopkg.openfuyao.cn/cluster-api-provider-bke/testutils"
	"gopkg.openfuyao.cn/cluster-api-provider-bke/utils/annotation"
	"k8s.io/client-go/rest"
)

var initHostName string
var initCluster = &clusterv1beta1.Cluster{
	ObjectMeta: metav1.ObjectMeta{
		Name:      "test",
		Namespace: "kube-system",
		Labels: map[string]string{
			clusterv1beta1.ClusterNameLabel: "test",
		},
		Annotations: map[string]string{
			annotation.StatusRecordAnnotationKey: "true",
		},
	},
	Spec: clusterv1beta1.ClusterSpec{
		ControlPlaneRef: &corev1.ObjectReference{
			Namespace: "kube-system",
			Name:      "test",
		},
	},
	Status: clusterv1beta1.ClusterStatus{
		Conditions: clusterv1beta1.Conditions{
			{
				Type: clusterv1beta1.ControlPlaneInitializedCondition,
			},
		},
	},
}
var initBkeCluster = &bkev1beta1.BKECluster{
	ObjectMeta: metav1.ObjectMeta{
		Name:      initCluster.Name,
		Namespace: initCluster.Namespace,
		Annotations: map[string]string{
			annotation.StatusRecordAnnotationKey:        "true",
			annotation.NodeBootWaitTimeOutAnnotationKey: "1s",
		},
		OwnerReferences: []metav1.OwnerReference{
			{
				Kind:       "Cluster",
				Name:       initCluster.Name,
				APIVersion: "cluster.x-k8s.io/v1beta1",
			},
		},
	},
	Spec: confv1beta1.BKEClusterSpec{
		ClusterConfig: &confv1beta1.BKEConfig{
			Nodes: []confv1beta1.Node{
				{
					Hostname: "localhost",
					Port:     "22",
					Role:     []string{bkenode.MasterWorkerNodeRole, bkenode.EtcdNodeRole},
				},
			},
		},
	},
	Status: confv1beta1.BKEClusterStatus{
		ClusterStatus: confv1beta1.ClusterStatus(bkev1beta1.ClusterAPIObjCondition),
		NodesStatus: confv1beta1.NodesStates{
			{
				State: bkev1beta1.NodeInitializing,
				Node: confv1beta1.Node{
					IP:   initHostName,
					Role: []string{bkenode.MasterNodeRole, bkenode.WorkerNodeRole},
				},
				StateCode: 1,
			},
		},
		AddonStatus: []confv1beta1.Product{},
		Conditions: confv1beta1.ClusterConditions{
			{
				Type:   confv1beta1.ClusterConditionType(clusterv1beta1.ControlPlaneInitializedCondition),
				Status: confv1beta1.ConditionTrue,
			},
		},
	},
}
var initBkeMachine = bkev1beta1.BKEMachine{
	ObjectMeta: metav1.ObjectMeta{
		Name:      initCluster.Name,
		Namespace: initCluster.Namespace,
	},
}
var initClient client.Client

// var initClientset kubernetes.Interface
var initClientset *kubernetes.Clientset
var initMgr *testutils.BocloudFakeManager
var initDynamic dynamic.Interface
var initCxt = context.Background()
var initObjectMeta = metav1.ObjectMeta{
	Name:      initCluster.Name,
	Namespace: initCluster.Namespace,
	Labels: map[string]string{
		clusterv1beta1.ClusterNameLabel: initBkeCluster.Name,
	},
	Annotations: map[string]string{
		annotation.StatusRecordAnnotationKey: "true",
	},
}
var initMachine = &clusterv1beta1.Machine{
	ObjectMeta: initObjectMeta,
	Spec: clusterv1beta1.MachineSpec{
		Bootstrap: clusterv1beta1.Bootstrap{
			ConfigRef: &corev1.ObjectReference{},
		},
		InfrastructureRef: corev1.ObjectReference{
			Namespace: "kube-system",
			Name:      "test",
		},
	},
}

var initRconfig *rest.Config

func init() {
	var err error
	initHostName, err = os.Hostname()
	if err != nil {
		fmt.Println(err)
	}
	initCluster.UID = types.UID(initHostName)
	initBkeCluster.Status.NodesStatus[0].Node.IP = initHostName
	providerId := "bke://test/ZXVyZWthLW1lc2guc2N0b21lc2guc3ZjLmNsdXN0ZXIubG9jYWw="
	initMachine.Spec.ProviderID = &providerId
	initMgr, _ = testutils.TestGetManagerClient([]func(*runtime.Scheme) error{bkev1beta1.AddToScheme})

	genClient()
	genClientset()
	genDynamic()
}
func genClientset() {
	testCm := corev1.ConfigMap{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "bke-config",
			Namespace: "cluster-system",
		},
	}

	initRconfig, _ = testutils.TestGetK8sServerHttp(map[string]interface{}{
		"/api/v1/namespaces/cluster-system/configmaps/bke-config": testCm,
	})
	var err error
	initClientset, err = kubernetes.NewForConfig(initRconfig)
	if err != nil {
		fmt.Println(err)
	}
}
func genDynamic() {
	user := &unstructured.Unstructured{
		Object: map[string]interface{}{
			"apiVersion": "users.openfuyao.com/v1alpha1",
			"kind":       "User",
			"metadata": map[string]interface{}{
				"name":      "bkecluster-user",
				"namespace": "default",
			},
		},
	}
	listKinds := map[clusterschema.GroupVersionResource]string{
		{Group: "users.openfuyao.com", Version: "v1alpha1", Resource: "users"}: "UserList",
	}
	initDynamic, _ = testutils.TestGetSimpleDynamicClientWithCustomListKinds(bkev1beta1.AddToScheme, listKinds, user)
}
func genClient() {
	kcp := &v1beta1.KubeadmControlPlane{
		ObjectMeta: metav1.ObjectMeta{
			Name:      initCluster.Name,
			Namespace: initCluster.Namespace,
		},
	}
	machineConfig := &bootstrapv1.KubeadmConfig{
		ObjectMeta: initObjectMeta,
	}
	deployment := &clusterv1beta1.MachineDeployment{
		ObjectMeta: metav1.ObjectMeta{
			Name:      initCluster.Name,
			Namespace: initCluster.Namespace,
			Labels: map[string]string{
				clusterv1beta1.ClusterNameLabel: "test",
			},
			Annotations: map[string]string{
				annotation.StatusRecordAnnotationKey: "true",
			},
			OwnerReferences: []metav1.OwnerReference{
				{
					Kind:       initCluster.Kind,
					Name:       initCluster.Name,
					UID:        types.UID(initHostName),
					APIVersion: "cluster.x-k8s.io/v1beta1",
				},
			},
		},
	}

	initClient, _ = testutils.TestGetRuntimeFakeClient([]func(*runtime.Scheme) error{
		bootstrapv1.AddToScheme,
		bkev1beta1.AddToScheme,
		agentv1beta1.AddToScheme,
		clusterv1beta1.AddToScheme,
		v1beta1.AddToScheme,
	}, initBkeCluster, initCluster, initMachine, &initBkeMachine, kcp, deployment, machineConfig)
}

func TestPhaseUtilAddon(t *testing.T) {
	t.Run("Addon", func(t *testing.T) {
		AllowDeployAddon(initBkeCluster, initCluster)
	})
}
