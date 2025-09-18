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
	"os"
	"testing"

	bkenode "gopkg.openfuyao.cn/bkecommon/cluster/node"
)

func TestCommandLoadbalance(t *testing.T) {
	t.Run("Loadbalance", func(t *testing.T) {

		rs := HA{
			BaseCommand:  initRs,
			ImageRepo:    "",
			ManifestsDir: "",
			//MasterNodes:              initNodes,
			//IngressNodes:             initNodes,
			ControlPlaneEndpointPort: 6443,
			ControlPlaneEndpointVIP:  "localhost",
			IngressVIP:               "localhost",
		}

		if err := rs.New(); err != nil {
			t.Log(err)
		}

		rs.ImageRepo = "harbor.openfuyao.com/openfuyao"
		if err := rs.New(); err != nil {
			t.Log(err)
		}

		rs.ManifestsDir = os.TempDir()
		if err := rs.New(); err != nil {
			t.Log(err)
		}

		rs.MasterNodes = bkenode.Nodes{}
		rs.IngressNodes = bkenode.Nodes{}
		if err := rs.New(); err != nil {
			t.Log(err)
		}

		rs.MasterNodes = initNodes
		if err := rs.New(); err != nil {
			t.Log(err)
		}

		rs.MasterNodes = bkenode.Nodes{}
		rs.IngressNodes = initNodes
		if err := rs.New(); err != nil {
			t.Log(err)
		}

		rs.isMasterHa = true
		if err := rs.New(); err != nil {
			t.Log(err)
		}
	})
}
