/*
Copyright The Helm Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.

Original file: https://github.com/helm/helm/blob/v3.2.0/pkg/kube/wait.go
*/

package kube

import (
	"context"
	"fmt"
	"helm.sh/helm/v3/pkg/kube"
	"k8s.io/cli-runtime/pkg/genericclioptions"
	"k8s.io/client-go/rest"
	"time"

	"go.uber.org/zap"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/cli-runtime/pkg/resource"
	"k8s.io/client-go/dynamic"
	"k8s.io/client-go/kubernetes"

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

func (w *waiter) waitWithHelm(obj *unstructured.Unstructured, task *Task) error {
	resource := resource.Info{
		Object: obj,
	}
	resources := kube.ResourceList{&resource}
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
