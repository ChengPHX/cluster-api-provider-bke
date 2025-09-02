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
			ImageRepo:    "harbor.openfuyao.com/openfuyao",
			ManifestsDir: os.TempDir(),
			MasterNodes: bkenode.Nodes{
				{
					IP: "localhost",
				},
			},
			ControlPlaneEndpointPort: 6443,
			ControlPlaneEndpointVIP:  "localhost",
			IngressVIP:               "localhost",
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
