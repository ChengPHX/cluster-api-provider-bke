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
package statusmanage

import (
	"testing"

	confv1beta1 "gopkg.openfuyao.cn/bkecommon/cluster/api/v1beta1"
)

func TestStatusManagerecords(t *testing.T) {
	t.Run("stateRecords", func(t *testing.T) {
		sr := StatusRecord{}

		sr.Inc()
		sr.Dec()
		sr.Reset()
		sr.AllowFailed()

		latestFailedState := "abcd"
		latestNormalState := "abcd"
		sr.SetLatestFailedState(latestFailedState)
		sr.Equal(latestFailedState)
		sr.SetLatestNormalState(latestNormalState)

		state := confv1beta1.ClusterHealthState(latestNormalState)
		sr.SetCurrentClusterState(state)
	})
}
