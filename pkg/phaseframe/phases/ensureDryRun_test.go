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
)

func TestEnsureDryRun(t *testing.T) {
	t.Run("DryRun", func(t *testing.T) {
		InitinitPhaseContextFun()
		edr := NewEnsureDryRun(initPhaseContext)

		if _, err := edr.Execute(); err != nil {
			t.Log(err)
		}

		nb := initNewBkeCluster.DeepCopy()
		nb.Spec.DryRun = false
		edr.NeedExecute(&initOldBkeCluster, nb)

		nb.Spec.Pause = true
		edr.NeedExecute(&initOldBkeCluster, nb)

		nb.DeletionTimestamp = &v12.Time{Time: time.Now()}
		edr.NeedExecute(&initOldBkeCluster, nb)
	})
}
