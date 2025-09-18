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
package v1beta1

import (
	"testing"

	clusterv1beta1 "sigs.k8s.io/cluster-api/api/v1beta1"
)

func TestBkeMachine(t *testing.T) {
	t.Run("BKEMachine", func(t *testing.T) {

		bkeMachine := &BKEMachine{
			Status: BKEMachineStatus{
				Conditions: clusterv1beta1.Conditions{},
			},
		}

		bkeMachine.GetConditions()

		cs := clusterv1beta1.Conditions{}
		bkeMachine.SetConditions(cs)
	})
}
