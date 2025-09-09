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
package phaseutil

import (
	"testing"

	bkenode "gopkg.openfuyao.cn/bkecommon/cluster/node"

	bkessh "gopkg.openfuyao.cn/cluster-api-provider-bke/pkg/remote"
)

func TestSsh(t *testing.T) {
	nodes := bkenode.Nodes{
		{IP: "localhost"},
	}
	host := bkessh.Host{
		Address: initHostName, Extra: map[string]string{"arch": "unknown"}}
	srcHosts := []bkessh.Host{
		host,
	}

	t.Run("NodeToRemoteHost", func(t *testing.T) {
		NodeToRemoteHost(nodes)
	})

	t.Run("SetRemoteHostArch", func(t *testing.T) {
		stdout := map[string]bkessh.CombineOuts{
			initHostName: bkessh.CombineOuts{
				{
					Command: "echo",
				},
			},
		}

		SetRemoteHostArch(srcHosts, stdout)
	})

	t.Run("HostArchExit", func(t *testing.T) {
		HostArchExit(srcHosts)
	})

	t.Run("HostCustomCmdFunc", func(t *testing.T) {
		HostCustomCmdFunc(&host)
	})
}
