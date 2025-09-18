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
package annotation

import (
	"testing"

	corev1 "k8s.io/api/core/v1"
	v1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func TestAnnotation(t *testing.T) {
	s := &corev1.Secret{
		ObjectMeta: v1.ObjectMeta{
			Namespace:   "kube-system",
			Name:        "test-sa",
			Annotations: map[string]string{},
		},
	}
	t.Run("SetBKEClusterDefaultAnnotation", func(t *testing.T) {
		SetBKEClusterDefaultAnnotation(s)
	})

	t.Run("RemoveAnnotation", func(t *testing.T) {
		RemoveAnnotation(s, DeleteIgnoreTargetClusterAnnotationKey)
		s.SetAnnotations(nil)
		RemoveAnnotation(s, DeleteIgnoreTargetClusterAnnotationKey)
	})

	t.Run("BKENormalEventAnnotation", func(t *testing.T) {
		BKENormalEventAnnotation()
	})

	t.Run("BKEFinishEventAnnotation", func(t *testing.T) {
		BKEFinishEventAnnotation()
	})

	t.Run("HasAnnotation", func(t *testing.T) {
		HasAnnotation(s, DeleteIgnoreTargetClusterAnnotationKey)

		s.SetAnnotations(map[string]string{
			DeleteIgnoreTargetClusterAnnotationKey: "true",
		})
		HasAnnotation(s, DeleteIgnoreTargetClusterAnnotationKey)
	})

	t.Run("HasAnnotation", func(t *testing.T) {
		SetAnnotation(s, DeleteIgnoreTargetClusterAnnotationKey, "true")
		s.Annotations = nil
		SetAnnotation(s, DeleteIgnoreTargetClusterAnnotationKey, "true")
	})
}
