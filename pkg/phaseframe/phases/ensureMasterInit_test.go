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
	
	"gopkg.openfuyao.cn/bkecommon/cluster/api/v1beta1"
)

func TestEnsureMasterInit(t *testing.T) {
	t.Run("MasterInit", func(t *testing.T) {
		InitinitPhaseContextFun()

		emi := NewEnsureMasterInit(initPhaseContext)

		initPhaseContext.BKECluster.Status.NodesStatus[0].StateCode = 3
		if _, err := emi.Execute(); err != nil {
			t.Log(err)
		}

		initPhaseContext.BKECluster.Status.NodesStatus = v1beta1.NodesStates{}
		if _, err := emi.Execute(); err != nil {
			t.Log(err)
		}

		initPhaseContext.Cluster.Status.Conditions = nil
		emi.NeedExecute(&initOldBkeCluster, &initNewBkeCluster)

		if err := emi.ExecutePreHook(); err != nil {
			t.Log(err)
		}
	})
}
