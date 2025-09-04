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

	corev1 "k8s.io/api/core/v1"
	"sigs.k8s.io/controller-runtime/pkg/event"
)

var initP = NodeNotReadyPredicate()

func TestPredicatesNodePredicatesNode(t *testing.T) {
	t.Run("predicates_node", func(t *testing.T) {
		readyNode := &corev1.Node{
			Status: corev1.NodeStatus{
				Conditions: []corev1.NodeCondition{
					{
						Type: corev1.NodeReady,
					},
				},
			},
		}
		diskPressureNode := &corev1.Node{
			Status: corev1.NodeStatus{
				Conditions: []corev1.NodeCondition{
					{
						Type: corev1.NodeDiskPressure,
					},
				},
			},
		}
		getNodeCondition(readyNode, corev1.NodeReady)
		getNodeCondition(diskPressureNode, corev1.NodeReady)
	})
}
func TestPredicatesNodeCreateFunc(t *testing.T) {
	t.Run("CreateFunc", func(t *testing.T) {
		initP.CreateFunc(event.CreateEvent{
			Object: &corev1.Node{
				Status: corev1.NodeStatus{
					Conditions: nil,
				},
			},
		})
		initP.CreateFunc(event.CreateEvent{
			Object: &corev1.Node{
				Status: corev1.NodeStatus{
					Conditions: []corev1.NodeCondition{
						{
							Status: corev1.ConditionFalse,
						},
					},
				},
			},
		})
	})
}
func TestPredicatesNodeUpdateFunc(t *testing.T) {
	t.Run("UpdateFunc", func(t *testing.T) {
		ue := event.UpdateEvent{
			ObjectNew: &corev1.Node{
				Status: corev1.NodeStatus{
					Conditions: []corev1.NodeCondition{
						{
							Type: corev1.NodeDiskPressure,
						},
					},
				},
			},
			ObjectOld: nil}
		initP.UpdateFunc(ue)

		ue1 := event.UpdateEvent{
			ObjectNew: &corev1.Node{
				Status: corev1.NodeStatus{
					Conditions: []corev1.NodeCondition{
						{
							Type: corev1.NodeDiskPressure,
						},
					},
				},
			},
			ObjectOld: &corev1.Node{
				Status: corev1.NodeStatus{
					Conditions: []corev1.NodeCondition{
						{
							Type: corev1.NodeDiskPressure,
						},
					},
				},
			},
		}
		initP.UpdateFunc(ue1)

	})
}
func TestPredicatesNodeGenericFunc(t *testing.T) {
	t.Run("GenericFunc", func(t *testing.T) {
		initP.GenericFunc(event.GenericEvent{})
	})
}
func TestPredicatesNodeDeleteFunc(t *testing.T) {
	t.Run("DeleteFunc", func(t *testing.T) {
		initP.DeleteFunc(event.DeleteEvent{})
	})
}
