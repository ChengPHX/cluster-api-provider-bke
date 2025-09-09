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
package command

import (
	"testing"

	"gopkg.openfuyao.cn/bkeagent/api/v1beta1"
	bkenode "gopkg.openfuyao.cn/bkecommon/cluster/node"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func TestCommandValidate(t *testing.T) {
	t.Run("validate", func(t *testing.T) {
		if err := initRs.validate(); err != nil {
			t.Error(err)
		}
	})
}
func TestCommandNewCommand(t *testing.T) {
	t.Run("newCommand", func(t *testing.T) {

		labelKey := "key"
		commandSpec := &v1beta1.CommandSpec{}
		if err := initRs.newCommand(initCommandName, labelKey, commandSpec); err != nil {
			t.Error(err)
		}
		initRs.setCommandName(initCommandName)
	})
}

func TestCommandGetCommand(t *testing.T) {
	t.Run("getCommand", func(t *testing.T) {
		if _, err := initRs.GetCommand(); err != nil {
			t.Error(err)
		}
	})
}

func TestCommanDeleteCommand(t *testing.T) {
	t.Run("deleteCommand", func(t *testing.T) {
		cmdd := initRs.Command.DeepCopy()
		initRs.Command = nil
		if err := initRs.deleteCommand(); err != nil {
			t.Log(err)
		}
		initRs.Command = cmdd
		if err := initRs.deleteCommand(); err != nil {
			t.Log(err)
		}

	})
}
func TestCommandMethod(t *testing.T) {
	t.Run("GenerateDefaultCommandSpec", func(t *testing.T) {
		initRs.ClusterNameLabelSelectorRequirement()

		GenerateDefaultCommandSpec()
	})
}
func TestCommand(t *testing.T) {
	t.Run("BaseCommand", func(t *testing.T) {

		command := v1beta1.Command{
			Status: map[string]*v1beta1.CommandStatus{
				"localhost": {
					Phase: v1beta1.CommandSuspend,
				},
				"localhost1": {
					Phase: v1beta1.CommandRunning,
				},
				"localhost2": {
					Phase: v1beta1.CommandFailed,
				},
				"localhost3": {
					Phase: v1beta1.CommandSuspend,
				},
				"localhost4": {
					Status: metav1.ConditionTrue,
				},
				"localhost5": {
					Failed: 1,
				},
			},
		}
		if err := ValidateCommand(&command); err != nil {
			t.Error(err)
		}

		command.Spec = v1beta1.CommandSpec{
			Suspend:  false,
			NodeName: initCommandName,
			NodeSelector: &metav1.LabelSelector{
				MatchLabels: map[string]string{},
			},
		}
		if err := ValidateCommand(&command); err != nil {
			t.Error(err)
		}
		command.Spec.Suspend = true
		CheckCommandStatus(&command)

		command.Spec.Suspend = false
		CheckCommandStatus(&command)

		metav1Object := metav1.ObjectMeta{
			UID: "xxxxxxxxxxxxxxxxx",
		}
		command.UID = "xxxxxxxxxxxxxxxxx"
		IsOwnerRefCommand(&metav1Object, command)

		nodes := bkenode.Nodes{
			{
				IP: "localhost",
			},
		}
		getNodeSelector(nodes)

	})
}
