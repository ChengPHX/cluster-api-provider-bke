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

package testutils

import (
	"context"
	"fmt"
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
	"net/http"
	"sigs.k8s.io/controller-runtime/pkg/cache"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/config"
	"sigs.k8s.io/controller-runtime/pkg/healthz"
	fake3 "sigs.k8s.io/controller-runtime/pkg/manager"
	"sigs.k8s.io/controller-runtime/pkg/webhook"
)

func TestGetRuntimeFakeClient(addToScheme []func(*runtime.Scheme) error, initObjs ...client.Object) (client.Client, *runtime.Scheme) {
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
		fakeClient = fake.NewClientBuilder().WithScheme(scheme).WithObjects(initObjs...).WithStatusSubresource(initObjs...).Build()
	} else {
		fakeClient = fake.NewClientBuilder().WithScheme(scheme).Build()
	}
	return fakeClient, scheme
}
func TestGetClientGoFakeClient(apiResources []*v1.APIResourceList) kubernetes.Interface {
	clientset := fake2.NewSimpleClientset()

	if apiResources != nil && len(apiResources) > 0 {
		// 2. 获取 Discovery 接口并转换为 *fake.FakeDiscovery
		fakeDiscovery, ok := clientset.Discovery().(*fake5.FakeDiscovery)
		if !ok {
			panic("Discovery() did not return *fake.FakeDiscovery")
		}
		// 3. 注入 CRD API 资源数据
		fakeDiscovery.Resources = apiResources
	}
	return clientset
}
func TestGetSimpleDynamicClientWithCustomListKinds(addToScheme func(*runtime.Scheme) error, listKinds map[schema.GroupVersionResource]string, initObjs ...runtime.Object) (dynamic.Interface, *runtime.Scheme) {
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
func TestGetManagerClient(addToScheme func(*runtime.Scheme) error, o ...client.Object) (*BocloudFakeManager, *runtime.Scheme) {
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
	mgr.GetHTTPClient()
	mgr.GetFieldIndexer()
	mgr.GetEventRecorderFor("")
	mgr.GetRESTMapper()
	mgr.GetAPIReader()
	mgr.GetLogger()
	mgr.GetClient()
	mgr.GetScheme()
	mgr.GetCache()
	mgr.GetClient()
	mgr.GetControllerOptions()
	mgr.GetWebhookServer()
	mgr.GetName()
	mgr.Add(nil)
	mgr.Elected()
	mgr.AddMetricsExtraHandler("", nil)
	mgr.AddHealthzCheck("", nil)
	mgr.AddReadyzCheck("", nil)
	return mgr, scheme
}

type BocloudFakeManager struct {
	client client.Client
	name   string
	scheme *runtime.Scheme
}

func (f *BocloudFakeManager) GetHTTPClient() *http.Client          { return nil }
func (f *BocloudFakeManager) GetFieldIndexer() client.FieldIndexer { return nil }
func (f *BocloudFakeManager) GetEventRecorderFor(name string) record.EventRecorder {
	// 1. 创建事件广播器
	eventBroadcaster := record.NewBroadcaster()

	// 3. 返回对应资源的事件记录器
	return eventBroadcaster.NewRecorder(
		f.scheme,
		corev1.EventSource{Component: name},
	)
}
func (f *BocloudFakeManager) GetRESTMapper() meta.RESTMapper    { return nil }
func (f *BocloudFakeManager) GetAPIReader() client.Reader       { return f.client }
func (f *BocloudFakeManager) Add(runnable fake3.Runnable) error { return nil }
func (f *BocloudFakeManager) Elected() <-chan struct{}          { return nil }
func (f *BocloudFakeManager) AddMetricsExtraHandler(path string, handler http.Handler) error {
	//return f.AddMetricsExtraHandler(path, handler)
	return nil
}
func (f *BocloudFakeManager) GetLogger() logr.Logger {
	return klog.NewKlogr()
}
func (f *BocloudFakeManager) GetClient() client.Client {
	return f.client
}
func (f *BocloudFakeManager) GetScheme() *runtime.Scheme {
	return f.scheme
}
func (f *BocloudFakeManager) GetCache() cache.Cache {
	return nil
}
func (f *BocloudFakeManager) Start(ctx context.Context) error {
	return nil
}
func (f *BocloudFakeManager) GetConfig() *rest.Config {
	return &rest.Config{}
}
func (f *BocloudFakeManager) GetControllerOptions() config.Controller {
	return config.Controller{}
}
func (f *BocloudFakeManager) AddHealthzCheck(name string, check healthz.Checker) error {
	return nil
}
func (f *BocloudFakeManager) AddReadyzCheck(name string, check healthz.Checker) error {
	return nil
}
func (f *BocloudFakeManager) GetWebhookServer() webhook.Server {
	return nil
}
func (f *BocloudFakeManager) GetName() string {
	return f.name
}
