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

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestRemoteCli(t *testing.T) {
	t.Run("RemoteCli", func(t *testing.T) {

		f := filepath.Join(os.TempDir(), "1")
		if _, err := os.Stat(f); os.IsNotExist(err) {
			if err = os.WriteFile(f, []byte(""), 0664); err != nil { // 0664 文件权限
				t.Log(err)
			}
		}

		if _, err := NewRemoteClient(&Host{}); err != nil {
			t.Log(err)
		}
		if _, err := NewRemoteClient(&Host{User: "aa", Address: "127.0.0.2", Port: "1122"}); err != nil {
			t.Log(err)
		}

		rclient, err := NewRemoteClient(&initHost)
		if err != nil {
			t.Log(err)
		}
		stdErrChan := make(chan CombineOut)
		stdOutChan := make(chan CombineOut)

		rclient.Exec(context.Background(), Command{
			Cmds: Commands{
				"echo",
			},
			FileUp: []File{
				{
					Src: filepath.Join(os.TempDir(), "1"),
					Dst: os.TempDir(),
				},
			},
		}, stdErrChan, stdOutChan)

		if err := rclient.CloseRemoteCli(); err != nil {
			t.Log(err)
		}
		if err := rclient.CloseRemoteCli(); err != nil {
			t.Log(err)
		}

	})
}
