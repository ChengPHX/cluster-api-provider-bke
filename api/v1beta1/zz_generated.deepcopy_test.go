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

	"gopkg.openfuyao.cn/bkecommon/cluster/api/v1beta1"
	corev1 "k8s.io/api/core/v1"
	clusterv1 "sigs.k8s.io/cluster-api/api/v1beta1"
)

func TestDeepcopyBkeCluster(t *testing.T) {
	t.Run("BkeCluster", func(t *testing.T) {
		var bkeCluster = BKECluster{}
		bkeCluster.DeepCopy()
		bkeCluster.DeepCopyObject()

		bkeClusterOut := &BKECluster{}
		bkeCluster.DeepCopyInto(bkeClusterOut)

		bkeClusterList := BKEClusterList{
			Items: []BKECluster{
				{Spec: v1beta1.BKEClusterSpec{}},
			},
		}
		bkeClusterListOut := &BKEClusterList{}
		bkeClusterList.DeepCopy()
		bkeClusterList.DeepCopyObject()
		bkeClusterList.DeepCopyInto(bkeClusterListOut)

		var nilBkeClusterList *BKEClusterList
		if nilBkeClusterList == nil {
			nilBkeClusterList.DeepCopy()
			nilBkeClusterList.DeepCopyObject()
		}
	})
}

func TestDeepcopyBKEClusterTemplate(t *testing.T) {

	t.Run("BKEClusterTemplate", func(t *testing.T) {
		var bkeClusterTemplate = BKEClusterTemplate{}
		bkeClusterTemplate.DeepCopy()
		bkeClusterTemplate.DeepCopyObject()

		bkeClusterTemplateOut := &BKEClusterTemplate{}
		bkeClusterTemplate.DeepCopyInto(bkeClusterTemplateOut)

		var nilBKEClusterTemplate *BKEClusterTemplate
		if nilBKEClusterTemplate == nil {
			nilBKEClusterTemplate.DeepCopy()
			nilBKEClusterTemplate.DeepCopyObject()
		}

		bkeClusterTemplateList := BKEClusterTemplateList{
			Items: []BKEClusterTemplate{
				{
					Spec: BKEClusterTemplateSpec{},
				},
			},
		}
		bkeClusterTemplateListOut := &BKEClusterTemplateList{}
		bkeClusterTemplateList.DeepCopy()
		bkeClusterTemplateList.DeepCopyObject()
		bkeClusterTemplateList.DeepCopyInto(bkeClusterTemplateListOut)

		var nilBKEClusterTemplateList *BKEClusterTemplateList
		if nilBKEClusterTemplateList == nil {
			nilBKEClusterTemplateList.DeepCopy()
			nilBKEClusterTemplateList.DeepCopyObject()
		}
	})
}
func TestDeepcopyBKEClusterTemplateResource(t *testing.T) {

	t.Run("BKEClusterTemplateResource", func(t *testing.T) {
		var bkeClusterTemplateResource = BKEClusterTemplateResource{}
		bkeClusterTemplateResource.DeepCopy()

		bkeClusterTemplateResourceOut := &BKEClusterTemplateResource{}
		bkeClusterTemplateResource.DeepCopyInto(bkeClusterTemplateResourceOut)

		var nilBKEClusterTemplateResource *BKEClusterTemplateResource
		if nilBKEClusterTemplateResource == nil {
			nilBKEClusterTemplateResource.DeepCopy()
		}

	})
}
func TestDeepcopyBKEClusterTemplateSpec(t *testing.T) {

	t.Run("BKEClusterTemplateSpec", func(t *testing.T) {
		var bkeClusterTemplateSpec = BKEClusterTemplateSpec{}
		bkeClusterTemplateSpec.DeepCopy()

		bkeClusterTemplateSpecOut := &BKEClusterTemplateSpec{}
		bkeClusterTemplateSpec.DeepCopyInto(bkeClusterTemplateSpecOut)

		var nilBKEClusterTemplateSpec *BKEClusterTemplateSpec
		if nilBKEClusterTemplateSpec == nil {
			nilBKEClusterTemplateSpec.DeepCopy()
		}

	})
}
func TestDeepcopyBKEMachine(t *testing.T) {

	t.Run("BKEMachine", func(t *testing.T) {
		var bkeMachine = BKEMachine{}
		bkeMachine.DeepCopy()
		bkeMachine.DeepCopyObject()

		bkeMachineOut := &BKEMachine{}
		bkeMachine.DeepCopyInto(bkeMachineOut)

		var nilBKEMachine *BKEMachine
		if nilBKEMachine == nil {
			nilBKEMachine.DeepCopy()
			nilBKEMachine.DeepCopyObject()
		}

		var bkeMachineList = BKEMachineList{
			Items: []BKEMachine{{Spec: BKEMachineSpec{Pause: true}}},
		}
		bkeMachineList.DeepCopy()
		bkeMachineList.DeepCopyObject()

		bkeMachineListOut := &BKEMachineList{}
		bkeMachineList.DeepCopyInto(bkeMachineListOut)

		var nilBKEMachineList *BKEMachineList
		if nilBKEMachineList == nil {
			nilBKEMachineList.DeepCopy()
			nilBKEMachineList.DeepCopyObject()
		}

	})
}
func TestDeepcopyBKEMachineSpec(t *testing.T) {
	t.Run("BKEMachineSpec", func(t *testing.T) {
		providerId := "asdf"
		var bkeMachineSpec = BKEMachineSpec{ProviderID: &providerId}
		bkeMachineSpec.DeepCopy()

		bkeMachineOut := &BKEMachineSpec{}
		bkeMachineSpec.DeepCopyInto(bkeMachineOut)

		var nilBKEMachineSpec *BKEMachineSpec
		if nilBKEMachineSpec == nil {
			nilBKEMachineSpec.DeepCopy()
		}

	})
}
func TestDeepcopyBKEMachineStatus(t *testing.T) {
	t.Run("BKEMachineStatus", func(t *testing.T) {
		var bkeMachineStatus = BKEMachineStatus{
			Addresses:  []MachineAddress{{}},
			Conditions: clusterv1.Conditions{{Status: corev1.ConditionTrue}},
			Node:       &v1beta1.Node{},
		}
		bkeMachineStatus.DeepCopy()

		bkeMbkeMachineStatusOut := &BKEMachineStatus{}
		bkeMachineStatus.DeepCopyInto(bkeMbkeMachineStatusOut)

		var nilBKEMachineStatus *BKEMachineStatus
		if nilBKEMachineStatus == nil {
			nilBKEMachineStatus.DeepCopy()
		}

	})
}

func TestDeepcopyBKEMachineTemplate(t *testing.T) {
	t.Run("BKEMachineTemplate", func(t *testing.T) {
		var bkeMachineTemplate = BKEMachineTemplate{}
		bkeMachineTemplate.DeepCopy()
		bkeMachineTemplate.DeepCopyObject()

		bkeMachineTemplateOut := &BKEMachineTemplate{}
		bkeMachineTemplate.DeepCopyInto(bkeMachineTemplateOut)

		var nilBKEMachineTemplate *BKEMachineTemplate
		if nilBKEMachineTemplate == nil {
			nilBKEMachineTemplate.DeepCopy()
			nilBKEMachineTemplate.DeepCopyObject()
		}
	})
}
func TestDeepcopyBKEMachineTemplateList(t *testing.T) {
	t.Run("BKEMachineTemplateList", func(t *testing.T) {
		var bkeMachineTemplateList = BKEMachineTemplateList{
			Items: []BKEMachineTemplate{{Spec: BKEMachineTemplateSpec{
				Template: BKEMachineTemplateResource{Spec: BKEMachineSpec{Pause: true}}}}},
		}
		bkeMachineTemplateList.DeepCopy()
		bkeMachineTemplateList.DeepCopyObject()

		bkeMachineTemplateListOut := &BKEMachineTemplateList{}
		bkeMachineTemplateList.DeepCopyInto(bkeMachineTemplateListOut)

		var nilBKEMachineTemplateList *BKEMachineTemplateList
		if nilBKEMachineTemplateList == nil {
			nilBKEMachineTemplateList.DeepCopy()
			nilBKEMachineTemplateList.DeepCopyObject()
		}
	})
}
func TestDeepcopyBKEMachineTemplateResource(t *testing.T) {

	t.Run("BKEMachineTemplateResource", func(t *testing.T) {
		var bkeMachineTemplateResource = BKEMachineTemplateResource{}
		bkeMachineTemplateResource.DeepCopy()

		bkeMachineTemplateResourceOut := &BKEMachineTemplateResource{}
		bkeMachineTemplateResource.DeepCopyInto(bkeMachineTemplateResourceOut)

		var nilBKEMachineTemplateResource *BKEMachineTemplateResource
		if nilBKEMachineTemplateResource == nil {
			nilBKEMachineTemplateResource.DeepCopy()
		}

	})
}
func TestDeepcopyBKEMachineTemplateSpec(t *testing.T) {
	t.Run("BKEMachineTemplateSpec", func(t *testing.T) {
		var bkeMachineTemplateSpec = BKEMachineTemplateSpec{}
		bkeMachineTemplateSpec.DeepCopy()

		bkeMachineTemplateSpecOut := &BKEMachineTemplateSpec{}
		bkeMachineTemplateSpec.DeepCopyInto(bkeMachineTemplateSpecOut)

		var nilBKEMachineTemplateSpec *BKEMachineTemplateSpec
		if nilBKEMachineTemplateSpec == nil {
			nilBKEMachineTemplateSpec.DeepCopy()
		}
	})
}
func TestDeepcopyMachineAddress(t *testing.T) {
	t.Run("MachineAddress", func(t *testing.T) {
		var bkeMachineAddress = MachineAddress{}
		bkeMachineAddress.DeepCopy()

		bkeMachineAddressOut := &MachineAddress{}
		bkeMachineAddress.DeepCopyInto(bkeMachineAddressOut)

		var nilMachineAddress *MachineAddress
		if nilMachineAddress == nil {
			nilMachineAddress.DeepCopy()
		}
	})
}
