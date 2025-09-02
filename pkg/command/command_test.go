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

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"gopkg.openfuyao.cn/bkeagent/api/v1beta1"
	bkenode "gopkg.openfuyao.cn/bkecommon/cluster/node"

	"gopkg.openfuyao.cn/cluster-api-provider-bke/testutils"
)

func TestCommand(t *testing.T) {
	t.Run("BaseCommand", func(t *testing.T) {

		mgr, scheme := testutils.TestGetManagerClient(v1beta1.AddToScheme, &v1beta1.Command{})

		rs := BaseCommand{
			Unique:    true,
			Client:    mgr.GetClient(),
			NameSpace: "kube-system",
			Scheme:    scheme,
		}

		if err := rs.validate(); err != nil {
			t.Error(err)
		}

		commandName := "command-echo"
		labelKey := "key"
		commandSpec := &v1beta1.CommandSpec{}
		if err := rs.newCommand(commandName, labelKey, commandSpec); err != nil {
			t.Error(err)
		}

		rs.setCommandName(commandName)

		if _, err := rs.GetCommand(); err != nil {
			t.Error(err)
		}

		if err := rs.deleteCommand(); err != nil {
			t.Error(err)
		}

		/*if err, _, _, _ := rs.waitCommandComplete(); err != nil {
			t.Error(err)
		}*/

		rs.ClusterNameLabelSelectorRequirement()

		GenerateDefaultCommandSpec()

		command := v1beta1.Command{}
		if err := ValidateCommand(&command); err != nil {
			t.Error(err)
		}

		command.Spec = v1beta1.CommandSpec{
			Suspend:  false,
			NodeName: commandName,
			NodeSelector: &metav1.LabelSelector{
				MatchLabels: map[string]string{},
			},
		}
		if err := ValidateCommand(&command); err != nil {
			t.Error(err)
		}

		command.Status = map[string]*v1beta1.CommandStatus{
			"test": {
				Phase: v1beta1.CommandSuspend,
			},
			"test1": {
				Phase: v1beta1.CommandRunning,
			},
			"test2": {
				Phase: v1beta1.CommandFailed,
			},
			"test3": {
				Phase: v1beta1.CommandUnKnown,
			},
		}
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
