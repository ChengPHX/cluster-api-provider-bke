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
	"bufio"
	"testing"
)

func TestSsh(t *testing.T) {
	t.Run("NewSSHClient", func(t *testing.T) {
		h := Host{
			Port:     "22",
			Address:  "localhost",
			User:     "root",
			Password: "beyond#11",
			SSHKey:   "",
		}

		if _, err := NewSSHClient(&h); err != nil {
			t.Log(err)
		}

		if _, err := NewNormalSSHClient(h.User, h.Password, h.Address, h.Port); err != nil {
			t.Log(err)
		}

		if _, err := NewWithOutPassSSHClient(&h); err != nil {
			t.Log(err)
		}

		sshClient := Ssh{}
		if _, _, err := sshClient.Exec("ls"); err != nil {
			t.Log(err)
		}
		if _, err := sshClient.readPipe(&bufio.Reader{}); err != nil {
			t.Log(err)
		}
		if err := sshClient.Close(); err != nil {
			t.Log(err)
		}
	})
}
