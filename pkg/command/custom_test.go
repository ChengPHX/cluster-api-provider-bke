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
	bkenode "gopkg.openfuyao.cn/bkecommon/cluster/node"
)

func TestCommandCustom(t *testing.T) {
	t.Run("Custom", func(t *testing.T) {

		rs := Custom{
			BaseCommand: initRs,
		}

		rs.Client = nil
		if err := rs.New(); err != nil {
			t.Log(err)
		}
		rs.Client = initMgr.GetClient()
		rs.Scheme = nil
		if err := rs.New(); err != nil {
			t.Log(err)
		}

		rs.Scheme = initMgr.GetScheme()
		rs.NameSpace = ""
		if err := rs.New(); err != nil {
			t.Log(err)
		}

		rs.NameSpace = "kube-system"
		rs.Nodes = bkenode.Nodes{}
		if err := rs.New(); err != nil {
			t.Log(err)
		}

		rs.Nodes = initNodes
		if err := rs.New(); err != nil {
			t.Log(err)
		}

		rs.CommandName = "command-echo"
		if err := rs.New(); err != nil {
			t.Log(err)
		}

		rs.CommandSpec = &agentv1beta1.CommandSpec{}
		if err := rs.New(); err != nil {
			t.Log(err)
		}
	})
}
