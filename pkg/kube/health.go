package kube

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/pkg/errors"
	"go.uber.org/zap"
	"gopkg.openfuyao.cn/bkeagent/utils/mfutil"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	kerrors "k8s.io/apimachinery/pkg/util/errors"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"

	bkev1beta1 "gopkg.openfuyao.cn/cluster-api-provider-bke/api/v1beta1"
	labelhelper "gopkg.openfuyao.cn/cluster-api-provider-bke/utils/label"
)

const DefaultAPICallTimeout = 30 * time.Second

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

		if err := c.NodeHealthCheck(&node, currentVersion, log); err != nil {
			cluster.SetNodeStateWithMessage(GetNodeIP(&node), bkev1beta1.NodeNotReady, err.Error())
			log.Debugf("node %q health check failed: %v", node.Name, err)
			errs = append(errs, errors.Errorf("node %q health check failed: %v", node.Name, err))
		}
	}

	cfg, err := rest.InClusterConfig() // 集群内运行；如需本地调试用 clientcmd
	if err != nil {
		panic(err)
	}
	cli, err := kubernetes.NewForConfig(cfg)
	if err != nil {
		panic(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), DefaultAPICallTimeout)

	defer cancel()

	if err := CheckClusterComponentsHealthy(ctx, cli, componentChecks); err != nil {
		errs = append(errs, errors.Errorf("cluster %q health check failed: %v", cluster.Name, err))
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

// CheckClusterComponentsHealthy 严格要求：同一前缀的所有 Pod 均 Running+Ready
func CheckClusterComponentsHealthy(ctx context.Context, cli kubernetes.Interface, cfgs []ComponentCheck) error {
	for _, grp := range cfgs {
		pods, err := cli.CoreV1().Pods(grp.Namespace).List(ctx, metav1.ListOptions{})
		if err != nil {
			return fmt.Errorf("list pods in ns %q failed: %w", grp.Namespace, err)
		}

		for _, prefix := range grp.Prefixes {
			ok, reason := verifyAllPodsReady(prefix, pods.Items)
			if !ok {
				return fmt.Errorf("component %q in ns %q not ready: %s", prefix, grp.Namespace, reason)
			}
		}
	}
	return nil
}

// verifyAllPodsReady 返回 false 表示：
//  1. 该前缀下没有 Pod；或 2) 至少一个 Pod 未 Running+Ready
func verifyAllPodsReady(prefix string, pods []corev1.Pod) (bool, string) {
	var (
		total    int
		notReady []string
	)

	for _, p := range pods {
		if !strings.HasPrefix(p.Name, prefix) {
			continue
		}
		total++

		if p.Status.Phase != corev1.PodRunning || !isPodReady(&p) {
			notReady = append(notReady, p.Name)
		}
	}
	switch {
	case total == 0:
		return false, "no pod found"
	case len(notReady) > 0:
		return false, fmt.Sprintf("pods not ready: %v", notReady)
	default:
		return true, ""
	}
}

// 判断 Pod Ready 条件
func isPodReady(p *corev1.Pod) bool {
	for _, c := range p.Status.Conditions {
		if c.Type == corev1.PodReady && c.Status == corev1.ConditionTrue {
			return true
		}
	}
	return false
}

func (c *Client) NodeHealthCheck(node *corev1.Node, expectVersion string, log *zap.SugaredLogger) error {
	return c.nodeHealthCheck(node, expectVersion, log, c.CheckComponentHealth)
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
