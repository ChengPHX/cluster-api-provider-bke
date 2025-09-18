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

	corev1 "k8s.io/api/core/v1"
)

func TestEnsurePaused(t *testing.T) {
	t.Run("Paused", func(t *testing.T) {
		InitinitPhaseContextFun()

		ep := NewEnsurePaused(initPhaseContext)

		if err := ep.ExecutePreHook(); err != nil {
			t.Log(err)
		}

		initPhaseContext.Cluster.Spec.ControlPlaneRef = &corev1.ObjectReference{
			Name:      initPhaseContext.BKECluster.Name,
			Namespace: initPhaseContext.BKECluster.Namespace,
		}
		if _, err := ep.Execute(); err != nil {
			t.Log(err)
		}
		ep.NeedExecute(&initOldBkeCluster, &initNewBkeCluster)
	})
}
