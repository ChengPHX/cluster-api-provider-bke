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
package kube

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	bkeaddon "gopkg.openfuyao.cn/bkecommon/cluster/addon"
)

var initTaskFilePath = filepath.Join(os.TempDir(), "yaml")
var iniTask = &Task{
	Name:     "test",
	FilePath: initTaskFilePath,
}

func initYamlFun(c string) {
	if err := os.WriteFile(initTaskFilePath, []byte(c), 0664); err != nil { // 文件权限
		fmt.Println(err)
	}
}
func TestKubeYaml(t *testing.T) {
	t.Run("ApplyYaml", func(t *testing.T) {
		initYamlFun(initGpuYaml)
		initClient.ApplyYaml(iniTask)

		iniTask.Operate = bkeaddon.CreateAddon
		initClient.ApplyYaml(iniTask)
	})

	t.Run("RenderYamlToDecoder", func(t *testing.T) {
		initYamlFun("")
		// RenderYamlToDecoder
		yd, err := RenderYamlToDecoder(iniTask)
		if err != nil {
			t.Log(err)
		}

		initYamlFun("Hello {{ .Name } {{ end }}")
		if _, err1 := RenderYamlToDecoder(iniTask); err1 != nil {
			t.Log(err1)
		}

		iniTask.FilePath = filepath.Join(os.TempDir(), "taskpath")
		if _, err2 := RenderYamlToDecoder(iniTask); err2 != nil {
			t.Log(err2)
		}
		iniTask.FilePath = filepath.Join(os.TempDir(), "noexecute")
		if _, err3 := RenderYamlToDecoder(iniTask); err3 != nil {
			t.Log(err3)
		}

		// GetUnStructListFromDecoder
		GetUnStructListFromDecoder(yd)

		// UnStructYaml
		UnStructYaml(yd)
	})
}
