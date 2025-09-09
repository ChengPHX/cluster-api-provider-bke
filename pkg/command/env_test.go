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
	bkenode "gopkg.openfuyao.cn/bkecommon/cluster/node"
	"testing"
)

func TestCommandENV(t *testing.T) {
	t.Run("ENV", func(t *testing.T) {

		rs := ENV{
			BaseCommand:  initRs,
			DryRun:       true,
			PrePullImage: true,
			//Nodes:         initNodes,
			//BkeConfigName: "test",
		}

		rs.Client = nil
		if err := rs.New(); err != nil {
			t.Log(err)
		}

		rs.Client = initMgr.GetClient()
		rs.Nodes = bkenode.Nodes{}
		if err := rs.New(); err != nil {
			t.Log(err)
		}

		rs.Nodes = initNodes
		rs.BkeConfigName = ""
		if err := rs.New(); err != nil {
			t.Log(err)
		}

		rs.BkeConfigName = "test"
		rs.Scheme = initMgr.GetScheme()
		rs.NameSpace = "test"
		if err := rs.New(); err != nil {
			t.Log(err)
		}
	})
}
