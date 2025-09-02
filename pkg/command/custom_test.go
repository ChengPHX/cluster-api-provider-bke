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

	agentv1beta1 "gopkg.openfuyao.cn/bkeagent/api/v1beta1"
)

func TestCommandCustom(t *testing.T) {
	t.Run("Custom", func(t *testing.T) {

		rs := Custom{
			CommandName: "command-echo",
			CommandSpec: &agentv1beta1.CommandSpec{},
			Nodes:       initNodes,
		}
		rs.Client = initMgr.GetClient()
		rs.Scheme = initScheme
		rs.NameSpace = "kube-system"
		rs.Command = initCommand

		if err := rs.New(); err != nil {
			t.Error(err)
		}
	})
}
