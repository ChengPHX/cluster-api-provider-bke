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
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/event"
)

var initCp = CommandUpdateCompleted()
var initCs = &v1beta1.CommandStatus{}
var initUe = event.UpdateEvent{
	ObjectOld: &v1beta1.Command{
		Status: map[string]*v1beta1.CommandStatus{
			"abc": initCs,
			"ef":  initCs,
		},
	},
	ObjectNew: &v1beta1.Command{
		Spec: v1beta1.CommandSpec{
			NodeSelector: &metav1.LabelSelector{
				MatchLabels: map[string]string{
					"asdf": "asdf",
				},
				MatchExpressions: []metav1.LabelSelectorRequirement{
					{Key: ""},
				},
			},
			NodeName: "test",
		},
		Status: map[string]*v1beta1.CommandStatus{
			"abc": initCs,
			"ef":  initCs,
		},
	},
}

func TestPredicatesCommand(t *testing.T) {
	t.Run("predicates_command", func(t *testing.T) {
		initCp.CreateFunc(event.CreateEvent{})
		initCp.DeleteFunc(event.DeleteEvent{})
		initCp.GenericFunc(event.GenericEvent{})
	})
}

func TestPredicatesCommandUpdateFunc1(t *testing.T) {
	t.Run("CommandUpdateFunc1", func(t *testing.T) {
		initCp.UpdateFunc(event.UpdateEvent{
			ObjectOld: &v1beta1.Command{
				Status: map[string]*v1beta1.CommandStatus{
					"test": initCs,
					"ef":   initCs,
				},
			},
			ObjectNew: &v1beta1.Command{
				Status: map[string]*v1beta1.CommandStatus{
					"ef": initCs,
				},
			},
		})

		var nilCommand *v1beta1.Command
		initCp.UpdateFunc(event.UpdateEvent{
			ObjectOld: &v1beta1.Command{
				Status: map[string]*v1beta1.CommandStatus{
					"test": initCs,
					"ef":   initCs,
				},
			},
			ObjectNew: nilCommand,
		})
		initCp.UpdateFunc(event.UpdateEvent{
			ObjectOld: nilCommand,
			ObjectNew: &v1beta1.Command{
				Status: map[string]*v1beta1.CommandStatus{
					"test": initCs,
					"ef":   initCs,
				},
			},
		})
	})
}

func TestPredicatesCommandUpdateFunc2(t *testing.T) {
	t.Run("CommandUpdateFunc2", func(t *testing.T) {
		initCp.UpdateFunc(initUe)
	})
}

func TestPredicatesCommandUpdateFunc3(t *testing.T) {
	t.Run("CommandUpdateFunc3", func(t *testing.T) {
		initUe = event.UpdateEvent{
			ObjectOld: &v1beta1.Command{
				Status: map[string]*v1beta1.CommandStatus{
					"abc": initCs,
					"ef":  initCs,
				},
			},
			ObjectNew: &v1beta1.Command{
				Spec: v1beta1.CommandSpec{
					NodeSelector: &metav1.LabelSelector{
						MatchLabels: map[string]string{
							"asdf": "asdf",
						},
						MatchExpressions: []metav1.LabelSelectorRequirement{
							{Key: ""},
						},
					},
				},
				Status: map[string]*v1beta1.CommandStatus{
					"abc": initCs,
					"ef":  initCs,
				},
			},
		}
		initCp.UpdateFunc(initUe)

		initUe = event.UpdateEvent{
			ObjectOld: &v1beta1.Command{
				Status: map[string]*v1beta1.CommandStatus{},
			},
			ObjectNew: &v1beta1.Command{
				Spec: v1beta1.CommandSpec{
					NodeSelector: nil,
				},
				Status: map[string]*v1beta1.CommandStatus{},
			},
		}
		initCp.UpdateFunc(initUe)
	})
}
