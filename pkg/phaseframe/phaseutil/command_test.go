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
	"gopkg.openfuyao.cn/cluster-api-provider-bke/utils/log"
	clusterv1 "sigs.k8s.io/cluster-api/api/v1beta1"
)

func TestPhaseUtilCommand(t *testing.T) {
	t.Run("Command", func(t *testing.T) {

		cmd := agentv1beta1.Command{
			Status: map[string]*agentv1beta1.CommandStatus{
				"dd": &agentv1beta1.CommandStatus{
					Conditions: []*agentv1beta1.Condition{
						{
							Status: metav1.ConditionFalse,
							StdOut: []string{},
							StdErr: []string{"aa"},
						},
					},
				},
			},
		}
		failedNods := []string{"dd"}
		l := &bkev1beta1.BKELogger{}
		reason := "err: %v"

		tlog := log.Named("BkeCluster").With("ut", initBkeCluster.Name, "consts", "consts")
		tLog := bkev1beta1.NewBKELogger(tlog, initMgr.GetEventRecorderFor("bke-cluster"), initBkeCluster)
		if _, err := LogCommandFailed(cmd, failedNods, tLog, reason); err != nil {
			t.Log(err)
		}

		failedNods = []string{}
		if _, err := LogCommandFailed(cmd, failedNods, l, reason); err != nil {
			t.Log(err)
		}

		MarkNodeStatusByCommandErrs(initBkeCluster, nil)
		MarkNodeStatusByCommandErrs(initBkeCluster, map[string][]string{initHostName: []string{"test"}})

		cmd.Status["dd"].Conditions[0].Status = metav1.ConditionTrue
		LogCommandInfo(cmd, tLog, reason)

		cBkeCluster := initBkeCluster.DeepCopy()
		cBkeCluster.SetAnnotations(map[string]string{
			clusterv1.ClusterNameLabel: cBkeCluster.Name,
		})
		GetMasterInitCommand(initCxt, initClient, initBkeCluster)
		GetMasterJoinCommand(initCxt, initClient, initBkeCluster)
		GetWorkerJoinCommand(initCxt, initClient, initBkeCluster)
		GetNodeIPFromCommandWaitResult(reason)
	})
}
