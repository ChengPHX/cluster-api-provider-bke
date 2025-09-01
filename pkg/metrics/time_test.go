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
package metrics

import (
	"testing"
	"time"
)

func TestTime(t *testing.T) {
	t.Run("time", func(t *testing.T) {
		TimeNow()

		timestamp := TimeNowUnix()

		FormatTime(time.Now())

		if _, err := ParseTimeUnix(timestamp); err != nil {
			t.Error(err)
		}

		startTime := TimeNowUnix()
		endTime := TimeNowUnix()

		if _, _, err := ParseTimeFromTo("", ""); err != nil {
			t.Error(err)
		}
		if _, _, err := ParseTimeFromTo(startTime, endTime); err != nil {
			t.Error(err)
		}
	})
}
