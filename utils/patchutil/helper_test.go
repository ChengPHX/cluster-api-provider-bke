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
package patchutil

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/evanphx/json-patch"
	"github.com/stretchr/testify/assert"
)

func TestPatchutilPredicatesPatchutilDiff(t *testing.T) {
	t.Run("predicatesPatchutilDiff", func(t *testing.T) {
		type testStruct struct {
			Name string `json:"name"`
			Age  int    `json:"age"`
		}
		tests := []struct {
			name     string
			old      interface{}
			new      interface{}
			wantDiff bool
		}{
			{
				name:     "no difference",
				old:      testStruct{Name: "Alice", Age: 30},
				new:      testStruct{Name: "Alice", Age: 30},
				wantDiff: false,
			},
			{
				name:     "simple difference",
				old:      testStruct{Name: "Alice", Age: 30},
				new:      testStruct{Name: "Bob", Age: 30},
				wantDiff: true,
			},
			{
				name:     "multiple differences",
				old:      testStruct{Name: "Alice", Age: 30},
				new:      testStruct{Name: "Bob", Age: 35},
				wantDiff: true,
			},
			{
				name:     "nil input",
				old:      nil,
				new:      testStruct{Name: "Bob", Age: 35},
				wantDiff: true,
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				patch, _ := Diff(tt.old, tt.new)
				if tt.wantDiff {
					assert.NotNil(t, patch)
					assert.NotEmpty(t, patch)
				} else {
					assert.Nil(t, patch)
				}
			})
		}
	})
}
func TestPatchutilPredicatesPatchutilDiff1(t *testing.T) {
	t.Run("predicatesPatchutilDiff1", func(t *testing.T) {
		if _, err := Diff(nil, func() { fmt.Println("") }); err != nil {
			t.Log(err)
		}
		if _, err := Diff(func() { fmt.Println("") }, nil); err != nil {
			t.Log(err)
		}

		badByte := []byte(`{"name": "Alice"`)
		if _, err := Diff(badByte, badByte); err != nil {
			t.Log(err)
		}

	})
}
func TestPatchutilPredicatesPatchutilGetDiffPath(t *testing.T) {
	t.Run("predicates_patchutil_getDiffPath", func(t *testing.T) {
		pcontent := "/name"
		var opPath json.RawMessage = []byte(`"/name"`)

		tests := []struct {
			name     string
			patch    jsonpatch.Patch
			expected []string
		}{
			{
				name:     "empty patch",
				patch:    jsonpatch.Patch{},
				expected: []string{},
			},
			{
				name: "single operation",
				patch: jsonpatch.Patch{
					{
						"path": &opPath,
					},
				},
				expected: []string{pcontent},
			},
			{
				name: "multiple operations",
				patch: jsonpatch.Patch{
					{
						"path": &opPath,
					},
				},
				expected: []string{pcontent},
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				paths := GetDiffPaths(tt.patch)
				assert.Equal(t, tt.expected, paths)
			})
		}
	})
}
