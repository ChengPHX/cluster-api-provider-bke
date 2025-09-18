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

var initUst = []unstructured.Unstructured{
	{
		Object: map[string]interface{}{
			"apiVersion": "bke.bocloud.com/v1beta1",
			"kind":       "BKECluster",
			"metadata": map[string]interface{}{
				"name":      "bkecluster-1",
				"namespace": "default",
			},
			"itmes": "abcd",
		},
	},
	{
		Object: map[string]interface{}{
			"apiVersion": "v1",
			"kind":       "SecretList",
			"metadata": map[string]interface{}{
				"name":      "secret-1",
				"namespace": "default",
			},
		},
	},
}

func TestAddonutil(t *testing.T) {

	t.Run("SortInstallUnstructuredByKind", func(t *testing.T) {
		SortInstallUnstructuredByKind(initUst)
	})

	t.Run("SortUninstallUnstructuredByKind", func(t *testing.T) {
		SortUninstallUnstructuredByKind(initUst)
	})

	t.Run("UnwrapList", func(t *testing.T) {
		deepUst := initUst[0].DeepCopy()
		if _, err := UnwrapList(*deepUst); err != nil {
			t.Log(err)
		}

		deepUst.Object["items"] = "asdf"
		if _, errs := UnwrapList(*deepUst); errs != nil {
			t.Log(errs)
		}

		deepUst.Object["items"] = []interface{}{
			map[string]interface{}{
				"apiVersion": "v1",
				"kind":       "Pod",
				"metadata": map[string]interface{}{
					"name":      "test-pod",
					"namespace": "default",
				},
			},
		}
		if _, err1 := UnwrapList(*deepUst); err1 != nil {
			t.Log(err1)
		}

		deepUst1 := initUst[1].DeepCopy()
		UnwrapList(*deepUst1)
	})
}
func TestAddonutilHelper(t *testing.T) {
	t.Run("lessByKindUninstall", func(t *testing.T) {
		lessByKindUninstall("", "", InstallOrder)
		lessByKindUninstall("a", "b", InstallOrder)
		lessByKindUninstall("Namespace", "b", InstallOrder)
		lessByKindUninstall("", "Namespace", InstallOrder)
		lessByKindUninstall("Namespace", "Namespace", InstallOrder)

		lessByKindInstall("", "", InstallOrder)
		lessByKindInstall("a", "b", InstallOrder)
		lessByKindInstall("Namespace", "b", InstallOrder)
		lessByKindInstall("", "Namespace", InstallOrder)
		lessByKindInstall("Namespace", "Namespace", InstallOrder)

		IsListKind("ConfigMapList")
		IsListKind("")
	})
}
