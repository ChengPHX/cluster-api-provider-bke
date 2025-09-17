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

	confv1beta1 "gopkg.openfuyao.cn/bkecommon/cluster/api/v1beta1"

	bkenode "gopkg.openfuyao.cn/bkecommon/cluster/node"
	bkev1beta1 "gopkg.openfuyao.cn/cluster-api-provider-bke/api/v1beta1"
)

func getInitNode() confv1beta1.Node {
	return confv1beta1.Node{
		Role: []string{bkenode.MasterNodeRole, bkenode.WorkerNodeRole, bkenode.EtcdNodeRole},
	}
}
func TestPhaseUtilBkeMachine(t *testing.T) {
	t.Run("BkeMachine", func(t *testing.T) {
		initNode := getInitNode()
		CalculateBKEMachineBootNum([]bkev1beta1.BKEMachine{initBkeMachine})
		GenerateProviderID(initBkeCluster, initNode)
		IsControlPlaneBKEMachine(&initBkeMachine)

		if _, err := GetControlPlaneBKEMachines(initCxt, initClient, initBkeCluster); err != nil {
			t.Log(err)
		}

		if _, err := GetControlPlaneInitBKEMachine(initCxt, initClient, initBkeCluster); err != nil {
			t.Log(err)
		}

	})
}
