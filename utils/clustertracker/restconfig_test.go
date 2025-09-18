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
	"os"
	"testing"
)

func TestClusterTracker(t *testing.T) {
	t.Run("ClusterTrackerRestConfig", func(t *testing.T) {
		DefaultClusterAPIUserAgent(unknowString)

		emptyString := ""
		adjustSourceName(emptyString)
		adjustSourceName("abc")

		adjustCommit(emptyString)
		adjustCommit("11111111")
		adjustCommit("22")

		adjustVersion(emptyString)
		adjustVersion("a-b-c-d")

		adjustCommand(emptyString)
		adjustCommand(os.TempDir())
	})
}
