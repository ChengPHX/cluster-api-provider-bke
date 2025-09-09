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

	"gopkg.openfuyao.cn/cluster-api-provider-bke/testutils"
	"gopkg.openfuyao.cn/cluster-api-provider-bke/utils/constant"
)

var initPerm = os.FileMode(0644) // 0644文件权限

func TestHelper(t *testing.T) {
	mr, _ := testutils.TestGetManagerClient(nil)
	_, err := os.Stat(constant.K8sScriptsDir)
	if err != nil {
		err = os.MkdirAll(constant.K8sScriptsDir, initPerm)
		if err != nil {
			t.Log(err)
		}
	}
	defer os.RemoveAll(constant.K8sScriptsDir)

	bashf := filepath.Join(constant.K8sScriptsDir, "test.sh")
	bashContent := `#!/bin/sh
set -e
echo "============================"`
	err = os.WriteFile(bashf, []byte(bashContent), initPerm)
	if err != nil {
		t.Log(err)
	}

	pyf := filepath.Join(constant.K8sScriptsDir, "test.py")
	pyContent := `print("Hello, World!")`
	err = os.WriteFile(pyf, []byte(pyContent), initPerm)
	if err != nil {
		t.Log(err)
	}

	/*t.Run("CreateScriptsConfigMaps", func(t *testing.T) {
		CreateScriptsConfigMaps(mr.GetClient())
	})*/
	t.Run("ListScriptsConfigMaps", func(t *testing.T) {
		ListScriptsConfigMaps(mr.GetClient())
	})
}
