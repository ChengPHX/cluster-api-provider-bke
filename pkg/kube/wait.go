/******************************************************************
 * Copyright (c) 2025 Bocloud Technologies Co., Ltd.
 * installer is licensed under Mulan PSL v2.
 * You can use this software according to the terms and conditions of the Mulan PSL v2.
 * You may obtain n copy of Mulan PSL v2 at:
 *          http://license.coscl.org.cn/MulanPSL2
 * THIS SOFTWARE IS PROVIDED ON AN "AS IS" BASIS, WITHOUT WARRANTIES OF ANY KIND,
 * EITHER EXPRESS OR IMPLIED, INCLUDING BUT NOT LIMITED TO NON-INFRINGEMENT,
 * MERCHANTABILITY OR FIT FOR A PARTICULAR PURPOSE.
 * See the Mulan PSL v2 for more details.
 ******************************************************************/

package kube

import (
	"context"
	"fmt"
	"time"

	"go.uber.org/zap"
	"helm.sh/helm/v3/pkg/kube"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/cli-runtime/pkg/genericclioptions"
	"k8s.io/cli-runtime/pkg/resource"
	"k8s.io/client-go/dynamic"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"

	bkev1beta1 "gopkg.openfuyao.cn/cluster-api-provider-bke/api/v1beta1"
)

const (
	WaitTimeout  = 4 * time.Minute
	WaitInterval = 2 * time.Second
)

type waiter struct {
	// The object to wait for.
	unstructuredObj *unstructured.Unstructured
	namespace       string
	name            string
	block           bool
	timeout         time.Duration
	interval        time.Duration
	checker         *readyChecker
	ctx             context.Context
}

type readyChecker struct {
	client        *kubernetes.Clientset
	dynamicClient dynamic.Interface
	log           *zap.SugaredLogger
	bkeLog        *bkev1beta1.BKELogger
	pausedAsReady bool
	fullComplete  bool

	// 添加Helm客户端引用
	helmClient *kube.Client
}

// waitWithHelm waits for the specified unstructured Kubernetes object
// using Helm's wait mechanism via the checker's helmClient.
// It wraps the object into a kube.ResourceList and delegates the waiting logic.
func (w *waiter) waitWithHelm(obj *unstructured.Unstructured, task *Task) error {
	resources := kube.ResourceList{
		&resource.Info{Object: obj},
	}
	// 直接使用 checker 中的 helmClient
	return w.checker.helmClient.Wait(resources, task.Timeout)
}

// NewClient 创建一个 Helm 的 kube.Client
func NewClient(getter genericclioptions.RESTClientGetter) *kube.Client {
	if getter == nil {
		// 使用 in-cluster 配置
		config, err := rest.InClusterConfig()
		if err != nil {
			// 记录错误日志并抛出异常
			panic(fmt.Sprintf("Failed to load in-cluster config: %v", err))
		}
		return kube.New(&genericclioptions.ConfigFlags{
			APIServer:   &config.Host,
			CAFile:      &config.CAFile,
			BearerToken: &config.BearerToken,
		})
	}
	return kube.New(getter)
}

// 修改Wait方法以使用Helm的Wait功能
func (c *Client) Wait(obj *unstructured.Unstructured, task *Task) error {

	// 对于自定义资源（如Paas），使用我们自己的实现
	return newWaiterFromUnstructured(obj).
		setPoller(task).
		setChecker(c).
		waitWithHelm(obj, task)
}
func (w *waiter) setPoller(task *Task) *waiter {
	w.timeout = task.Timeout
	w.interval = task.Interval
	w.block = task.Block
	return w
}

func (w *waiter) setChecker(c *Client) *waiter {
	w.checker = newCheckerFromKubeClient(c)
	w.checker.fullComplete = w.block
	w.ctx = c.Ctx
	return w
}

func newCheckerFromKubeClient(c *Client) *readyChecker {
	return &readyChecker{
		client:        c.ClientSet,
		dynamicClient: c.DynamicClient,
		log:           c.Log,
		bkeLog:        c.BKELog,
		pausedAsReady: true,
		helmClient:    NewClient(nil),
	}
}
func newWaiterFromUnstructured(obj *unstructured.Unstructured) *waiter {
	return &waiter{
		unstructuredObj: obj,
		namespace:       obj.GetNamespace(),
		name:            obj.GetName(),
	}
}

// ProductStatus defines the desired state of product status
type ProductStatus struct {
	Name           string            `json:"name"`
	StartTime      *metav1.Time      `json:"startTime,omitempty"`
	UpdateTime     *metav1.Time      `json:"updateTime,omitempty"`
	CompletionTime *metav1.Time      `json:"completionTime,omitempty"`
	Health         bool              `json:"health"`
	Component      []ComponentStatus `json:"component,omitempty"`
	Reason         string            `json:"reason"`
}

// ComponentStatus defines the desired state of component status
type ComponentStatus struct {
	Name     string `json:"name"`
	Resource string `json:"resource"`
	Health   bool   `json:"componentHealth"`
	Message  string `json:"message"`
}

var paasProductComponentStatus map[string]map[string]bool
