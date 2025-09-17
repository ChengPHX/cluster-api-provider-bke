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
	"testing"

	confv1beta1 "gopkg.openfuyao.cn/bkecommon/cluster/api/v1beta1"
)

func TestBKEMachineControllerPhases(t *testing.T) {
	t.Run("reconcileBootstrap", func(t *testing.T) {

		newBkeMachine := initBkeMachine.DeepCopy()
		newBkeMachine.Labels = map[string]string{}
		newBkeMachine.Status.Bootstrapped = true
		if _, err := initBkeMachineReconciler.reconcileBootstrap(initCtx,
			&initMachine, &initCluster, newBkeMachine, &initBkeCluster, initLog); err != nil {
			t.Error(err)
		}

		if _, err := initBkeMachineReconciler.reconcileBootstrap(initCtx,
			&initMachine, &initCluster, newBkeMachine, &initBkeCluster, initLog); err != nil {
			t.Error(err)
		}
	})
	t.Run("BKEMachineControllerPhases", func(t *testing.T) {

		if _, err := initBkeMachineReconciler.reconcileCommand(initCtx, &initMachine,
			&initCluster, &initBkeMachine, &initBkeCluster, initLog); err != nil {
			t.Error(err)
		}

		n := confv1beta1.Node{}
		if err := initBkeMachineReconciler.reconcileBKEMachine(initCtx, &initBkeCluster,
			&initBkeMachine, n, initLog); err != nil {
			t.Error(err)
		}

		if err := initBkeMachineReconciler.checkTargetClusterNode(initCtx,
			&initBkeCluster, nil, &initMachine, n, initLog); err != nil {
			t.Log(err)
		}
		if _, err := initBkeMachineReconciler.patchOrGetRemoteNodeProviderID(initCtx,
			&initBkeCluster, &n, ""); err != nil {
			t.Log(err)
		}
	})
}
