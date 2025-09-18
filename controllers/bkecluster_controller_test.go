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
package controllers

import (
	"context"
	"fmt"
	"os"
	"testing"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	v1beta12 "gopkg.openfuyao.cn/bkeagent/api/v1beta1"
	"gopkg.openfuyao.cn/bkecommon"
	confv1beta1 "gopkg.openfuyao.cn/bkecommon/cluster/api/v1beta1"
	bkenode "gopkg.openfuyao.cn/bkecommon/cluster/node"
	corev1 "k8s.io/api/core/v1"
	v12 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	clusterv1 "sigs.k8s.io/cluster-api/api/v1beta1"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/controller"

	"gopkg.openfuyao.cn/cluster-api-provider-bke/api/v1beta1"
	"gopkg.openfuyao.cn/cluster-api-provider-bke/testutils"
	"gopkg.openfuyao.cn/cluster-api-provider-bke/utils/label"
)

var initUid = types.UID("xdasdfweradzdfwef")
var initBr BKEClusterReconciler
var initCtx = context.Background()
var initNodes = []confv1beta1.Node{
	{
		Hostname: "cluster",
		Port:     "22",
		IP:       "127.0.0.1",
		Role:     []string{bkenode.MasterWorkerNodeRole, bkenode.EtcdNodeRole},
	},
}
var initBkeCluster = v1beta1.BKECluster{
	ObjectMeta: v12.ObjectMeta{
		Name:      "bkecluster",
		Namespace: "kube-system",
		OwnerReferences: []v12.OwnerReference{
			{
				Kind:       "Cluster",
				APIVersion: fmt.Sprintf("%s/%s", v1beta1.GroupVersion.Group, v1beta1.GroupVersion.Version),
			},
		},
		Annotations: map[string]string{
			bkecommon.BKEClusterFromAnnotationKey: "",
		},
	},
	Status: confv1beta1.BKEClusterStatus{
		NodesStatus: confv1beta1.NodesStates{
			{
				Node:      initNodes[0],
				StateCode: 200,
			},
		},
	},
	Spec: confv1beta1.BKEClusterSpec{
		ControlPlaneEndpoint: confv1beta1.APIEndpoint{
			Host: "127.0.0.1",
			Port: int32(6443),
		},
		ClusterConfig: &confv1beta1.BKEConfig{
			Cluster: confv1beta1.Cluster{
				ImageRepo: confv1beta1.Repo{
					Domain: "deploy.bocloud.k8s",
					Port:   "40443",
					Prefix: "kubernetes",
				},
				KubernetesVersion: "v1.23.17",
			},
			Nodes:       initNodes,
			Addons:      nil,
			CustomExtra: nil,
		},
	},
}
var initCluster = clusterv1.Cluster{
	ObjectMeta: v12.ObjectMeta{
		Name:      "bkecluster",
		Namespace: "kube-system",
	},
	Status: clusterv1.ClusterStatus{
		Conditions: clusterv1.Conditions{{Status: corev1.ConditionTrue}},
	},
}
var initBkeMachine = v1beta1.BKEMachine{
	ObjectMeta: v12.ObjectMeta{
		Name:      "bkecluster",
		Namespace: "kube-system",
		Labels: map[string]string{
			label.WorkerNodeHost: "127.0.0.1",
		},
		UID: initUid,
		OwnerReferences: []v12.OwnerReference{
			{Kind: "Machine",
				APIVersion: fmt.Sprintf("%s/%s", v1beta1.GroupVersion.Group, v1beta1.GroupVersion.Version)},
		},
	},
}
var initCommand = v1beta12.Command{
	ObjectMeta: v12.ObjectMeta{
		Namespace: initBkeCluster.Namespace,
		Annotations: map[string]string{
			clusterv1.ClusterNameLabel: initBkeCluster.Name,
		},
		Labels: map[string]string{
			clusterv1.ClusterNameLabel: initBkeCluster.Name,
		},
		OwnerReferences: []v12.OwnerReference{{UID: initUid}},
	},
}
var initMgr *testutils.BocloudFakeManager
var initManager ctrl.Manager
var initLog *zap.SugaredLogger
var initBkeMachineReconciler BKEMachineReconciler

func init() {
	initLog = newLog()
	initMgr, _ = testutils.TestGetManagerClient([]func(*runtime.Scheme) error{v1beta1.AddToScheme,
		v1beta12.AddToScheme, clusterv1.AddToScheme}, &initBkeCluster, &initCommand, &initCluster, &initBkeMachine)

	options := ctrl.Options{
		Scheme: initMgr.GetScheme(),
		Logger: initMgr.GetLogger(),
	}
	var err error
	initManager, err = ctrl.NewManager(initMgr.GetConfig(), options)
	if err != nil {
		fmt.Println(err)
	}

	initBkeMachineReconciler = BKEMachineReconciler{
		Client:   initMgr.GetClient(),
		Recorder: initMgr.GetEventRecorderFor("bke-cluster"),
		Scheme:   initMgr.GetScheme(),
	}
}
func newLog() *zap.SugaredLogger {
	// 1. 配置编码器（JSON格式，适合日志收集系统）
	encoderConfig := zap.NewProductionEncoderConfig()
	encoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder // 时间格式
	// 2. 创建核心（输出到文件+控制台）
	core := zapcore.NewCore(
		zapcore.NewJSONEncoder(encoderConfig),
		zapcore.NewMultiWriteSyncer(
			zapcore.AddSync(os.Stdout),
		),
		zap.InfoLevel, // 日志级别
	)

	return zap.New(core).Sugar()
}
func TestBKEClusterController(t *testing.T) {
	t.Run("TestBKEClusterController", func(t *testing.T) {
		initBr = BKEClusterReconciler{
			Client:     initMgr.GetClient(),
			RestConfig: initMgr.GetConfig(),
			Recorder:   initMgr.GetEventRecorderFor("bke-cluster"),
			Scheme:     initMgr.GetScheme(),
		}

		op := controller.Options{}
		initBr.SetupWithManager(initCtx, initManager, op)

		if _, err := initBr.controller.Reconcile(initCtx, ctrl.Request{
			NamespacedName: types.NamespacedName{Name: initBkeCluster.Name,
				Namespace: initBkeCluster.Namespace}}); err != nil {
			t.Error(err)
		}
	})
	t.Run("initNodeStatus", func(t *testing.T) {
		initBr.initNodeStatus(&initBkeCluster)
	})
	t.Run("computeAgentStatus", func(t *testing.T) {
		initBr.computeAgentStatus(&initBkeCluster)
	})
	t.Run("nodeToBKEClusterMapFunc", func(t *testing.T) {

		node := corev1.Node{
			ObjectMeta: v12.ObjectMeta{
				Name:      "bkecluster",
				Namespace: "kube-system",
				Annotations: map[string]string{
					clusterv1.ClusterNameAnnotation:      initBkeCluster.Name,
					clusterv1.ClusterNamespaceAnnotation: initBkeCluster.Namespace,
				},
			},
		}
		nodeToBKEClusterMapFunc(initCtx, initMgr.GetClient())(initCtx, &node)
	})
	t.Run("markBKEClusterHealthyStatus", func(t *testing.T) {
		markBKEClusterHealthyStatus(&initBkeCluster, confv1beta1.ClusterHealthState("normal"))
	})
	t.Run("clusterToBKEClusterMapFunc", func(t *testing.T) {
		returnFun := clusterToBKEClusterMapFunc(initCtx,
			v1beta1.GroupVersion.WithKind("BKECluster"), initMgr.GetClient(), &initBkeCluster)
		returnFun(context.Background(), &initCluster)
	})
}
