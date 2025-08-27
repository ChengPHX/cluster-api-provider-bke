/******************************************************************
 * Copyright (c) 2024 Bocloud Technologies Co., Ltd.
 * installer is licensed under Mulan PSL v2.
 * You can use this software according to the terms and conditions of the Mulan PSL v2.
 * You may obtain n copy of Mulan PSL v2 at:
 *          http://license.coscl.org.cn/MulanPSL2
 * THIS SOFTWARE IS PROVIDED ON AN "AS IS" BASIS, WITHOUT WARRANTIES OF ANY KIND,
 * EITHER EXPRESS OR IMPLIED, INCLUDING BUT NOT LIMITED TO NON-INFRINGEMENT,
 * MERCHANTABILITY OR FIT FOR A PARTICULAR PURPOSE.
 * See the Mulan PSL v2 for more details.
 ******************************************************************/

package utils

import "testing"

func TestGetLongestCommonPrefix(t *testing.T) {
	strs := []string{
		"aaaaxb",
		"aaaab",
		"aaan",
		"ccccc",
	}

	t.Log(CommonPrefix(strs))
}

func TestRemoveTimestamps(t *testing.T) {
	s := "bootstrap-172.28.100.206-1679918128"
	t.Log(RemoveTimestamps(s))
}
