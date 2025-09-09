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
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRegister(t *testing.T) {
	t.Run("Register", func(t *testing.T) {
		key := "bkecluster"
		test := "test"
		bkeClusterMr := NewBKEClusterMetricRegister()

		bkeClusterMr.Register(key)

		bkeClusterMr.Gather(key)

		bkeClusterMr.RecordGaugeVec(key, test)

		bkeClusterMr.RecordCounterVec(key, test)

		bkeClusterMr.Unregister(key)

		hnr := httptest.NewRecorder()
		req, err := http.NewRequest("POST", "/", strings.NewReader(""))
		if err != nil {
			t.Fatal(err)
		}

		bkeClusterMr.HttpExportFunc()(hnr, req)
		bkeClusterMr.HttpClusterFunc()(hnr, req)

		if err := bkeClusterMr.E2EDataGather(key); err != nil {
			t.Error(err)
		}
	})
}
