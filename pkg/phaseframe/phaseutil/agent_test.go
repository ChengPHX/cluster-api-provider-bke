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

/*
import (
	agentv1beta1 "gopkg.openfuyao.cn/bkeagent/api/v1beta1"
	bkessh "gopkg.openfuyao.cn/cluster-api-provider-bke/pkg/remote"
	"testing"
)

func TestPhaseUtilAgent(t *testing.T) {
	t.Run("Agent", func(t *testing.T) {

		if err, _, _ := PingBKEAgent(initCxt, initClient, initScheme, initBkeCluster); err != nil {
			t.Error(err)
		}

		PushAgent([]bkessh.Host{}, []byte(""), "cn.pool.ntp.org:123")

		cmdId := "command_id"
		GetCommandStdOut(&agentv1beta1.Command{
			Status: map[string]*agentv1beta1.CommandStatus{
				"echo": &agentv1beta1.CommandStatus{
					Conditions: []*agentv1beta1.Condition{
						{
							ID:     cmdId,
							StdOut: []string{"echo"},
						},
					},
				},
			},
		}, cmdId)
	})
}
*/
