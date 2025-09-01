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
)

func TestDeepcopy(t *testing.T) {
	t.Run("BkeCluster", func(t *testing.T) {
		var bkeCluster = BKECluster{}
		bkeCluster.DeepCopy()
		bkeCluster.DeepCopyObject()

		bkeClusterOut := &BKECluster{}
		bkeCluster.DeepCopyInto(bkeClusterOut)

		bkeClusterList := BKEClusterList{}
		bkeClusterListOut := &BKEClusterList{}
		bkeClusterList.DeepCopy()
		bkeClusterList.DeepCopyObject()
		bkeClusterList.DeepCopyInto(bkeClusterListOut)
	})

	t.Run("BKEClusterTemplate", func(t *testing.T) {
		var bkeClusterTemplate = BKEClusterTemplate{}
		bkeClusterTemplate.DeepCopy()
		bkeClusterTemplate.DeepCopyObject()

		bkeClusterTemplateOut := &BKEClusterTemplate{}
		bkeClusterTemplate.DeepCopyInto(bkeClusterTemplateOut)

		bkeClusterTemplateList := BKEClusterTemplateList{}
		bkeClusterTemplateListOut := &BKEClusterTemplateList{}
		bkeClusterTemplateList.DeepCopy()
		bkeClusterTemplateList.DeepCopyObject()
		bkeClusterTemplateList.DeepCopyInto(bkeClusterTemplateListOut)
	})

	t.Run("BKEClusterTemplateResource", func(t *testing.T) {
		var bkeClusterTemplateResource = BKEClusterTemplateResource{}
		bkeClusterTemplateResource.DeepCopy()

		bkeClusterTemplateResourceOut := &BKEClusterTemplateResource{}
		bkeClusterTemplateResource.DeepCopyInto(bkeClusterTemplateResourceOut)
	})

	t.Run("BKEClusterTemplateSpec", func(t *testing.T) {
		var bkeClusterTemplateSpec = BKEClusterTemplateSpec{}
		bkeClusterTemplateSpec.DeepCopy()

		bkeClusterTemplateSpecOut := &BKEClusterTemplateSpec{}
		bkeClusterTemplateSpec.DeepCopyInto(bkeClusterTemplateSpecOut)
	})

	t.Run("BKEMachine", func(t *testing.T) {
		var bkeMachine = BKEMachine{}
		bkeMachine.DeepCopy()
		bkeMachine.DeepCopyObject()

		bkeMachineOut := &BKEMachine{}
		bkeMachine.DeepCopyInto(bkeMachineOut)

		var bkeMachineList = BKEMachineList{}
		bkeMachineList.DeepCopy()
		bkeMachineList.DeepCopyObject()

		bkeMachineListOut := &BKEMachineList{}
		bkeMachineList.DeepCopyInto(bkeMachineListOut)
	})

	t.Run("BKEMachineSpec", func(t *testing.T) {
		var bkeMachineSpec = BKEMachineSpec{}
		bkeMachineSpec.DeepCopy()

		bkeMachineOut := &BKEMachineSpec{}
		bkeMachineSpec.DeepCopyInto(bkeMachineOut)
	})
	t.Run("BKEMachineStatus", func(t *testing.T) {
		var bkeMachineStatus = BKEMachineStatus{}
		bkeMachineStatus.DeepCopy()

		bkeMbkeMachineStatusOut := &BKEMachineStatus{}
		bkeMachineStatus.DeepCopyInto(bkeMbkeMachineStatusOut)
	})
	t.Run("BKEMachineTemplate", func(t *testing.T) {
		var bkeMachineTemplate = BKEMachineTemplate{}
		bkeMachineTemplate.DeepCopy()
		bkeMachineTemplate.DeepCopyObject()

		bkeMachineTemplateOut := &BKEMachineTemplate{}
		bkeMachineTemplate.DeepCopyInto(bkeMachineTemplateOut)

		var bkeMachineTemplateList = BKEMachineTemplateList{}
		bkeMachineTemplateList.DeepCopy()
		bkeMachineTemplateList.DeepCopyObject()

		bkeMachineTemplateListOut := &BKEMachineTemplateList{}
		bkeMachineTemplateList.DeepCopyInto(bkeMachineTemplateListOut)
	})
	t.Run("BKEMachineTemplateResource", func(t *testing.T) {
		var bkeMachineTemplateResource = BKEMachineTemplateResource{}
		bkeMachineTemplateResource.DeepCopy()

		bkeMachineTemplateResourceOut := &BKEMachineTemplateResource{}
		bkeMachineTemplateResource.DeepCopyInto(bkeMachineTemplateResourceOut)
	})
	t.Run("BKEMachineTemplateSpec", func(t *testing.T) {
		var bkeMachineTemplateSpec = BKEMachineTemplateSpec{}
		bkeMachineTemplateSpec.DeepCopy()

		bkeMachineTemplateSpecOut := &BKEMachineTemplateSpec{}
		bkeMachineTemplateSpec.DeepCopyInto(bkeMachineTemplateSpecOut)
	})
	t.Run("MachineAddress", func(t *testing.T) {
		var bkeMachineAddress = MachineAddress{}
		bkeMachineAddress.DeepCopy()

		bkeMachineAddressOut := &MachineAddress{}
		bkeMachineAddress.DeepCopyInto(bkeMachineAddressOut)
	})
}
