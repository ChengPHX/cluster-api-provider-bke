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

package log

import "testing"

func TestLog(t *testing.T) {
	t.Run("Debug", func(t *testing.T) {
		Debug("this is test")
	})
	t.Run("Debugf", func(t *testing.T) {
		Debugf("this is %s", "test")
	})
	t.Run("Info", func(t *testing.T) {
		Info("this is test")
	})
	t.Run("Infof", func(t *testing.T) {
		Infof("this is %s", "test")
	})
	t.Run("Warn", func(t *testing.T) {
		Warn("this is test")
	})
	t.Run("Warnf", func(t *testing.T) {
		Warnf("this is %s", "test")
	})
	t.Run("Error", func(t *testing.T) {
		Error("this is test")
	})
	t.Run("Errorf", func(t *testing.T) {
		Errorf("this is %s", "test")
	})

	t.Run("Errorf", func(t *testing.T) {
		With("this is %s", "test")
	})

	t.Run("Named", func(t *testing.T) {
		Named("this is test")
	})

	t.Run("WriteTo", func(t *testing.T) {
		WriteTo()
	})
}
