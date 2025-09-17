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
package clustertracker

import (
	"context"
	"testing"

	v12 "k8s.io/api/core/v1"
	v1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"gopkg.openfuyao.cn/cluster-api-provider-bke/testutils"
)

func TestClusterTrackerCluster(t *testing.T) {
	t.Run("Cluster", func(t *testing.T) {
		name := "bke-config-kubeconfig"
		namespace := "cluster-system"
		cxt := context.Background()
		objectKey := client.ObjectKey{
			Name:      "bke-config",
			Namespace: namespace,
		}

		rconfig, tserver := testutils.TestGetK8sServerHttp(map[string]interface{}{})
		defer tserver.Close()
		rconfigBytes, _ := testutils.RestConfigToKubeConfig(rconfig, "asdf")
		secret := v12.Secret{
			ObjectMeta: v1.ObjectMeta{
				Name:      name,
				Namespace: namespace,
			},
			Data: map[string][]byte{
				"value": rconfigBytes,
			},
		}

		mgr, _ := testutils.TestGetManagerClient(nil)

		if _, err := RESTConfig(cxt, name, mgr.GetAPIReader(), objectKey); err != nil {
			t.Log(err)
		}

		mgr, _ = testutils.TestGetManagerClient(nil, &secret)
		if _, err := RESTConfig(cxt, name, mgr.GetAPIReader(), objectKey); err != nil {
			t.Log(err)
		}

		secret.Data["value"] = []byte("")
		mgr, _ = testutils.TestGetManagerClient(nil, &secret)
		if _, err := RESTConfig(cxt, name, mgr.GetAPIReader(), objectKey); err != nil {
			t.Log(err)
		}
	})
}
