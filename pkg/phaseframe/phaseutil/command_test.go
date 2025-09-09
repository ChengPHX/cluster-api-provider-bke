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

	agentv1beta1 "gopkg.openfuyao.cn/bkeagent/api/v1beta1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	bkev1beta1 "gopkg.openfuyao.cn/cluster-api-provider-bke/api/v1beta1"
)

func TestPhaseUtilCommand(t *testing.T) {
	t.Run("Command", func(t *testing.T) {

		cmd := agentv1beta1.Command{
			Status: map[string]*agentv1beta1.CommandStatus{
				"dd": &agentv1beta1.CommandStatus{
					Conditions: []*agentv1beta1.Condition{
						{
							Status: metav1.ConditionFalse,
						},
					},
				},
			},
		}
		failedNods := []string{"dd"}
		l := &bkev1beta1.BKELogger{}
		reason := ""
		if _, err := LogCommandFailed(cmd, failedNods, l, reason); err != nil {
			t.Error(err)
		}

		MarkNodeStatusByCommandErrs(initBkeCluster, map[string][]string{})
		LogCommandInfo(cmd, l, reason)
		GetMasterInitCommand(initCxt, initClient, initBkeCluster)
		GetMasterJoinCommand(initCxt, initClient, initBkeCluster)
		GetWorkerJoinCommand(initCxt, initClient, initBkeCluster)
		GetNodeIPFromCommandWaitResult(reason)
	})
}
