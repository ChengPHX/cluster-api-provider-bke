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
package phases

import (
	"testing"

	"gopkg.openfuyao.cn/cluster-api-provider-bke/utils/annotation"
)

func TestEnsureNodesEnv(t *testing.T) {
	t.Run("NodesEnv", func(t *testing.T) {
		InitinitPhaseContextFun()

		initPhaseContext.BKECluster.SetAnnotations(map[string]string{
			annotation.AppointmentAddNodesAnnotationKey: "127.0.0.2",
			annotation.NodeBootWaitTimeOutAnnotationKey: "5s",
		})
		wne := NewEnsureNodesEnv(initPhaseContext)

		if _, err := wne.Execute(); err != nil {
			t.Log(err)
		}
		initPhaseContext.BKECluster.Status.NodesStatus[0].StateCode = 2
		if _, err := wne.Execute(); err != nil {
			t.Log(err)
		}
		wne.NeedExecute(&initOldBkeCluster, &initNewBkeCluster)
	})
}
