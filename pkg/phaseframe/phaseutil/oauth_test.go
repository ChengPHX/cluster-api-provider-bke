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
package phaseutil

import (
	"crypto/sha256"
	"testing"
)

func TestOauth(t *testing.T) {
	uic := UserInfoConfig{
		PasswdLength:  12,
		SaltLength:    16,
		Iterations:    100000,
		KeyLength:     64,
		EncryptMethod: sha256.New,
	}

	user := User{}
	t.Run("checkDefaultUserExisted", func(t *testing.T) {
		checkDefaultUserExisted(initDynamic, "admin")
	})

	t.Run("encryptPassword", func(t *testing.T) {
		encryptPassword([]byte("dddddddddddddd"), uic)
	})

	t.Run("generateRandomIndex", func(t *testing.T) {
		generateRandomIndex(64)
	})
	t.Run("generatePassword", func(t *testing.T) {
		generatePassword(64)
	})

	t.Run("prepareUserInstance", func(t *testing.T) {
		prepareUserInstance("admin", "admin")
	})

	t.Run("GenerateDefaultUserInfo", func(t *testing.T) {
		GenerateDefaultUserInfo(initDynamic, uic)
	})

	t.Run("StructToUnstructured", func(t *testing.T) {
		StructToUnstructured(uic)
	})

	t.Run("CreateUserInfo", func(t *testing.T) {
		CreateUserInfo(initDynamic, &user)
	})

	t.Run("GetUserInfo", func(t *testing.T) {
		GetUserInfo(initDynamic, "admin")
	})
}
