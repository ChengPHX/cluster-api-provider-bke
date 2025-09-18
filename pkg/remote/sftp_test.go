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
	"os"
	"path/filepath"
	"testing"
)

func TestSftp(t *testing.T) {
	t.Run("NewSftpClient", func(t *testing.T) {
		sshClient := &Ssh{}
		sftpClient := &Sftp{}
		var err error

		if sshClient, err = NewSSHClient(&initHost); err != nil {
			t.Log(err)
		}
		initSshServer.Shutdown()
		initsftpServer.Shutdown()
		if sftpClient, err = NewSFTPClient(sshClient.sshClient); err != nil {
			t.Log(err)
		}

		startServer()
		if sshClient, err = NewSSHClient(&initHost); err != nil {
			t.Log(err)
		}
		if sftpClient, err = NewSFTPClient(sshClient.sshClient); err != nil {
			t.Log(err)
		}
		spath := filepath.Join(os.TempDir(), "abcd")
		if _, err := os.Stat(spath); os.IsNotExist(err) {
			if err := os.WriteFile(spath, []byte(""), os.ModePerm); err != nil {
				t.Log(err)
			}
		}
		if err := sftpClient.UploadFile(spath, os.TempDir()); err != nil {
			t.Log(err)
		}
		if err := sftpClient.UploadFile(filepath.Join(os.TempDir(), "abcddddd"), os.TempDir()); err != nil {
			t.Log(err)
		}
		if err := sftpClient.Close(); err != nil {
			t.Log(err)
		}

		sftpClient.sftpClient = nil
		if err := sftpClient.Close(); err != nil {
			t.Log(err)
		}
		if err := sftpClient.UploadFile(spath, os.TempDir()); err != nil {
			t.Log(err)
		}
	})

}
