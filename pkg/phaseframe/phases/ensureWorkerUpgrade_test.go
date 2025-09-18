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
	"time"

	v12 "k8s.io/apimachinery/pkg/apis/meta/v1"
	v1beta12 "sigs.k8s.io/cluster-api/api/v1beta1"
)

func TestEnsureWorkerUpgrade(t *testing.T) {
	t.Run("WorkerUpgrade", func(t *testing.T) {

		InitinitPhaseContextFun()
		ewup := NewEnsureWorkerUpgrade(initPhaseContext)

		if err := ewup.ExecutePreHook(); err != nil {
			t.Log(err)
		}
		if _, err := ewup.Execute(); err != nil {
			t.Log(err)
		}
		ewup.NeedExecute(&initOldBkeCluster, &initNewBkeCluster)

		initCluster.Status.Conditions[0].Type = v1beta12.ControlPlaneInitializedCondition
		ewup.NeedExecute(&initOldBkeCluster, &initNewBkeCluster)

		initNewBkeCluster.DeletionTimestamp = &v12.Time{Time: time.Now()}
		ewup.NeedExecute(&initOldBkeCluster, &initNewBkeCluster)
	})
}
