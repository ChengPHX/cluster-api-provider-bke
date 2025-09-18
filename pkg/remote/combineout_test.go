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
package remote

import "testing"

func TestCombineout(t *testing.T) {
	t.Run("combineout", func(t *testing.T) {
		co := NewCombineOut("localhost", "date", "")
		co.String()

		co.Command = ""
		co.String()

		cos := CombineOuts{
			{
				Host:    co.Host,
				Command: co.Command,
				Out:     co.Out,
			},
		}
		cos.String()

		sc := NewStdCombine()
		sc.Add(co)

		sc.Get(co.Host)

		sc.Len()

		sc.Out()
	})
}
