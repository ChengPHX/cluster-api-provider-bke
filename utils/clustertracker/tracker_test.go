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
package clustertracker

import (
	"context"
	"net/http/httptest"
	"testing"
	"time"

	confv1beta1 "gopkg.openfuyao.cn/bkecommon/cluster/api/v1beta1"
	bkenode "gopkg.openfuyao.cn/bkecommon/cluster/node"
	v13 "k8s.io/api/core/v1"
	v12 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/rest"
	ctrl "sigs.k8s.io/controller-runtime"
	client2 "sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/manager"

	"gopkg.openfuyao.cn/cluster-api-provider-bke/api/v1beta1"
	"gopkg.openfuyao.cn/cluster-api-provider-bke/testutils"
	"gopkg.openfuyao.cn/cluster-api-provider-bke/utils/log"
)

var initName = "bke-config-kubeconfig"
var initNamespace = "cluster-system"
var initBkeClusterNamespace = "kube-system"
var initNodePort = "6443"
var initCluster = &v1beta1.BKECluster{
	ObjectMeta: v12.ObjectMeta{
		Name:      "bkecluster-sample",
		Namespace: initBkeClusterNamespace,
	},
	Spec: confv1beta1.BKEClusterSpec{
		ClusterConfig: &confv1beta1.BKEConfig{
			Cluster: confv1beta1.Cluster{
				ImageRepo: confv1beta1.Repo{
					Domain: "deploy.bocloud.k8s",
					Port:   "40443",
					Prefix: "kubernetes",
				},
				KubernetesVersion: "v1.29.1",
			},
			Nodes: []confv1beta1.Node{
				{
					Role:     []string{bkenode.MasterWorkerNodeRole},
					IP:       "localhost",
					Port:     initNodePort,
					Username: "root",
					Password: "root#11",
				},
			},
			Addons:      nil,
			CustomExtra: nil,
		},
	},
}
var initMgr *testutils.BocloudFakeManager
var bkeLog *v1beta1.BKELogger
var initTimeout = 10 * time.Second // 10秒钟
var initRestConfig *rest.Config
var initTServer *httptest.Server
var initCxt = context.Background()
var initObjectKey client2.ObjectKey
var initCCt *ClusterCacheTracker
var initManager manager.Manager

func initFun() {
	pod := initPodFun()
	secret := initRestConfigFun()
	initMgr, _ = testutils.TestGetManagerClient([]func(*runtime.Scheme) error{
		v1beta1.AddToScheme, v13.AddToScheme,
	}, &secret, initCluster, &pod)

	bkeLog = v1beta1.NewBKELogger(testutils.NewLog(), initMgr.GetEventRecorderFor("bke-cluster"), initCluster)
}
func initRestConfigFun() v13.Secret {
	initRestConfig, initTServer = testutils.TestGetK8sServerHttp(map[string]interface{}{})
	rconfigBytes, _ := testutils.RestConfigToKubeConfig(initRestConfig, "asdf")
	secret := v13.Secret{
		ObjectMeta: v12.ObjectMeta{
			Name:      initName,
			Namespace: initNamespace,
		},
		Data: map[string][]byte{
			"value": rconfigBytes,
		},
	}
	return secret
}
func initPodFun() v13.Pod {
	pod := v13.Pod{
		ObjectMeta: v12.ObjectMeta{
			Name:      initName,
			Namespace: initNamespace,
		},
	}
	return pod
}

func TestMain(m *testing.M) {
	initFun()
	m.Run()
	if initTServer != nil {
		initTServer.Close()
	}
}
func TestClusterTrackerTracker(t *testing.T) {
	t.Run("Tracker", func(t *testing.T) {
		slog := log.Named("BkeCluster").With("ut", "bkeCluster", "consts", "consts")
		ccto := ClusterCacheTrackerOptions{Log: slog, ControllerName: clusterCacheControllerName}
		if initMgr != nil {
			ccto.SecretCachingClient = initMgr.GetClient()
		}
		setDefaultOptions(&ccto)
		ccto.Log = nil
		setDefaultOptions(&ccto)

		var err error
		if initManager, err = ctrl.NewManager(initRestConfig, ctrl.Options{MetricsBindAddress: ":38080"}); err != nil {
			t.Log(err)
		}
		if _, err := NewClusterCacheTracker(initManager, ccto); err != nil {
			t.Log(err)
		}
		ccto.ControllerName = ""

		if initCCt, err = NewClusterCacheTracker(initManager, ccto); err != nil {
			t.Log(err)
		}
		initObjectKey = client2.ObjectKey{Name: "bke-config", Namespace: initNamespace}
		wi := WatchInput{BKECluster: initCluster, Cluster: initObjectKey}
		if bkeLog != nil {
			wi.EventRecorder = bkeLog.Recorder
		}
		if initCCt != nil {
			if _, err := initCCt.getClusterAccessor(initCxt, wi); err != nil {
				t.Log(err)
			}
		}
	})
}

func TestClusterTrackerTracker1(t *testing.T) {
	t.Run("Tracker1", func(t *testing.T) {
		if initCCt != nil {
			initCCt.clusterAccessorExists(initObjectKey)
			ac, _ := initCCt.loadAccessor(initObjectKey)
			initCCt.storeAccessor(initObjectKey, ac)
			wi1 := WatchInput{BKECluster: initCluster, Cluster: initObjectKey}
			if bkeLog != nil {
				wi1.EventRecorder = bkeLog.Recorder
			}
			if _, err := initCCt.getClusterAccessor(initCxt, wi1); err != nil {
				t.Log(err)
			}
			initCCt.deleteAccessor(initCxt, initObjectKey)
			if initMgr != nil {
				initCCt.newClusterAccessor(initCxt, initObjectKey, bkeLog, Index{})
				initCCt.runningOnWorkloadCluster(initCxt, initMgr.GetClient(), initObjectKey)
				initCCt.controllerPodMetadata = initCluster.ObjectMeta.DeepCopy()
				initCCt.runningOnWorkloadCluster(initCxt, initMgr.GetClient(), initObjectKey)
			}
			initCCt.createHTTPClientAndMapper(initRestConfig, initObjectKey)
			initCCt.createUncachedClient(initRestConfig, initObjectKey, nil, initManager.GetRESTMapper())
			initCCt.createCachedClient(initCxt, initRestConfig, initObjectKey,
				nil, initManager.GetRESTMapper(), []Index{}, bkeLog)
			hci := healthCheckInput{}
			hci.setDefaults()
			AllowTrackerRemoteCluster((initCluster))
		}
	})
}

func TestClusterTrackerClientGet(t *testing.T) {
	t.Run("Get", func(t *testing.T) {

		if initMgr != nil {
			cxt := context.Background()
			clientwt := newClientWithTimeout(initMgr.GetClient(), initTimeout)

			key := client2.ObjectKey{
				Name:      initCluster.Name,
				Namespace: initCluster.Namespace,
			}
			var ob client2.Object
			if err := clientwt.Get(cxt, key, ob); err != nil {
				t.Skip(err)
			}
		}

	})
}
func TestClusterTrackerClientList(t *testing.T) {
	t.Run("List", func(t *testing.T) {
		if initMgr != nil {
			cxt := context.Background()
			clientwt := newClientWithTimeout(initMgr.GetClient(), initTimeout)

			var obs client2.ObjectList
			if err := clientwt.List(cxt, obs); err != nil {
				t.Skip(err)
			}
		}
	})
}
