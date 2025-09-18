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

		startTime := time.Now().Format("2006-01-02 15:04:05")
		endTime := time.Now().Format("2006-01-02 15:04:05")
		if intNum := calculateTimeDifference("", endTime); intNum == 0 {
			t.Log(intNum)
		}

		if intNum := calculateTimeDifference(startTime, ""); intNum == 0 {
			t.Log(intNum)
		}

		startTime = time.Now().Add(-10 * time.Hour).Format("2006-01-02 15:04:05") // 10个小时前
		if intNum := calculateTimeDifference(startTime, endTime); intNum == 0 {
			t.Log(intNum)
		}

		metricsGather := map[string][]map[string]string{
			"metric": []map[string]string{
				{
					"start_time": time.Now().String(),
					"end_time":   time.Now().String(),
				},
			},
		}
		filterMetricsData(metricsGather, time.Now(), time.Now())
	})
}
