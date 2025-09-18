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
)

func TestEnsureDeleteOrReset(t *testing.T) {
	t.Run("DeleteOrReset", func(t *testing.T) {
		InitinitPhaseContextFun()
		initPhaseContext.BKECluster.Spec.Pause = true
		edor := NewEnsureDeleteOrReset(initPhaseContext)

		if _, err := edor.Execute(); err != nil {
			t.Log(err)
		}

		edor.(*EnsureDeleteOrReset).ShutDownAgent(initPhaseContext.Context)
	})
}
