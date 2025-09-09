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
package v1beta1

import (
	"testing"

	"k8s.io/apimachinery/pkg/runtime"
	
	"gopkg.openfuyao.cn/cluster-api-provider-bke/testutils"
	"gopkg.openfuyao.cn/cluster-api-provider-bke/utils/log"
)

func TestBkeClusterConsts(t *testing.T) {
	t.Run("Log", func(t *testing.T) {

		bkeCluster := &BKECluster{}
		tlog := log.Named("BkeCluster").With("ut", bkeCluster.Name, "consts", "consts")
		mr, _ := testutils.TestGetManagerClient([]func(*runtime.Scheme) error{AddToScheme})
		reason := "this is reason"
		msg := "this is msg"
		args := "this is reason"

		tLog := NewBKELogger(tlog, mr.GetEventRecorderFor("bke-cluster"), bkeCluster)
		tLog.Info(reason, msg, args)
		tLog.Warn(reason, msg, args)
		tLog.Debug(reason, msg, args)
		tLog.Finish(reason, msg, args)
		tLog.Error(reason, msg, args)

		tLog.NormalLogger = nil
		tLog.Info(reason, msg, args)
		tLog.Warn(reason, msg, args)
		tLog.Finish(reason, msg, args)
		tLog.Error(reason, msg, args)
	})
}
