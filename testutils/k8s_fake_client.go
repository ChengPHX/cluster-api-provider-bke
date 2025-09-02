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

/*
 * 模拟客户端
 *
 */
package testutils

import (
	"context"
	"fmt"
	"net/http"

	"github.com/go-logr/logr"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/meta"
	v1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	fake5 "k8s.io/client-go/discovery/fake"
	"k8s.io/client-go/dynamic"
	fake1 "k8s.io/client-go/dynamic/fake"
	"k8s.io/client-go/kubernetes"
	fake2 "k8s.io/client-go/kubernetes/fake"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/record"
	"k8s.io/klog/v2"
	"sigs.k8s.io/controller-runtime/pkg/cache"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/config"
	"sigs.k8s.io/controller-runtime/pkg/healthz"
	fake3 "sigs.k8s.io/controller-runtime/pkg/manager"
	"sigs.k8s.io/controller-runtime/pkg/webhook"
)

// client
func TestGetRuntimeFakeClient(addToScheme []func(*runtime.Scheme) error,
	initObjs ...client.Object) (client.Client, *runtime.Scheme) {
	scheme := runtime.NewScheme()
	corev1.AddToScheme(scheme)

	if addToScheme != nil && len(addToScheme) > 0 {
		for i := range addToScheme {
			if err := addToScheme[i](scheme); err != nil {
				fmt.Println("Failed to register builder schemes", err)
			}
		}
	}
	var fakeClient client.Client
	if len(initObjs) > 0 {
		fakeClient = fake.NewClientBuilder().
			WithScheme(scheme).
			WithObjects(initObjs...).
			WithStatusSubresource(initObjs...).Build()
	} else {
		fakeClient = fake.NewClientBuilder().WithScheme(scheme).Build()
	}
	return fakeClient, scheme
}

// client
func TestGetClientGoFakeClient(apiResources []*v1.APIResourceList) kubernetes.Interface {
	clientset := fake2.NewSimpleClientset()

	if apiResources != nil && len(apiResources) > 0 {
		// 2. 获取 Discovery 接口并转换为 *fake.FakeDiscovery
		fakeDiscovery, ok := clientset.Discovery().(*fake5.FakeDiscovery)
		if !ok {
			fmt.Println("Discovery() did not return *fake.FakeDiscovery")
		}
		// 3. 注入 CRD API 资源数据
		fakeDiscovery.Resources = apiResources
	}
	return clientset
}

// client
func TestGetSimpleDynamicClientWithCustomListKinds(
	addToScheme func(*runtime.Scheme) error,
	listKinds map[schema.GroupVersionResource]string,
	initObjs ...runtime.Object) (dynamic.Interface, *runtime.Scheme) {
	scheme := runtime.NewScheme()
	if err := corev1.AddToScheme(scheme); err != nil {
		fmt.Println("Failed to register corev1 schemes", err)
		return nil, nil
	}
	if addToScheme != nil {
		if err := addToScheme(scheme); err != nil {
			fmt.Println("Failed to register builder schemes", err)
		}
	}
	var fakeClient dynamic.Interface

	if listKinds != nil && len(listKinds) > 0 && len(initObjs) > 0 {
		fakeClient = fake1.NewSimpleDynamicClientWithCustomListKinds(scheme, listKinds, initObjs...)
	} else {
		fakeClient = fake1.NewSimpleDynamicClientWithCustomListKinds(scheme, listKinds)
	}

	return fakeClient, scheme
}

// client
func TestGetManagerClient(addToScheme func(*runtime.Scheme) error,
	o ...client.Object) (*BocloudFakeManager, *runtime.Scheme) {
	scheme := runtime.NewScheme()
	if err := corev1.AddToScheme(scheme); err != nil {
		fmt.Println("Failed to register corev1 schemes", err)
		return nil, nil
	}
	if addToScheme != nil {
		if err := addToScheme(scheme); err != nil {
			fmt.Println("Failed to register builder schemes", err)
		}
	}
	var fakeClient client.Client
	if len(o) > 0 {
		fakeClient = fake.NewClientBuilder().WithScheme(scheme).WithObjects(o...).WithStatusSubresource(o...).Build()
	} else {
		fakeClient = fake.NewClientBuilder().WithScheme(scheme).Build()
	}
	mgr := &BocloudFakeManager{
		client: fakeClient,
		scheme: scheme,
		name:   "",
	}
	return mgr, scheme
}

// fackmanager
type BocloudFakeManager struct {
	client client.Client
	name   string
	scheme *runtime.Scheme
}

// GetHTTPClient
func (f *BocloudFakeManager) GetHTTPClient() *http.Client { return nil }

// GetFieldIndexer
func (f *BocloudFakeManager) GetFieldIndexer() client.FieldIndexer { return nil }

// GetEventRecorderFor
func (f *BocloudFakeManager) GetEventRecorderFor(name string) record.EventRecorder {
	// 1. 创建事件广播器
	eventBroadcaster := record.NewBroadcaster()

	// 3. 返回对应资源的事件记录器
	return eventBroadcaster.NewRecorder(
		f.scheme,
		corev1.EventSource{Component: name},
	)
}

// GetRESTMapper
func (f *BocloudFakeManager) GetRESTMapper() meta.RESTMapper { return nil }

// GetAPIReader
func (f *BocloudFakeManager) GetAPIReader() client.Reader { return f.client }

// Add
func (f *BocloudFakeManager) Add(runnable fake3.Runnable) error { return nil }

// Elected
func (f *BocloudFakeManager) Elected() <-chan struct{} { return nil }

// AddMetricsExtraHandler
func (f *BocloudFakeManager) AddMetricsExtraHandler(path string, handler http.Handler) error {
	return nil
}

// GetLogger
func (f *BocloudFakeManager) GetLogger() logr.Logger {
	return klog.NewKlogr()
}

// GetClient
func (f *BocloudFakeManager) GetClient() client.Client {
	return f.client
}

// GetScheme
func (f *BocloudFakeManager) GetScheme() *runtime.Scheme {
	return f.scheme
}

// GetCache
func (f *BocloudFakeManager) GetCache() cache.Cache {
	return nil
}

// Start
func (f *BocloudFakeManager) Start(ctx context.Context) error {
	return nil
}

// GetConfig
func (f *BocloudFakeManager) GetConfig() *rest.Config {
	return &rest.Config{}
}

// GetControllerOptions
func (f *BocloudFakeManager) GetControllerOptions() config.Controller {
	return config.Controller{}
}

// AddHealthzCheck
func (f *BocloudFakeManager) AddHealthzCheck(name string, check healthz.Checker) error {
	return nil
}

// AddReadyzCheck
func (f *BocloudFakeManager) AddReadyzCheck(name string, check healthz.Checker) error {
	return nil
}

// GetWebhookServer
func (f *BocloudFakeManager) GetWebhookServer() webhook.Server {
	return nil
}

// GetName
func (f *BocloudFakeManager) GetName() string {
	return f.name
}
