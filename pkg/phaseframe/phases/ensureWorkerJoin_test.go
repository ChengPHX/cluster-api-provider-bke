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
	v1 "k8s.io/api/core/v1"
)

func TestEnsureWorkerJoin(t *testing.T) {
	t.Run("WorkerJoin", func(t *testing.T) {
		InitinitPhaseContextFun()
		ewj := NewEnsureWorkerJoin(initPhaseContext)

		ewj.NeedExecute(&initOldBkeCluster, &initNewBkeCluster)

		nbkec := initNewBkeCluster.DeepCopy()
		nbkec.Status.NodesStatus = v1beta1.NodesStates{}
		ewj.NeedExecute(&initOldBkeCluster, nbkec)

		nbkec.Spec.Pause = true
		ewj.NeedExecute(&initOldBkeCluster, nbkec)

		if _, err := ewj.Execute(); err != nil {
			t.Log(err)
		}

		initPhaseContext.Cluster.Status.Conditions[0].Status = v1.ConditionFalse
		if _, err := ewj.Execute(); err != nil {
			t.Log(err)
		}
	})
}
