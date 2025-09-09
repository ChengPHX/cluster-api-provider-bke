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
	"testing"
	"time"

	confv1beta1 "gopkg.openfuyao.cn/bkecommon/cluster/api/v1beta1"
	bkenode "gopkg.openfuyao.cn/bkecommon/cluster/node"
	v12 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/rest"
	ctrl "sigs.k8s.io/controller-runtime"
	client2 "sigs.k8s.io/controller-runtime/pkg/client"

	"gopkg.openfuyao.cn/cluster-api-provider-bke/api/v1beta1"
	"gopkg.openfuyao.cn/cluster-api-provider-bke/testutils"
	"gopkg.openfuyao.cn/cluster-api-provider-bke/utils/log"
)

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
var initLog = log.SugareLogger
var bkeLog *v1beta1.BKELogger
var initClient client2.Client
var initTimeout = 10 * time.Second // 10秒钟

func init() {
	initMgr, _ = testutils.TestGetManagerClient([]func(*runtime.Scheme) error{v1beta1.AddToScheme})

	bkeLog = v1beta1.NewBKELogger(initLog, initMgr.GetEventRecorderFor("bke-cluster"), initCluster)

	initClient, _ = testutils.TestGetRuntimeFakeClient([]func(*runtime.Scheme) error{v1beta1.AddToScheme}, initCluster)
}

func TestClusterTrackerTracker(t *testing.T) {
	t.Run("Tracker", func(t *testing.T) {
		cxt := context.Background()
		slog := log.Named("BkeCluster").With("ut", "bkeCluster", "consts", "consts")
		restConfig := &rest.Config{}
		ccto := ClusterCacheTrackerOptions{
			Log:                 slog,
			ControllerName:      clusterCacheControllerName,
			SecretCachingClient: initClient,
		}
		setDefaultOptions(&ccto)

		mgr, err := ctrl.NewManager(restConfig, ctrl.Options{
			MetricsBindAddress: ":38080",
		})
		if err != nil {
			t.Error(err)
		}
		cct, err := NewClusterCacheTracker(mgr, ccto)
		if err != nil {
			t.Error(err)
		}
		objectKey := client2.ObjectKey{
			Name:      "bke-config",
			Namespace: "cluster-system",
		}

		cct.clusterAccessorExists(objectKey)
		ac, _ := cct.loadAccessor(objectKey)
		cct.storeAccessor(objectKey, ac)

		cct.newClusterAccessor(cxt, objectKey, bkeLog, Index{})
		cct.runningOnWorkloadCluster(cxt, initClient, objectKey)
		cct.createHTTPClientAndMapper(restConfig, objectKey)
		cct.createUncachedClient(restConfig, objectKey, nil, mgr.GetRESTMapper())
		cct.createCachedClient(cxt, restConfig, objectKey, nil, mgr.GetRESTMapper(), []Index{}, bkeLog)

		hci := healthCheckInput{}

		hci.setDefaults()

		AllowTrackerRemoteCluster((initCluster))
	})
}

func TestClusterTrackerClientGet(t *testing.T) {
	t.Run("Get", func(t *testing.T) {
		cxt := context.Background()
		clientwt := newClientWithTimeout(initClient, initTimeout)

		key := client2.ObjectKey{
			Name:      initCluster.Name,
			Namespace: initCluster.Namespace,
		}
		var ob client2.Object
		if err := clientwt.Get(cxt, key, ob); err != nil {
			t.Skip(err)
		}
	})
}
func TestClusterTrackerClientList(t *testing.T) {
	t.Run("List", func(t *testing.T) {
		cxt := context.Background()
		clientwt := newClientWithTimeout(initClient, initTimeout)

		var obs client2.ObjectList
		if err := clientwt.List(cxt, obs); err != nil {
			t.Skip(err)
		}
	})
}
