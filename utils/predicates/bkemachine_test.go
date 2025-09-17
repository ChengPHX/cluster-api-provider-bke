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

package predicates

import (
	"testing"
	"time"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	clusterv1 "sigs.k8s.io/cluster-api/api/v1beta1"
	"sigs.k8s.io/controller-runtime/pkg/event"

	bkev1beta1 "gopkg.openfuyao.cn/cluster-api-provider-bke/api/v1beta1"
	corev1 "k8s.io/api/core/v1"
)

func TestPredicatesBkeMachine(t *testing.T) {
	t.Run("predicates_bkeMachine", func(t *testing.T) {
		cp := BKEMachineConditionUpdate()
		cp.CreateFunc(event.CreateEvent{})
		cp.DeleteFunc(event.DeleteEvent{})
		cp.GenericFunc(event.GenericEvent{})
	})
}

func TestPredicatesBkeMachineA(t *testing.T) {
	t.Run("predicates_bkeMachine1", func(t *testing.T) {
		cp := BKEMachineConditionUpdate()

		objectNew := &bkev1beta1.BKEMachine{
			Status: bkev1beta1.BKEMachineStatus{
				Conditions: clusterv1.Conditions{
					{LastTransitionTime: metav1.Time{Time: time.Now()}, Status: corev1.ConditionTrue},
				},
			},
		}

		objectOld := &bkev1beta1.BKEMachine{
			Status: bkev1beta1.BKEMachineStatus{
				Conditions: clusterv1.Conditions{
					{LastTransitionTime: metav1.Time{Time: time.Now()}, Status: corev1.ConditionTrue},
				},
			},
		}
		cp.UpdateFunc(event.UpdateEvent{
			ObjectNew: objectNew,
			ObjectOld: objectOld,
		})

		objectNew.Status.Conditions[0].Type = bkev1beta1.BootstrapSucceededCondition
		objectOld.Status.Conditions[0].Type = "asdf"
		cp.UpdateFunc(event.UpdateEvent{
			ObjectNew: objectNew,
			ObjectOld: objectOld,
		})

		objectNew.Status.Conditions[0].Type = bkev1beta1.BootstrapSucceededCondition
		objectOld.Status.Conditions[0].Type = bkev1beta1.BootstrapSucceededCondition
		cp.UpdateFunc(event.UpdateEvent{
			ObjectNew: objectNew,
			ObjectOld: objectOld,
		})
		var nilMachine *bkev1beta1.BKEMachine
		cp.UpdateFunc(event.UpdateEvent{
			ObjectNew: nilMachine,
			ObjectOld: objectOld,
		})
	})
}
