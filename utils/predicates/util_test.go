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

	"sigs.k8s.io/controller-runtime/pkg/event"
	"sigs.k8s.io/controller-runtime/pkg/predicate"
)

func TestPredicatesUtil(t *testing.T) {
	pfTrue := predicate.Funcs{
		CreateFunc: func(event event.CreateEvent) bool {
			return true
		},
		UpdateFunc: func(updateEvent event.UpdateEvent) bool {
			return true
		},
		DeleteFunc: func(deleteEvent event.DeleteEvent) bool {
			return true
		},
		GenericFunc: func(genericEvent event.GenericEvent) bool {
			return true
		},
	}
	pfFalse := predicate.Funcs{
		CreateFunc: func(event event.CreateEvent) bool {
			return false
		},
		UpdateFunc: func(updateEvent event.UpdateEvent) bool {
			return false
		},
		DeleteFunc: func(deleteEvent event.DeleteEvent) bool {
			return false
		},
		GenericFunc: func(genericEvent event.GenericEvent) bool {
			return false
		},
	}
	t.Run("AND", func(t *testing.T) {
		p := AND(pfTrue)
		p.CreateFunc(event.CreateEvent{})
		p.Update(event.UpdateEvent{})
		p.GenericFunc(event.GenericEvent{})
		p.DeleteFunc(event.DeleteEvent{})

		p = AND(pfFalse)
		p.CreateFunc(event.CreateEvent{})
		p.Update(event.UpdateEvent{})
		p.GenericFunc(event.GenericEvent{})
		p.DeleteFunc(event.DeleteEvent{})

	})
	t.Run("OR", func(t *testing.T) {
		p := OR(pfTrue)
		p.CreateFunc(event.CreateEvent{})
		p.Update(event.UpdateEvent{})
		p.GenericFunc(event.GenericEvent{})
		p.DeleteFunc(event.DeleteEvent{})

		p = OR(pfFalse)
		p.CreateFunc(event.CreateEvent{})
		p.Update(event.UpdateEvent{})
		p.GenericFunc(event.GenericEvent{})
		p.DeleteFunc(event.DeleteEvent{})
	})
}
