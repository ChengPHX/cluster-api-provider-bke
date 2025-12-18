/*
 * Copyright (c) 2025 Huawei Technologies Co., Ltd.
 * openFuyao is licensed under Mulan PSL v2.
 * You can use this software according to the terms and conditions of the Mulan PSL v2.
 * You may obtain a copy of Mulan PSL v2 at:
 *          http://license.coscl.org.cn/MulanPSL2
 * THIS SOFTWARE IS PROVIDED ON AN "AS IS" BASIS, WITHOUT WARRANTIES OF ANY KIND,
 * EITHER EXPRESS OR IMPLIED, INCLUDING BUT NOT LIMITED TO NON-INFRINGEMENT,
 * MERCHANTABILITY OR FIT FOR A PARTICULAR PURPOSE.
 * See the Mulan PSL v2 for more details.
 */

package selfupdate

import (
	"testing"

	"gopkg.openfuyao.cn/cluster-api-provider-bke/pkg/executor/exec"
)

func TestUpdatePlugin_Execute(t *testing.T) {

	updater := New(&exec.CommandExecutor{})

	commands := []string{
		Name,
	}

	updater.Execute(commands)

}
