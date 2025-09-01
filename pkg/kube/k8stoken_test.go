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
	"testing"
)

func TestK8sToken(t *testing.T) {
	t.Run("K8sToken", func(t *testing.T) {
		//token := NewTokenGenerator(initCxt, initKubernetesClient)
		token := NewTokenGenerator(initCxt, initKubernetesClient)

		if _, err := token.LookupOrCreateToken(); err != nil {
			t.Error(err)
		}

		if _, err := token.GetToken(); err != nil {
			t.Error(err)
		}

		if _, err := token.NewToken(); err != nil {
			t.Error(err)
		}

		if _, err := token.getTokenSecret(); err != nil {
			t.Error(err)
		}
		b2s([]byte("this is test"))

		if _, err := initClient.NewK8sToken(); err != nil {
			t.Error(err)
		}
	})
}
