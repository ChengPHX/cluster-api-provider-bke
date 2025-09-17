/*
Copyright (c) 2024 Bocloud Technologies Co., Ltd.
addonutil is licensed under Mulan PSL v2.
You can use this software according to the terms and conditions of the Mulan PSL v2.
You may obtain a copy of Mulan PSL v2 at:
          http://license.coscl.org.cn/MulanPSL2
*/

package addonutil

import (
	"fmt"
	"sort"

	"helm.sh/helm/v3/pkg/releaseutil"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
)

// 额外保留的 ListKinds
var ListKinds = []string{
	"ConfigMapList",
	"SecretList",
	"ClusterRoleList",
	"ClusterRoleBindingList",
	"RoleList",
	"RoleBindingList",
}

func SortInstallUnstructuredByKind(unstructs []unstructured.Unstructured) []unstructured.Unstructured {
	sort.SliceStable(unstructs, func(i, j int) bool {
		return lessByKind(unstructs[i].GetKind(), unstructs[j].GetKind(), releaseutil.InstallOrder, false)
	})
	return unstructs
}

func SortUninstallUnstructuredByKind(unstructs []unstructured.Unstructured) []unstructured.Unstructured {
	sort.SliceStable(unstructs, func(i, j int) bool {
		return lessByKind(unstructs[i].GetKind(), unstructs[j].GetKind(), releaseutil.UninstallOrder, true)
	})
	return unstructs
}

// 提取创建 ordering map 的逻辑
func createOrderingMap(o releaseutil.KindSortOrder) map[string]int {
	ordering := make(map[string]int, len(o))
	for v, k := range o {
		ordering[k] = v
	}
	return ordering
}

// 统一的比较函数
func lessByKind(kindA, kindB string, o releaseutil.KindSortOrder, unknownFirst bool) bool {
	ordering := createOrderingMap(o)
	first, aok := ordering[kindA]
	second, bok := ordering[kindB]

	if !aok && !bok {
		if kindA != kindB {
			return kindA < kindB
		}
		return first < second
	}

	if !aok {
		return unknownFirst
	}
	if !bok {
		return !unknownFirst
	}
	return first < second
}

func IsListKind(kind string) bool {
	for _, listKind := range ListKinds {
		if listKind == kind {
			return true
		}
	}
	return false
}

// UnwrapList 解开List类型的资源，返回解开后的资源列表
func UnwrapList(unstruct unstructured.Unstructured) ([]unstructured.Unstructured, error) {
	if !IsListKind(unstruct.GetKind()) {
		return []unstructured.Unstructured{unstruct}, nil
	}

	items, found, err := unstructured.NestedSlice(unstruct.Object, "items")
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, fmt.Errorf("no items found in list")
	}

	var unwrapped []unstructured.Unstructured
	for _, item := range items {
		unwrapped = append(unwrapped, unstructured.Unstructured{Object: item.(map[string]interface{})})
	}
	return unwrapped, nil
}
