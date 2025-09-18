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

	confv1beta1 "gopkg.openfuyao.cn/bkecommon/cluster/api/v1beta1"

	"gopkg.openfuyao.cn/cluster-api-provider-bke/api/v1beta1"
	"gopkg.openfuyao.cn/cluster-api-provider-bke/pkg/phaseframe"
)

func TestNewPhaseFlow(t *testing.T) {
	InitinitPhaseContextFun()
	t.Run("NewPhaseFlow", func(t *testing.T) {

		InitinitPhaseContextFun()

		initPhaseContext.BKECluster.Spec.Reset = false
		pf := NewPhaseFlow(initPhaseContext)

		ph := NewEnsureDeleteOrReset(initPhaseContext)
		pf.BKEPhases = []phaseframe.Phase{
			ph,
		}

		if _, err := pf.Execute(); err != nil {
			t.Log(err)
		}
		if _, err := pf.Execute(); err != nil {
			t.Log(err)
		}

		initPhaseContext.BKECluster.Spec.Reset = false
		if err := pf.CalculatePhase(&initOldBkeCluster, &initNewBkeCluster); err != nil {
			t.Log(err)
		}

		initPhaseContext.BKECluster.Spec.Reset = true
		if err := pf.CalculatePhase(&initOldBkeCluster, &initNewBkeCluster); err != nil {
			t.Log(err)
		}

		if err := pf.ReportPhaseStatus(); err != nil {
			t.Log(err)
		}

		initPhaseContext.BKECluster.Status.PhaseStatus = confv1beta1.PhaseStatus{
			{Status: v1beta1.PhaseSucceeded},
			{Status: v1beta1.PhaseFailed},
		}
		if err := pf.ReportPhaseStatus(); err != nil {
			t.Log(err)
		}

		pf.BKEPhases = nil
		initPhaseContext.BKECluster.Status.PhaseStatus = nil
		if err := pf.ReportPhaseStatus(); err != nil {
			t.Log(err)
		}
	})
}
