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
)

func TestPhaseUtilBkeCluster(t *testing.T) {
	t.Run("BkeCluster", func(t *testing.T) {
		IsPaused(initBkeCluster)
		IsDeleteOrReset(initBkeCluster)
		GenerateBKEAgentStatus([]string{}, initBkeCluster)

		if _, err := GetBKEClusterAssociateMachines(initCxt, initClient, initBkeCluster); err != nil {
			t.Error(err)
		}

		if _, err := GetBKEClusterAssociateMasterMachines(initCxt, initClient, initBkeCluster); err != nil {
			t.Error(err)
		}

		if _, err := GetBKEClusterAssociateWorkerMachines(initCxt, initClient, initBkeCluster); err != nil {
			t.Error(err)
		}
		if _, err := GetBKEClusterAssociateBKEMachines(initCxt, initClient, initBkeCluster); err != nil {
			t.Error(err)
		}

		if _, err := GetBootTimeOut(initBkeCluster); err != nil {
			t.Error(err)
		}
		if _, err := GetBKEClusterAssociateCommands(initCxt, initClient, initBkeCluster); err != nil {
			t.Error(err)
		}

	})
}
