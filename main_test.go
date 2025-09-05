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
package main

import (
	"testing"

	corev1 "k8s.io/api/core/v1"
	ctrl "sigs.k8s.io/controller-runtime"

	"gopkg.openfuyao.cn/cluster-api-provider-bke/testutils"
)

func TestMainEventAggregatorByMessageFunc(t *testing.T) {
	t.Run("EventAggregatorByMessageFunc", func(t *testing.T) {
		e := &corev1.Event{}
		EventAggregatorByMessageFunc(e)

		concurrency(1)

		mgr, _ := testutils.TestGetManagerClient(nil)
		options := ctrl.Options{
			Scheme: mgr.GetScheme(),
			Logger: mgr.GetLogger(),
		}

		m, err := ctrl.NewManager(mgr.GetConfig(), options)
		if err != nil {
			t.Error(err)
		}
		registerMetric(m)

		registerProfiler(m)
	})
}
