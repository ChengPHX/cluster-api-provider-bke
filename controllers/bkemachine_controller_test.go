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
	"fmt"
	"testing"

	"github.com/blang/semver"
	agentv1beta1 "gopkg.openfuyao.cn/bkeagent/api/v1beta1"
	confv1beta1 "gopkg.openfuyao.cn/bkecommon/cluster/api/v1beta1"
	bkenode "gopkg.openfuyao.cn/bkecommon/cluster/node"
	corev1 "k8s.io/api/core/v1"
	v12 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	v1beta12 "sigs.k8s.io/cluster-api/api/v1beta1"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/controller"

	"gopkg.openfuyao.cn/cluster-api-provider-bke/api/v1beta1"
	"gopkg.openfuyao.cn/cluster-api-provider-bke/pkg/command"
)

var initBkeMachineReconciler BKEMachineReconciler
var initMachine = v1beta12.Machine{
	ObjectMeta: v12.ObjectMeta{
		Name:      "bkemachine",
		Namespace: "kube-system",
		Labels: map[string]string{
			v1beta12.MachineControlPlaneLabel: "127.0.0.1",
		},
		OwnerReferences: []v12.OwnerReference{
			{Kind: "Machine",
				APIVersion: fmt.Sprintf("%s/%s", v1beta12.GroupVersion.Group, v1beta12.GroupVersion.Version)},
		},
	},
	Spec: v1beta12.MachineSpec{
		Bootstrap: v1beta12.Bootstrap{
			ConfigRef: &corev1.ObjectReference{Name: initBkeCluster.Name}}},
}

func init() {
	initBkeMachineReconciler = BKEMachineReconciler{
		Client:   initMgr.GetClient(),
		Recorder: initMgr.GetEventRecorderFor("bke-cluster"),
		Scheme:   initMgr.GetScheme(),
	}
}
func TestBKEMachineController(t *testing.T) {
	t.Run("TestBKEMachineController", func(t *testing.T) {

		op := controller.Options{}
		initBkeMachineReconciler.SetupWithManager(initManager, op)

		if _, err := initBkeMachineReconciler.Reconcile(initCtx, ctrl.Request{
			NamespacedName: types.NamespacedName{Name: initBkeMachine.Name,
				Namespace: initBkeMachine.Namespace},
		}); err != nil {
			t.Error(err)
		}
		initBkeMachineReconciler.reconcile(initCtx, &initMachine, &initCluster, &initBkeMachine, &initBkeCluster, initLog)
		initBkeMachineReconciler.reconcileDelete(initCtx,
			&initMachine, &initCluster, &initBkeMachine, &initBkeCluster, initLog)
	})
}

func TestBKEMachineControllerLog(t *testing.T) {
	bkeNodes := bkenode.Nodes{{IP: "127.0.0.1"}}
	n := confv1beta1.Node{}

	t.Run("LogCommandFailed", func(t *testing.T) {
		command := agentv1beta1.Command{}
		var failedNods []string
		initBkeMachineReconciler.LogCommandFailed(command, &initBkeCluster, failedNods, initLog, "")
	})

	t.Run("logInfoAndEvent", func(t *testing.T) {
		initBkeMachineReconciler.logInfoAndEvent(initLog, &initBkeCluster, "", "")
	})

	t.Run("logErrorAndEvent", func(t *testing.T) {
		initBkeMachineReconciler.logErrorAndEvent(initLog, &initBkeCluster, "", "")
	})
	t.Run("logWarningAndEvent", func(t *testing.T) {
		initBkeMachineReconciler.logWarningAndEvent(initLog, &initBkeCluster, "", "")
	})

	t.Run("logFinishAndEvent", func(t *testing.T) {
		initBkeMachineReconciler.logFinishAndEvent(initLog, &initBkeCluster, "", "")
	})

	t.Run("bkeMachineToNode", func(t *testing.T) {
		bkeMachineToNode(&initBkeMachine, bkeNodes)
	})
	t.Run("BKEClusterToBKEMachines", func(t *testing.T) {
		newBkec := initBkeCluster.DeepCopy()
		initBkeMachineReconciler.BKEClusterToBKEMachines(initCtx, newBkec)
	})
	t.Run("reconcileCommand", func(t *testing.T) {
		initBkeMachineReconciler.reconcileCommand(initCtx, &initMachine,
			&initCluster, &initBkeMachine, &initBkeCluster, initLog)
	})

	t.Run("reconcileBKEMachine", func(t *testing.T) {
		initBkeMachineReconciler.reconcileBKEMachine(initCtx,
			&initBkeCluster, &initBkeMachine, n, initLog)
	})

	t.Run("filterAvailableNode", func(t *testing.T) {
		initBkeMachineReconciler.filterAvailableNode(initCtx, bkeNodes,
			&initBkeCluster, command.MasterInitCommandLabel)
	})

	t.Run("checkTargetClusterNode", func(t *testing.T) {
		initBkeMachineReconciler.checkTargetClusterNode(initCtx, &initBkeCluster,
			&initCluster, &initMachine, n, initLog)
	})

	t.Run("markBKEMachineBootstrapReady", func(t *testing.T) {
		initBkeMachineReconciler.markBKEMachineBootstrapReady(&initBkeCluster,
			&initBkeMachine, n, "", initLog)
	})

	t.Run("patchOrGetRemoteNodeProviderID", func(t *testing.T) {
		initBkeMachineReconciler.patchOrGetRemoteNodeProviderID(initCtx,
			&initBkeCluster, &n, "")
	})
	t.Run("setMachineAddress", func(t *testing.T) {
		setMachineAddress(&initBkeMachine, n)
	})
	t.Run("setProviderID", func(t *testing.T) {
		setProviderID(&initBkeMachine, "")
	})
	t.Run("recordBootstrapPhaseEvent", func(t *testing.T) {
		initBkeMachineReconciler.recordBootstrapPhaseEvent(&initCluster,
			&initBkeCluster, &n, v1beta1.JoinWorker, initLog)
		initBkeMachineReconciler.recordBootstrapPhaseEvent(&initCluster,
			&initBkeCluster, &n, v1beta1.JoinControlPlane, initLog)
		initBkeMachineReconciler.recordBootstrapPhaseEvent(&initCluster,
			&initBkeCluster, &n, v1beta1.InitControlPlane, initLog)
	})
	t.Run("getBootstrapPhase", func(t *testing.T) {
		initBkeMachineReconciler.getBootstrapPhase(initCtx, &initMachine, &initCluster)
	})

	cnode := corev1.Node{}
	t.Run("cordonMasterNode", func(t *testing.T) {
		//initBkeMachineReconciler.cordonMasterNode(initCtx, &initBkeCluster, &cnode, initLog)
	})
	t.Run("setTargetClusterNodeRole", func(t *testing.T) {
		setTargetClusterNodeRole(initCtx, initMgr.GetClient(), &cnode, "")
	})
	t.Run("MockKubeadmConfigConfigmap", func(t *testing.T) {
		MockKubeadmConfigConfigmap(initCtx, initMgr.GetClient())
	})

	currentVersion := "v1.29.1"
	t.Run("MockKubeletConfigConfigmap", func(t *testing.T) {
		MockKubeletConfigConfigmap(initCtx, initMgr.GetClient(), currentVersion)
	})

	t.Run("generateKubeletConfigName", func(t *testing.T) {
		v := semver.Version{
			Major: 1,
			Minor: 29,
			Patch: 1,
			Pre:   nil,
			Build: nil,
		}
		generateKubeletConfigName(v)
	})

}
