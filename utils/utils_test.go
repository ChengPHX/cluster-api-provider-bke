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
	"errors"
	"fmt"
	"testing"
	"time"

	v1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	confv1beta1 "gopkg.openfuyao.cn/bkecommon/cluster/api/v1beta1"
	
	bkev1beta1 "gopkg.openfuyao.cn/cluster-api-provider-bke/api/v1beta1"
)

var strs = []string{
	"aaaa\nxb",
	"aaaa\r\nb",
	"aaan",
	"aa",
	"cc\tccc",
	" ",
	"",
}
var bkeCluster = bkev1beta1.BKECluster{
	ObjectMeta: v1.ObjectMeta{
		Name:              "test",
		Namespace:         "kube-system",
		CreationTimestamp: v1.Now(),
	},
	Spec: confv1beta1.BKEClusterSpec{
		ClusterConfig: &confv1beta1.BKEConfig{},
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
		if ok := ContainsString(nil, "aaan"); ok {
			t.Error()
		}

		if ok := ContainsString(strs, "xxxx"); ok {
			t.Error()
		}

		if ok := ContainsString(strs, "aaan"); !ok {
			t.Error()
		}
	})
}
func TestUtilsSliceContainsSlice(t *testing.T) {
	t.Run("SliceContainsSlice", func(t *testing.T) {
		if ok := SliceContainsSlice(nil, []string{}); ok {
			t.Error()
		}
		if ok := SliceContainsSlice(strs, []string{}); !ok {
			t.Error()
		}
		if ok := SliceContainsSlice(strs, []string{"aaanxxx"}); ok {
			t.Error()
		}
	})
}
func TestUtilsTrimSpaceSlice(t *testing.T) {
	t.Run("TrimSpaceSlice", func(t *testing.T) {
		TrimSpaceSlice([]string{})
		TrimSpaceSlice(strs)
	})
}
func TestUtilsDeepCopy(t *testing.T) {
	t.Run("DeepCopy", func(t *testing.T) {
		DeepCopy(&bkeCluster)
		DeepCopy(make(chan int))
	})
}
func TestUtilsGroupRun(t *testing.T) {
	t.Run("GroupRun", func(t *testing.T) {

		thread := 1
		input := []interface{}{1, 2, 3, 4, 5, 6, 7}
		errFn := func(m map[interface{}]error) { fmt.Println(m) }
		fn := func(i interface{}) error { return nil }

		if err := GroupRun(thread, errFn, fn, nil); err != nil {
			t.Log(err)
		}

		fn = func(i interface{}) error { return errors.New("this is test") }
		if err := GroupRun(thread, errFn, fn, input); err != nil {
			t.Log(err)
		}
	})
}
func TestUtilsClientObjNS(t *testing.T) {
	t.Run("ClientObjNS", func(t *testing.T) {
		var nilObj *bkev1beta1.BKECluster = nil
		ClientObjNS(nil)
		ClientObjNS(nilObj)
		ClientObjNS(&bkeCluster)
	})
}
func TestUtilsCtxDone(t *testing.T) {
	t.Run("CtxDone", func(t *testing.T) {

		newC := context.Background()
		if CtxDone(newC) {
			t.Error()
		}

		c, cancel := context.WithCancel(context.Background())
		cancel()
		if !CtxDone(c) {
			t.Error()
		}
	})
}
func TestUtilsRemoveTimestamps(t *testing.T) {
	t.Run("RemoveTimestamps", func(t *testing.T) {
		RemoveTimestamps("this-is-test")
	})
}
func TestUtilsCommonPrefix(t *testing.T) {
	t.Run("CommonPrefix", func(t *testing.T) {
		CommonPrefix([]string{})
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
		MostCommonChar([]string{})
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
