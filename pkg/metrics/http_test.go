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

func TestHttp(t *testing.T) {
	t.Run("http", func(t *testing.T) {
		hres := HttpResponse{
			Code: 200,
			Msg:  "this is test",
			Data: "this is response",
		}

		if _, err := hres.bytes(); err != nil {
			t.Error(err)
		}

		if _, err := Ok(hres.Data, hres.Msg); err != nil {
			t.Error(err)
		}
		if _, err := Error(hres.Msg); err != nil {
			t.Error(err)
		}
		if _, err := Bad(hres.Msg); err != nil {
			t.Error(err)
		}

		startCTime := -10 * time.Hour // 早10个小时
		endCTime := -5 * time.Hour    // 早5个小时

		startTime := time.Now().Add(startCTime)
		startTimeStr := time.Now().Add(startCTime).String()
		endTime := time.Now().Add(endCTime)
		endTimeStr := time.Now().Add(endCTime).String()
		calculateTimeDifference(startTimeStr, endTimeStr)

		metricsGather := map[string][]map[string]string{}
		filterMetricsData(metricsGather, startTime, endTime)
	})
}
