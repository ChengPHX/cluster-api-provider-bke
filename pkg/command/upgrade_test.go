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

	confv1beta1 "gopkg.openfuyao.cn/bkecommon/cluster/api/v1beta1"
)

func TestCommandUpgrade(t *testing.T) {
	t.Run("Upgrade", func(t *testing.T) {

		rs := Upgrade{
			BaseCommand: initRs,
			BKEConfig:   "",
			ClusterFrom: "",
			Node:        nil,
		}

		if err := rs.New(); err != nil {
			t.Log(err)
		}
		rs.BKEConfig = "upgrade"
		if err := rs.New(); err != nil {
			t.Log(err)
		}

		rs.Node = &confv1beta1.Node{
			IP: "localhost",
		}
		if err := rs.New(); err != nil {
			t.Log(err)
		}

		rs.ClusterFrom = "bke"
		if err := rs.New(); err != nil {
			t.Log(err)
		}
	})
}
