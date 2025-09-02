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

	"gopkg.openfuyao.cn/bkeagent/api/v1beta1"
	"sigs.k8s.io/controller-runtime/pkg/event"
)

func TestPredicatesCommand(t *testing.T) {
	t.Run("predicates_command", func(t *testing.T) {
		cp := CommandUpdateCompleted()
		cp.CreateFunc(event.CreateEvent{})
		cp.DeleteFunc(event.DeleteEvent{})
		cp.GenericFunc(event.GenericEvent{})

		cs := &v1beta1.CommandStatus{}

		cp.UpdateFunc(event.UpdateEvent{
			ObjectOld: &v1beta1.Command{
				Status: map[string]*v1beta1.CommandStatus{
					"test": cs,
					"ef":   cs,
				},
			},
			ObjectNew: &v1beta1.Command{
				Status: map[string]*v1beta1.CommandStatus{
					"ef": cs,
				},
			},
		})

		cp.UpdateFunc(event.UpdateEvent{
			ObjectOld: &v1beta1.Command{
				Status: map[string]*v1beta1.CommandStatus{
					"abc": cs,
					"ef":  cs,
				},
			},
			ObjectNew: &v1beta1.Command{
				Spec: v1beta1.CommandSpec{
					NodeName: "test",
				},
				Status: map[string]*v1beta1.CommandStatus{
					"abc": cs,
				},
			},
		})
		cp.UpdateFunc(event.UpdateEvent{
			ObjectOld: &v1beta1.Command{
				Status: map[string]*v1beta1.CommandStatus{
					"abc": cs,
					"ef":  cs,
				},
			},
			ObjectNew: &v1beta1.Command{
				Spec: v1beta1.CommandSpec{
					NodeName: "test",
				},
				Status: map[string]*v1beta1.CommandStatus{
					"abc": cs,
					"ef":  cs,
				},
			},
		})

	})
}
