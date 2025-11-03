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
	"time"

	confv1beta1 "gopkg.openfuyao.cn/bkecommon/cluster/api/v1beta1"
	bkenode "gopkg.openfuyao.cn/bkecommon/cluster/node"
	corev1 "k8s.io/api/core/v1"
	v1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"gopkg.openfuyao.cn/cluster-api-provider-bke/api/v1beta1"
	"gopkg.openfuyao.cn/cluster-api-provider-bke/testutils"
	"gopkg.openfuyao.cn/cluster-api-provider-bke/utils/config"
	"gopkg.openfuyao.cn/cluster-api-provider-bke/utils/label"
)

// createTestK8sResourceMap creates the resource map for fake K8s server to avoid "not found" errors
func createTestK8sResourceMap() map[string]interface{} {
	// Create node list
	nodeList := &corev1.NodeList{
		Items: []corev1.Node{
			{
				ObjectMeta: v1.ObjectMeta{
					Name: "test-node-1",
					Labels: map[string]string{
						corev1.LabelHostname:      "test-node-1",
						label.NodeRoleMasterLabel: "",
					},
				},
				Status: corev1.NodeStatus{
					NodeInfo: corev1.NodeSystemInfo{
						KubeletVersion: "v1.24.1", // Match BKECluster Status.KubernetesVersion
					},
					Addresses: []corev1.NodeAddress{
						{Type: corev1.NodeInternalIP, Address: "127.0.0.1"},
					},
					Conditions: []corev1.NodeCondition{
						{Type: corev1.NodeReady, Status: corev1.ConditionTrue},
					},
				},
			},
		},
	}

	// Create management-admin secret
	managementSecret := &corev1.Secret{
		ObjectMeta: v1.ObjectMeta{
			Name:      "management-admin",
			Namespace: "kube-system",
		},
		Data: map[string][]byte{
			"token": []byte("test-token"),
		},
	}

	// Create service account list
	saList := &corev1.ServiceAccountList{
		Items: []corev1.ServiceAccount{
			{
				ObjectMeta: v1.ObjectMeta{
					Name:      "default",
					Namespace: "kube-system",
				},
			},
		},
	}

	// Create pod list for kube-system namespace with all required system components
	podList := &corev1.PodList{
		Items: []corev1.Pod{
			// Control plane components (static pods)
			{
				ObjectMeta: v1.ObjectMeta{
					Name:      "kube-apiserver-test-node-1",
					Namespace: "kube-system",
				},
				Status: corev1.PodStatus{
					Phase: corev1.PodRunning,
					Conditions: []corev1.PodCondition{
						{Type: corev1.PodReady, Status: corev1.ConditionTrue},
					},
				},
			},
			{
				ObjectMeta: v1.ObjectMeta{
					Name:      "kube-controller-manager-test-node-1",
					Namespace: "kube-system",
				},
				Status: corev1.PodStatus{
					Phase: corev1.PodRunning,
					Conditions: []corev1.PodCondition{
						{Type: corev1.PodReady, Status: corev1.ConditionTrue},
					},
				},
			},
			{
				ObjectMeta: v1.ObjectMeta{
					Name:      "kube-scheduler-test-node-1",
					Namespace: "kube-system",
				},
				Status: corev1.PodStatus{
					Phase: corev1.PodRunning,
					Conditions: []corev1.PodCondition{
						{Type: corev1.PodReady, Status: corev1.ConditionTrue},
					},
				},
			},
			{
				ObjectMeta: v1.ObjectMeta{
					Name:      "etcd-test-node-1",
					Namespace: "kube-system",
				},
				Status: corev1.PodStatus{
					Phase: corev1.PodRunning,
					Conditions: []corev1.PodCondition{
						{Type: corev1.PodReady, Status: corev1.ConditionTrue},
					},
				},
			},
			// Cluster addons
			{
				ObjectMeta: v1.ObjectMeta{
					Name:      "kube-proxy-xxxxx",
					Namespace: "kube-system",
				},
				Status: corev1.PodStatus{
					Phase: corev1.PodRunning,
					Conditions: []corev1.PodCondition{
						{Type: corev1.PodReady, Status: corev1.ConditionTrue},
					},
				},
			},
			{
				ObjectMeta: v1.ObjectMeta{
					Name:      "coredns-xxxxx",
					Namespace: "kube-system",
				},
				Status: corev1.PodStatus{
					Phase: corev1.PodRunning,
					Conditions: []corev1.PodCondition{
						{Type: corev1.PodReady, Status: corev1.ConditionTrue},
					},
				},
			},
			{
				ObjectMeta: v1.ObjectMeta{
					Name:      "calico-kube-controllers-xxxxx",
					Namespace: "kube-system",
				},
				Status: corev1.PodStatus{
					Phase: corev1.PodRunning,
					Conditions: []corev1.PodCondition{
						{Type: corev1.PodReady, Status: corev1.ConditionTrue},
					},
				},
			},
			{
				ObjectMeta: v1.ObjectMeta{
					Name:      "calico-node-xxxxx",
					Namespace: "kube-system",
				},
				Status: corev1.PodStatus{
					Phase: corev1.PodRunning,
					Conditions: []corev1.PodCondition{
						{Type: corev1.PodReady, Status: corev1.ConditionTrue},
					},
				},
			},
		},
	}

	// Create individual pod objects for GET requests
	apiServerPod := &podList.Items[0]
	controllerManagerPod := &podList.Items[1]
	schedulerPod := &podList.Items[2]
	etcdPod := &podList.Items[3]

	return map[string]interface{}{
		"/api/v1/nodes": nodeList,
		"/api/v1/namespaces/kube-system/secrets/management-admin":                 managementSecret,
		"/api/v1/namespaces/kube-system/serviceaccounts":                          saList,
		"/api/v1/namespaces/kube-system/pods":                                     podList,
		"/api/v1/namespaces/kube-system/pods/kube-apiserver-test-node-1":          apiServerPod,
		"/api/v1/namespaces/kube-system/pods/kube-controller-manager-test-node-1": controllerManagerPod,
		"/api/v1/namespaces/kube-system/pods/kube-scheduler-test-node-1":          schedulerPod,
		"/api/v1/namespaces/kube-system/pods/etcd-test-node-1":                    etcdPod,
	}
}

// initTestPhaseContextWithResources initializes phase context with K8s resources
func initTestPhaseContextWithResources() {
	config.MetricsAddr = "0"

	// Call the normal initialization first
	InitinitPhaseContextFun()

	// Close the server created by InitinitPhaseContextFun
	if initTServer != nil {
		initTServer.Close()
	}

	// Create fake K8s server with resources
	resourceMap := createTestK8sResourceMap()
	newRestConfig, newTServer := testutils.TestGetK8sServerHttp(resourceMap)

	// Update global variables
	initRestConfig = newRestConfig
	initTServer = newTServer

	// Update the kubeconfig secret to point to our new server with resources
	rconfigBytes, _ := testutils.RestConfigToKubeConfig(newRestConfig, "test-context")
	kubeConfigSecret := &corev1.Secret{
		ObjectMeta: v1.ObjectMeta{
			Name:      fmt.Sprintf("%s-kubeconfig", initCluster.Name),
			Namespace: initCluster.Namespace,
		},
		Data: map[string][]byte{
			"value": rconfigBytes,
		},
	}

	// Update the secret in the fake client
	_ = initClient.GetClient().Update(context.Background(), kubeConfigSecret)

	// Update the phase context with the new rest config
	if initPhaseContext != nil {
		initPhaseContext.RestConfig = newRestConfig
	}
}

// TestEnsureCluster tests the EnsureCluster phase
func TestEnsureCluster(t *testing.T) {
	t.Run("EnsureCluster_BasicExecution", func(t *testing.T) {
		// Initialize with K8s resources to avoid "not found" errors
		initTestPhaseContextWithResources()

		ec := NewEnsureCluster(initPhaseContext)

		// Test NeedExecute method
		needExec := ec.NeedExecute(&initOldBkeCluster, &initNewBkeCluster)
		t.Logf("NeedExecute returned: %v", needExec)

		// Test Execute() - will execute health checks with mocked resources
		if _, err := ec.Execute(); err != nil {
			t.Logf("Execute completed with info: %v", err)
		}
	})

	t.Run("EnsureCluster_SkipLogic", func(t *testing.T) {
		// Initialize with K8s resources
		initTestPhaseContextWithResources()

		// Test skip logic in CheckClusterHealth - nodes with needskip=true should be skipped
		nbkec := initNewBkeCluster.DeepCopy()
		// Add nodes with needskip=true and needskip=false
		nbkec.Status.NodesStatus = confv1beta1.NodesStates{
			{
				Node: confv1beta1.Node{
					IP:       "127.0.0.1",
					Hostname: "node-skip",
					Role:     []string{bkenode.WorkerNodeRole},
				},
				StateCode: 1,
				NeedSkip:  true, // This node should be skipped in health check
			},
			{
				Node: confv1beta1.Node{
					IP:       "127.0.0.2",
					Hostname: "node-check",
					Role:     []string{bkenode.WorkerNodeRole},
				},
				StateCode: 1,
				NeedSkip:  false, // This node should be checked
			},
		}

		// Verify GetNodeStateNeedSkip method correctly identifies nodes with needskip=true
		shouldSkip1 := nbkec.GetNodeStateNeedSkip("127.0.0.1")
		shouldSkip2 := nbkec.GetNodeStateNeedSkip("127.0.0.2")

		if !shouldSkip1 {
			t.Error("Expected node 127.0.0.1 to be skipped (needskip=true), but GetNodeStateNeedSkip returned false")
		} else {
			t.Log("✓ Node 127.0.0.1 correctly identified as needing skip")
		}

		if shouldSkip2 {
			t.Error("Expected node 127.0.0.2 not to be skipped (needskip=false), but GetNodeStateNeedSkip returned true")
		} else {
			t.Log("✓ Node 127.0.0.2 correctly identified as NOT needing skip")
		}

		// Update phase context with the modified cluster
		initPhaseContext.BKECluster = nbkec
		ec := NewEnsureCluster(initPhaseContext)

		// Test Execute() with skip logic
		if _, err := ec.Execute(); err != nil {
			t.Logf("Execute completed with info: %v", err)
		}
	})

	t.Run("EnsureCluster_NilCluster", func(t *testing.T) {
		// Initialize with K8s resources
		initTestPhaseContextWithResources()

		// Test Execute() with nil cluster
		initPhaseContext.Cluster = nil
		ec := NewEnsureCluster(initPhaseContext)
		if _, err := ec.Execute(); err != nil {
			t.Logf("Execute with nil cluster failed (expected): %v", err)
		}
	})

	t.Run("EnsureCluster_DeletingState", func(t *testing.T) {
		// Initialize with K8s resources
		initTestPhaseContextWithResources()

		// Test with deleting cluster
		deepBkeCluster := initNewBkeCluster.DeepCopy()
		deepBkeCluster.DeletionTimestamp = &v1.Time{Time: time.Now()}
		deepBkeCluster.Status.ClusterStatus = v1beta1.ClusterDeleting

		initPhaseContext.BKECluster = deepBkeCluster
		ec := NewEnsureCluster(initPhaseContext)

		needExec := ec.NeedExecute(&initOldBkeCluster, deepBkeCluster)
		t.Logf("NeedExecute for deleting cluster returned: %v", needExec)

		// Test Execute() with deleting cluster
		if _, err := ec.Execute(); err != nil {
			t.Logf("Execute completed with info: %v", err)
		}
	})
}
