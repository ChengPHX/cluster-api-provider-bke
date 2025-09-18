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

func TestEnsureWorkerDelete(t *testing.T) {
	t.Run("WorkerDelete", func(t *testing.T) {
		InitinitPhaseContextFun()

		ewd := NewEnsureWorkerDelete(initPhaseContext)

		if _, err := ewd.Execute(); err != nil {
			t.Log(err)
		}

		ewd.NeedExecute(&initOldBkeCluster, &initNewBkeCluster)

		nbkec := initNewBkeCluster.DeepCopy()
		nbkec.Status.NodesStatus = v1beta1.NodesStates{}
		ewd.NeedExecute(&initOldBkeCluster, nbkec)

		nbkec.Spec.Pause = true
		ewd.NeedExecute(&initOldBkeCluster, nbkec)

	})
}
