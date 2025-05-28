package kube

import (
	"fmt"
	"strings"

	"github.com/pkg/errors"
	"go.uber.org/zap"
	"gopkg.openfuyao.cn/bkeagent/utils/mfutil"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	kerrors "k8s.io/apimachinery/pkg/util/errors"

	bkev1beta1 "gopkg.openfuyao.cn/cluster-api-provider-bke/api/v1beta1"
	labelhelper "gopkg.openfuyao.cn/cluster-api-provider-bke/utils/label"
)

func (c *Client) CheckClusterHealth(cluster *bkev1beta1.BKECluster, currentVersion string) error {
	log := c.Log
	// check cluster health
	nodeLi, err := c.ListNodes(nil)
	if err != nil {
		return err
	}
	if currentVersion == "" {
		currentVersion = cluster.Spec.ClusterConfig.Cluster.KubernetesVersion
	}
	errs := []error{}
	for _, node := range nodeLi.Items {
		if NodeReady(&node) {
			cluster.SetNodeStateWithMessage(GetNodeIP(&node), bkev1beta1.NodeReady, "")
		}

		if err := c.NodeHealthCheckAll(&node, currentVersion, log); err != nil {
			cluster.SetNodeStateWithMessage(GetNodeIP(&node), bkev1beta1.NodeNotReady, err.Error())
			log.Debugf("node %q health check failed: %v", node.Name, err)
			errs = append(errs, errors.Errorf("node %q health check failed: %v", node.Name, err))
		}
	}
	if len(errs) > 0 {
		return kerrors.NewAggregate(errs)
	}

	log.Infof("cluster %q health check pass", cluster.Name)
	return nil
}

func (c *Client) CheckComponentHealth(node *corev1.Node) error {
	var errs []error
	for _, component := range mfutil.ControlPlaneComponents {
		pod, err := c.GetPod(metav1.NamespaceSystem, StaticPodName(component, node.Name))
		if err != nil {
			errs = append(errs, errors.Errorf("get pod %s/%s failed: %v", metav1.NamespaceSystem, StaticPodName(component, node.Name), err))
			continue
		}
		if pod.Status.Phase != corev1.PodRunning {
			errs = append(errs, errors.Errorf("pod %s/%s is not in running phase, current phase is %q", metav1.NamespaceSystem, StaticPodName(component, node.Name), pod.Status.Phase))
		}
	}
	return kerrors.NewAggregate(errs)
}

// ComponentCheck 定义需要检查的命名空间和对应的 Pod 前缀
type ComponentCheck struct {
	Namespace string
	Prefixes  []string
}

// 全局配置：定义需要检查的组件及其命名空间和前缀
var componentChecks = []ComponentCheck{
	{
		Namespace: "ingress-nginx",
		Prefixes:  []string{"ingress-nginx-controller"},
	},
	{
		Namespace: "kube-system",
		Prefixes: []string{
			"calico-kube-controllers",
			"calico-node",
			"coredns",
			"etcd-",
			"kube-apiserver-",
			"kube-controller-manager-",
			"kube-proxy-",
			"kube-scheduler-",
			"metrics-server-",
		},
	},
	{
		Namespace: "monitoring",
		Prefixes: []string{
			"alertmanager-main-",
			"blackbox-exporter-",
			"kube-state-metrics-",
			"node-exporter-",
			"prometheus-k8s-",
			"prometheus-operator-",
		},
	},
	{
		Namespace: "openfuyao-system",
		Prefixes: []string{
			"application-management-service-",
			"console-service-",
			"console-website-",
			//"installer-service-",
			//"installer-website-",
			"local-harbor-", // 匹配所有 local-harbor- 开头的 Pod
			"marketplace-service-",
			"monitoring-service-",
			"oauth-server-",
			"oauth-webhook-",
			"plugin-management-service-",
			"user-management-operator-",
			"web-terminal-service-",
		},
	},
	{
		Namespace: "openfuyao-system-controller",
		Prefixes:  []string{"openfuyao-system-controller-"},
	},
}

// CheckAllComponentsHealth check all components health
func (c *Client) CheckAllComponentsHealth(node *corev1.Node) error {
	var errs []error
	for _, check := range componentChecks {
		if err := c.processComponentCheck(check, node); err != nil {
			errs = append(errs, err)
		}
	}
	return kerrors.NewAggregate(errs)
}

func (c *Client) processComponentCheck(check ComponentCheck, node *corev1.Node) error {
	pods, err := c.getPods(check.Namespace)
	if err != nil {
		return fmt.Errorf("list pods in %s failed: %v (node %s)", check.Namespace, err, node.Name)
	}

	var errs []error
	for _, prefix := range check.Prefixes {
		if err := c.verifyComponentPods(pods, prefix, check.Namespace, node); err != nil {
			errs = append(errs, err)
		}
	}
	return kerrors.NewAggregate(errs)
}

func (c *Client) getPods(namespace string) ([]corev1.Pod, error) {
	list, err := c.ClientSet.CoreV1().Pods(namespace).List(c.Ctx, metav1.ListOptions{})
	if err != nil {
		return nil, err
	}
	return list.Items, nil
}

func (c *Client) verifyComponentPods(pods []corev1.Pod, prefix string, namespace string, node *corev1.Node) error {
	matched := filterPodsWithPrefix(pods, prefix)
	if len(matched) == 0 {
		return fmt.Errorf("no pods with prefix '%s' in %s (node %s)", prefix, namespace, node.Name)
	}

	var errs []error
	for _, pod := range matched {
		if pod.Status.Phase != corev1.PodRunning {
			errs = append(errs, fmt.Errorf("pod %s/%s status: %s", pod.Namespace, pod.Name, pod.Status.Phase))
		}
	}
	return kerrors.NewAggregate(errs)
}

func filterPodsWithPrefix(pods []corev1.Pod, prefix string) []corev1.Pod {
	filtered := make([]corev1.Pod, 0)
	for _, pod := range pods {
		if strings.HasPrefix(pod.Name, prefix) {
			filtered = append(filtered, pod)
		}
	}
	return filtered
}

func (c *Client) NodeHealthCheck(node *corev1.Node, expectVersion string, log *zap.SugaredLogger) error {
	return c.nodeHealthCheck(node, expectVersion, log, c.CheckComponentHealth)
}

// NodeHealthCheckAll check single node health all components
func (c *Client) NodeHealthCheckAll(node *corev1.Node, expectVersion string, log *zap.SugaredLogger) error {
	return c.nodeHealthCheck(node, expectVersion, log, c.CheckAllComponentsHealth)
}

// 统一的健康检查基础函数
func (c *Client) nodeHealthCheck(
	node *corev1.Node,
	expectVersion string,
	log *zap.SugaredLogger,
	componentCheckFunc func(*corev1.Node) error,
) error {
	// Step 1: 检查节点就绪状态
	if err := checkNodeReady(node); err != nil {
		return err
	}

	// Step 2: 检查节点版本
	if err := checkNodeVersion(node, expectVersion); err != nil {
		return err
	}

	// Step 3: 主节点组件检查
	if labelhelper.IsMasterNode(node) {
		if err := componentCheckFunc(node); err != nil {
			return err
		}
	}

	log.Debugf("node %q health status pass check", node.Name)
	return nil
}

// 检查节点就绪状态
func checkNodeReady(node *corev1.Node) error {
	for _, condition := range node.Status.Conditions {
		if condition.Type == corev1.NodeReady && condition.Status != corev1.ConditionTrue {
			return fmt.Errorf("node %s is not ready", node.Name)
		}
	}
	return nil
}

// 检查节点版本
func checkNodeVersion(node *corev1.Node, expectVersion string) error {
	if expectVersion == "" {
		return nil
	}
	if node.Status.NodeInfo.KubeletVersion != expectVersion {
		return fmt.Errorf("node %q version %q is not match bkeCluster KubernetesVersion %q",
			node.Name, node.Status.NodeInfo.KubeletVersion, expectVersion)
	}
	return nil
}

func StaticPodName(component, nodeName string) string {
	return fmt.Sprintf("%s-%s", component, nodeName)
}

func NodeReady(node *corev1.Node) bool {
	for _, condition := range node.Status.Conditions {
		if condition.Type == corev1.NodeReady && condition.Status == corev1.ConditionTrue {
			return true
		}
	}
	return false
}
