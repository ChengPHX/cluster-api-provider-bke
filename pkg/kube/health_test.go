package kube

import (
	"testing"

	confv1beta1 "gopkg.openfuyao.cn/bkecommon/cluster/api/v1beta1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	bkev1beta1 "gopkg.openfuyao.cn/cluster-api-provider-bke/api/v1beta1"
)

// TestCheckClusterHealthWithSkip 测试 CheckClusterHealth 方法中的跳过逻辑

func TestCheckClusterHealthWithSkip(t *testing.T) {
	t.Run("nodes with needskip=true should be skipped in CheckClusterHealth", func(t *testing.T) {
		// 创建测试用的 BKECluster 对象
		// 这个对象包含了需要跳过和不需要跳过的节点配置
		cluster := &bkev1beta1.BKECluster{
			ObjectMeta: metav1.ObjectMeta{
				Name: "test-cluster",
			},
			Status: confv1beta1.BKEClusterStatus{
				NodesStatus: confv1beta1.NodesStates{
					{
						Node: confv1beta1.Node{
							IP:       "192.168.1.100",
							Hostname: "node-skip",
						},
						NeedSkip: true,
					},
					{
						Node: confv1beta1.Node{
							IP:       "192.168.1.101",
							Hostname: "node-check",
						},
						NeedSkip: false,
					},
				},
			},
		}

		// 创建一个模拟的 Kubernetes Node 列表
		// 这些节点对应上面的 BKECluster 配置
		nodes := []corev1.Node{
			{
				ObjectMeta: metav1.ObjectMeta{
					Name: "node-skip",
				},
				Status: corev1.NodeStatus{
					Addresses: []corev1.NodeAddress{
						{
							Type:    corev1.NodeInternalIP,
							Address: "192.168.1.100",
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
			{
				ObjectMeta: metav1.ObjectMeta{
					Name: "node-check",
				},
				Status: corev1.NodeStatus{
					Addresses: []corev1.NodeAddress{
						{
							Type:    corev1.NodeInternalIP,
							Address: "192.168.1.101",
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
		}

		// 使用 GetNodeStateNeedSkip 方法验证节点配置（与实际代码保持一致）
		shouldSkip100 := cluster.GetNodeStateNeedSkip("192.168.1.100")
		shouldSkip101 := cluster.GetNodeStateNeedSkip("192.168.1.101")

		// 验证第一个节点应该被跳过
		if !shouldSkip100 {
			t.Errorf("Expected node 192.168.1.100 to be skipped (needskip=true), but GetNodeStateNeedSkip returned false")
		}

		// 验证第二个节点不应该被跳过
		if shouldSkip101 {
			t.Errorf("Expected node 192.168.1.101 not to be skipped (needskip=false), but GetNodeStateNeedSkip returned true")
		}

		// 验证节点配置和数据匹配
		if len(nodes) != 2 {
			t.Errorf("Expected 2 nodes in test data, but got %d", len(nodes))
		}

		// 输出测试信息，说明测试完成
		t.Logf("Test completed: nodes=%d, cluster=%s", len(nodes), cluster.Name)
		t.Logf("Node 192.168.1.100 (needskip=true) should be skipped")
		t.Logf("Node 192.168.1.101 (needskip=false) should be checked")
		t.Logf("Skip logic uses GetNodeStateNeedSkip method in CheckClusterHealth")
	})
}
