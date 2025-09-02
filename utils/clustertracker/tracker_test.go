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

	v12 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/rest"
	ctrl "sigs.k8s.io/controller-runtime"
	client2 "sigs.k8s.io/controller-runtime/pkg/client"

	bkev1beta1 "gopkg.openfuyao.cn/bkecommon/cluster/api/v1beta1"
	confv1beta1 "gopkg.openfuyao.cn/bkecommon/cluster/api/v1beta1"
	bkenode "gopkg.openfuyao.cn/bkecommon/cluster/node"
	"gopkg.openfuyao.cn/cluster-api-provider-bke/api/v1beta1"
	"gopkg.openfuyao.cn/cluster-api-provider-bke/testutils"
	"gopkg.openfuyao.cn/cluster-api-provider-bke/utils/log"
)

var initCluster = &bkev1beta1.BKECluster{
	ObjectMeta: v12.ObjectMeta{
		Name:      "bkecluster-sample",
		Namespace: "kube-system",
	},
	Spec: confv1beta1.BKEClusterSpec{
		ClusterConfig: &confv1beta1.BKEConfig{
			Cluster: confv1beta1.Cluster{
				ImageRepo: confv1beta1.Repo{
					Domain: "deploy.bocloud.k8s",
					Ip:     "172.28.8.237",
					Port:   "40443",
					Prefix: "kubernetes",
				},
				KubernetesVersion: "v1.29.1",
			},
			Nodes: []confv1beta1.Node{
				{
					Role:     []string{bkenode.MasterWorkerNodeRole},
					IP:       "localhost",
					Port:     "6443",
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

func init() {
	initMgr, _ = testutils.TestGetManagerClient(v1beta1.AddToScheme)

	bkeLog = v1beta1.NewBKELogger(initLog, initMgr.GetEventRecorderFor("bke-cluster"), initCluster)
}

func TestClusterTrackerTracker(t *testing.T) {
	t.Run("Tracker", func(t *testing.T) {

		cxt := context.Background()
		client, _ := testutils.TestGetRuntimeFakeClient([]func(*runtime.Scheme) error{v1beta1.AddToScheme})
		slog := log.Named("BkeCluster").With("ut", "bkeCluster", "consts", "consts")
		restConfig := &rest.Config{}
		ccto := ClusterCacheTrackerOptions{
			Log:                 slog,
			ControllerName:      clusterCacheControllerName,
			SecretCachingClient: client,
		}
		setDefaultOptions(&ccto)

		mgr, err := ctrl.NewManager(restConfig, ctrl.Options{})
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
		//cct.getClusterAccessor(objectKey)

		cct.newClusterAccessor(cxt, objectKey, bkeLog, Index{})
		cct.runningOnWorkloadCluster(cxt, client, objectKey)
		cct.createHTTPClientAndMapper(restConfig, objectKey)
		cct.createUncachedClient(restConfig, objectKey, nil, mgr.GetRESTMapper())
		cct.createCachedClient(cxt, restConfig, objectKey, nil, mgr.GetRESTMapper(), []Index{}, bkeLog)
		//cct.deleteAccessor(cxt, objectKey)
		//cct.healthCheckCluster(cxt, nil)

		hci := healthCheckInput{}

		hci.setDefaults()

		AllowTrackerRemoteCluster((*v1beta1.BKECluster)(initCluster))

		newClientWithTimeout(client, 10*time.Second)

	})
}
