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
package scriptshelper

import (
	"os"
	"path/filepath"
	"testing"

	v12 "k8s.io/api/core/v1"
	v1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"gopkg.openfuyao.cn/cluster-api-provider-bke/testutils"
	"gopkg.openfuyao.cn/cluster-api-provider-bke/utils/constant"
	labelhelper "gopkg.openfuyao.cn/cluster-api-provider-bke/utils/label"
)

var initPerm = os.FileMode(0664) // 0664文件权限

func TestHelper(t *testing.T) {

	testCm := &v12.ConfigMap{
		ObjectMeta: v1.ObjectMeta{Name: "test",
			Namespace: "cluster-system", Labels: map[string]string{labelhelper.ScriptsLabelKey: ""}},
	}
	client, _ := testutils.TestGetManagerClient(nil, testCm)

	t.Run("CreateScriptsConfigMaps", func(t *testing.T) {

		if _, err := os.Stat(constant.K8sScriptsDir); os.IsNotExist(err) {
			if err := os.MkdirAll(constant.K8sScriptsDir, initPerm); err != nil {
				t.Log(err)
			}
		}
		defer os.RemoveAll(constant.K8sScriptsDir)

		bashf := filepath.Join(constant.K8sScriptsDir, "test.sh")
		bashContent := `#!/bin/sh
set -e
echo "============================"`
		if err := os.WriteFile(bashf, []byte(bashContent), initPerm); err != nil {
			t.Log(err)
		}

		pyf := filepath.Join(constant.K8sScriptsDir, "test.py")
		pyContent := `print("Hello, World!")`
		if err := os.WriteFile(pyf, []byte(pyContent), initPerm); err != nil {
			t.Log(err)
		}
		if err := CreateScriptsConfigMaps(client.GetClient()); err != nil {
			t.Log(err)
		}
	})
	t.Run("ListScriptsConfigMaps", func(t *testing.T) {
		if _, err := ListScriptsConfigMaps(client.GetClient()); err != nil {
			t.Log(err)
		}
	})
}
