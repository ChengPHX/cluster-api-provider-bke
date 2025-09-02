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
package phaseframe

import (
	"context"
	"testing"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/rest"

	"gopkg.openfuyao.cn/cluster-api-provider-bke/api/v1beta1"
	"gopkg.openfuyao.cn/cluster-api-provider-bke/testutils"

	clusterv1 "sigs.k8s.io/cluster-api/api/v1beta1"
)

func TestContext(t *testing.T) {
	bkeCluster := v1beta1.BKECluster{
		TypeMeta: metav1.TypeMeta{
			Kind:       "BKECluster",
			APIVersion: "bke.bocloud.com/v1beta1",
		},
		ObjectMeta: metav1.ObjectMeta{
			Name:      "test",
			Namespace: "default",
			UID:       "test",
		},
	}

	t.Run("context", func(t *testing.T) {
		cxt := context.Background()
		pc := NewReconcilePhaseCtx(cxt)

		pc.SetBKECluster(&bkeCluster)

		cluster := clusterv1.Cluster{}
		pc.SetCluster(&cluster)

		client, _ := testutils.TestGetRuntimeFakeClient(nil)
		pc.SetClient(client)

		log := v1beta1.BKELogger{}
		pc.SetLogger(&log)

		pc.SetScheme(&runtime.Scheme{})

		pc.Untie()

		pc.GetNewestBKECluster(cxt)

		pc.RefreshCtxBKECluster(cxt)

		pc.RefreshCtxCluster(cxt)

		pc.Cancel()

		pc.WatchBKEClusterStatus()

		pc.SetRestConfig(&rest.Config{})
	})
}
