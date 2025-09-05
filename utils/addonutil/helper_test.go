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
package addonutil

import (
	"testing"

	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
)

func TestAddonutil(t *testing.T) {
	ust := []unstructured.Unstructured{
		{
			Object: map[string]interface{}{
				"apiVersion": "bke.bocloud.com/v1beta1",
				"kind":       "BKECluster",
				"metadata": map[string]interface{}{
					"name":      "bkecluster-1",
					"namespace": "default",
				},
			},
		},
		{
			Object: map[string]interface{}{
				"apiVersion": "v1",
				"kind":       "Secret",
				"metadata": map[string]interface{}{
					"name":      "secret-1",
					"namespace": "default",
				},
			},
		},
	}
	t.Run("SortInstallUnstructuredByKind", func(t *testing.T) {
		SortInstallUnstructuredByKind(ust)
	})

	t.Run("SortUninstallUnstructuredByKind", func(t *testing.T) {
		SortUninstallUnstructuredByKind(ust)
	})

	t.Run("UnwrapList", func(t *testing.T) {
		UnwrapList(ust[1])
	})
}
