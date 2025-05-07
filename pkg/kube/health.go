package kube

import (
	"fmt"

	"gitcode.com/openfuyao/bkeagent/utils/mfutil"
	"github.com/pkg/errors"
	"go.uber.org/zap"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	kerrors "k8s.io/apimachinery/pkg/util/errors"

	bkev1beta1 "gitcode.com/openfuyao/cluster-api-provider-bke/api/v1beta1"
	labelhelper "gitcode.com/openfuyao/cluster-api-provider-bke/utils/label"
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

		if err := c.NodeHealthCheck(&node, currentVersion, log); err != nil {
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

func (c *Client) NodeHealthCheck(node *corev1.Node, expectVersion string, log *zap.SugaredLogger) error {
	// step 1 check node Status
	for _, condition := range node.Status.Conditions {
		if condition.Type == corev1.NodeReady && condition.Status != corev1.ConditionTrue {
			return fmt.Errorf("node %s is not ready", node.Name)
		}
	}
	// step 2 check node version
	if expectVersion != "" {
		if node.Status.NodeInfo.KubeletVersion != expectVersion {
			return fmt.Errorf("node %q version %q is not match bkeCluster KubernetesVersion %q", node.Name, node.Status.NodeInfo.KubeletVersion, expectVersion)
		}
	}

	// step 3 get k8s component static pod Status (need in running Status)
	if labelhelper.IsMasterNode(node) {
		if err := c.CheckComponentHealth(node); err != nil {
			return err
		}
	}
	log.Debugf("node %q health Status pass check", node.Name)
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
