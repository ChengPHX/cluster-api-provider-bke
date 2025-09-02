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

package utils

import (
	"context"
	"fmt"
	"testing"
	"time"

	v1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	bkev1beta1 "gopkg.openfuyao.cn/cluster-api-provider-bke/api/v1beta1"
)

func TestUtils(t *testing.T) {
	strs := []string{
		"aaaaxb",
		"aaaab",
		"aaan",
		"ccccc",
	}
	bkeCluster := bkev1beta1.BKECluster{
		ObjectMeta: v1.ObjectMeta{
			Name:      "test",
			Namespace: "kube-system",
		},
	}
	t.Run("SliceRemoveString", func(t *testing.T) {
		SliceRemoveString(strs, "aaan")
	})
	t.Run("SliceExcludeSlice", func(t *testing.T) {
		SliceExcludeSlice(strs, []string{"aaan"})
	})

	t.Run("ContainsString", func(t *testing.T) {
		ContainsString(strs, "aaan")
	})
	t.Run("SliceContainsSlice", func(t *testing.T) {
		SliceContainsSlice(strs, []string{})
	})
	t.Run("TrimSpaceSlice", func(t *testing.T) {
		TrimSpaceSlice(strs)
	})
	t.Run("DeepCopy", func(t *testing.T) {
		DeepCopy(bkeCluster)
	})
	t.Run("GroupRun", func(t *testing.T) {
		thread := 2
		GroupRun(thread, func(m map[interface{}]error) {
			fmt.Println(m)
		}, func(i interface{}) error {
			return nil
		}, bkeCluster)
	})
	t.Run("ClientObjNS", func(t *testing.T) {
		ClientObjNS(&bkeCluster)
	})
	t.Run("CtxDone", func(t *testing.T) {
		c, cancel := context.WithCancel(context.Background())
		defer cancel()
		CtxDone(c)
	})
	t.Run("RemoveTimestamps", func(t *testing.T) {
		RemoveTimestamps("this-is-test")
	})
	t.Run("CommonPrefix", func(t *testing.T) {
		CommonPrefix(strs)
	})

	t.Run("CommonPrefixOfTwo", func(t *testing.T) {
		CommonPrefixOfTwo("this", "is")
	})
	t.Run("min", func(t *testing.T) {
		a := 50
		b := 100
		min(a, b)
	})
	t.Run("RemoveDuplicateElement", func(t *testing.T) {
		RemoveDuplicateElement(strs)
	})
	t.Run("B64Encode", func(t *testing.T) {
		if r := B64Encode("this is test"); r != "dGhpcyBpcyB0ZXN0" {
			t.Error()
		}
	})
	t.Run("B64Decode", func(t *testing.T) {
		if r, err := B64Decode("dGhpcyBpcyB0ZXN0"); err != nil || r != "this is test" {
			t.Error()
		}
	})
	t.Run("MostCommonChar", func(t *testing.T) {
		MostCommonChar(strs)
	})
	t.Run("TimeNowStr", func(t *testing.T) {
		TimeNowStr()
	})
	t.Run("TimeFormat", func(t *testing.T) {
		TimeFormat(time.Now())
	})
	t.Run("Random", func(t *testing.T) {
		min := 1
		max := 100
		Random(min, max)
	})
}
