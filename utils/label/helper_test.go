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
package label

import (
	"testing"

	bkenode "gopkg.openfuyao.cn/bkecommon/cluster/node"
	v1 "k8s.io/api/core/v1"
	v12 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

var pod = v1.Pod{
	ObjectMeta: v12.ObjectMeta{},
}
var node = &v1.Node{}

func TestLabelSetLabel(t *testing.T) {
	t.Run("SetLabel", func(t *testing.T) {
		newPod := pod.DeepCopy()
		SetLabel(newPod, "test", "test")

		newPod.SetLabels(map[string]string{})
		SetLabel(newPod, "test", "test")
	})

	t.Run("SetBKEMachineLabel", func(t *testing.T) {
		SetBKEMachineLabel(&pod, bkenode.MasterNodeRole, "test")
	})
}

func TestLabelCheckBKEMachineLabel(t *testing.T) {
	t.Run("CheckBKEMachineLabel", func(t *testing.T) {
		pod.Labels = nil
		CheckBKEMachineLabel(&pod)

		pod.Labels = map[string]string{}
		CheckBKEMachineLabel(&pod)

		pod.Labels = map[string]string{
			WorkerNodeHost: "value",
		}
		CheckBKEMachineLabel(&pod)

		pod.Labels = map[string]string{
			MasterNodeHost: "value",
		}
		CheckBKEMachineLabel(&pod)
	})
}
func TestLabelRemoveBKEMachineLabel(t *testing.T) {
	t.Run("RemoveBKEMachineLabel", func(t *testing.T) {
		RemoveBKEMachineLabel(&pod, bkenode.MasterNodeRole)

		pod.Labels = nil
		RemoveBKEMachineLabel(&pod, bkenode.MasterNodeRole)

		pod.Labels = map[string]string{}
		RemoveBKEMachineLabel(&pod, bkenode.MasterNodeRole)
	})
}
func TestLabelIsMasterNode(t *testing.T) {
	t.Run("IsMasterNode", func(t *testing.T) {
		IsMasterNode(node)

		node.Labels = map[string]string{
			NodeRoleMasterLabel: "true",
		}
		IsMasterNode(node)
	})

	t.Run("IsWorkerNode", func(t *testing.T) {
		IsWorkerNode(node)

		node.Labels = map[string]string{
			NodeRoleNodeLabel: "true",
		}
		IsWorkerNode(node)
	})
}
func TestLabelSetMasterRoleLabel(t *testing.T) {

	t.Run("SetMasterRoleLabel", func(t *testing.T) {
		node.Labels = nil
		SetMasterRoleLabel(node)

		node.Labels = map[string]string{}
		SetMasterRoleLabel(node)
	})

	t.Run("SetWorkerRoleLabel", func(t *testing.T) {
		node.Labels = nil
		SetWorkerRoleLabel(node)

		node.Labels = map[string]string{}
		SetWorkerRoleLabel(node)
	})
}
func TestLabelSetBocVersionLabel(t *testing.T) {

	t.Run("SetBocVersionLabel", func(t *testing.T) {
		version := "1.0.0"
		node.Labels = nil
		SetBocVersionLabel(node, version)

		node.Labels = map[string]string{
			BocVersionLabelKey: "true",
		}
		SetBocVersionLabel(node, version)
	})

	t.Run("IsLabelEqual", func(t *testing.T) {
		k := "key"
		v := "value"
		node.Labels = nil
		IsLabelEqual(node, k, v)

		node.Labels = map[string]string{
			k: "true",
		}
		IsLabelEqual(node, k, v)

		node.Labels = map[string]string{
			k: v,
		}
		IsLabelEqual(node, k, v)
	})
}
