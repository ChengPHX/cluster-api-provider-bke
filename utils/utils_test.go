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

var strs = []string{
	"aaaaxb",
	"aaaab",
	"aaan",
	"ccccc",
}
var bkeCluster = bkev1beta1.BKECluster{
	ObjectMeta: v1.ObjectMeta{
		Name:      "test",
		Namespace: "kube-system",
	},
}

func TestUtilsSliceRemoveString(t *testing.T) {
	t.Run("SliceRemoveString", func(t *testing.T) {
		SliceRemoveString(strs, "aaan")
	})
}
func TestUtilsSliceExcludeSlice(t *testing.T) {
	t.Run("SliceExcludeSlice", func(t *testing.T) {
		SliceExcludeSlice(strs, []string{"aaan"})
	})
}
func TestUtilsContainsString(t *testing.T) {

	t.Run("ContainsString", func(t *testing.T) {
		ContainsString(strs, "aaan")
	})
}
func TestUtilsSliceContainsSlice(t *testing.T) {
	t.Run("SliceContainsSlice", func(t *testing.T) {
		SliceContainsSlice(strs, []string{})
	})
}
func TestUtilsTrimSpaceSlice(t *testing.T) {
	t.Run("TrimSpaceSlice", func(t *testing.T) {
		TrimSpaceSlice(strs)
	})
}
func TestUtilsDeepCopy(t *testing.T) {
	t.Run("DeepCopy", func(t *testing.T) {
		DeepCopy(bkeCluster)
	})
}
func TestUtilsGroupRun(t *testing.T) {
	t.Run("GroupRun", func(t *testing.T) {
		thread := 2
		GroupRun(thread, func(m map[interface{}]error) {
			fmt.Println(m)
		}, func(i interface{}) error {
			return nil
		}, bkeCluster)
	})
}
func TestUtilsClientObjNS(t *testing.T) {
	t.Run("ClientObjNS", func(t *testing.T) {
		ClientObjNS(&bkeCluster)
	})
}
func TestUtilsCtxDone(t *testing.T) {
	t.Run("CtxDone", func(t *testing.T) {
		c, cancel := context.WithCancel(context.Background())
		defer cancel()
		CtxDone(c)
	})
}
func TestUtilsRemoveTimestamps(t *testing.T) {
	t.Run("RemoveTimestamps", func(t *testing.T) {
		RemoveTimestamps("this-is-test")
	})
}
func TestUtilsCommonPrefix(t *testing.T) {
	t.Run("CommonPrefix", func(t *testing.T) {
		CommonPrefix(strs)
	})
}
func TestUtilsCommonPrefixOfTwo(t *testing.T) {
	t.Run("CommonPrefixOfTwo", func(t *testing.T) {
		CommonPrefixOfTwo("this", "is")
	})
}
func TestUtilsMin(t *testing.T) {
	t.Run("Min", func(t *testing.T) {
		a := 50
		b := 100
		min(a, b)
	})
}
func TestUtilsRemoveDuplicateElement(t *testing.T) {
	t.Run("RemoveDuplicateElement", func(t *testing.T) {
		RemoveDuplicateElement(strs)
	})
}
func TestUtilsB64Encode(t *testing.T) {
	t.Run("B64Encode", func(t *testing.T) {
		if r := B64Encode("this is test"); r != "dGhpcyBpcyB0ZXN0" {
			t.Error()
		}
	})
}
func TestUtilsB64Decode(t *testing.T) {
	t.Run("B64Decode", func(t *testing.T) {
		if r, err := B64Decode("dGhpcyBpcyB0ZXN0"); err != nil || r != "this is test" {
			t.Error()
		}
	})
}
func TestUtils(t *testing.T) {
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
