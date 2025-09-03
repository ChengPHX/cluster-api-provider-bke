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
package controllers

import (
	"context"
	"testing"

	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/controller"

	"gopkg.openfuyao.cn/cluster-api-provider-bke/api/v1beta1"
	"gopkg.openfuyao.cn/cluster-api-provider-bke/testutils"
)

var br BKEClusterReconciler
var ctx = context.Background()

func TestBKEClusterController(t *testing.T) {
	t.Run("TestBKEClusterController", func(t *testing.T) {
		mgr, _ := testutils.TestGetManagerClient(v1beta1.AddToScheme)

		br = BKEClusterReconciler{
			Client:     mgr.GetClient(),
			RestConfig: mgr.GetConfig(),
			Recorder:   mgr.GetEventRecorderFor("bke-cluster"),
			Scheme:     mgr.GetScheme(),
		}
		options := ctrl.Options{
			Scheme: mgr.GetScheme(),
			Logger: mgr.GetLogger(),
		}
		manager, err := ctrl.NewManager(br.RestConfig, options)
		if err != nil {
			t.Error(err)
		}

		op := controller.Options{}
		br.SetupWithManager(ctx, manager, op)

		br.controller.Reconcile(ctx, ctrl.Request{})

		ctx.Done()
	})
}
