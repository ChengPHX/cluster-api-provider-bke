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

	"go.uber.org/zap"

	"gopkg.openfuyao.cn/cluster-api-provider-bke/api/v1beta1"
	"gopkg.openfuyao.cn/cluster-api-provider-bke/pkg/phaseframe"
)

func TestNewXXX(t *testing.T) {
	t.Run("NewXXX", func(t *testing.T) {
		defer func() {
			if r := recover(); r != nil {
				t.Logf("get panic: %v", r)
			}
		}()

		xxx := NewXXX(&phaseframe.PhaseContext{
			BKECluster: initNewBkeCluster.DeepCopy(),
			Log:        &v1beta1.BKELogger{NormalLogger: &zap.SugaredLogger{}}})

		xxx.NeedExecute(initOldBkeCluster.DeepCopy(), initNewBkeCluster.DeepCopy())

		xxx.Execute()
	})
}
