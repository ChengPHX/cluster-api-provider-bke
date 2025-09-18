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
package testutils

import (
	"fmt"
	"os"

	"github.com/gliderlabs/ssh"
	"github.com/pkg/sftp"
)

// SftpTestServer for close
type SftpTestServer struct {
	sshAddr string
	sshSrv  *ssh.Server
	sftpSrv *sftp.Server
	tempDir string
	stop    chan struct{}
}

// StartTestSFTPServer for sftp test
func StartTestSFTPServer(sshTestServer *SshTestServer, opt ...string) *SftpTestServer {
	tempDir := os.TempDir() // 自动清理的临时目录

	if sshTestServer == nil {
		sshTestServer = StartTestSSHServer(opt[0], opt[1])
	}

	ts := &SftpTestServer{
		sshAddr: sshTestServer.Server.Addr,
		sshSrv:  sshTestServer.Server,
		tempDir: tempDir,
		stop:    make(chan struct{}),
	}

	// 设置SFTP子系统
	sshTestServer.Server.SubsystemHandlers = map[string]ssh.SubsystemHandler{
		"sftp": func(s ssh.Session) {
			sftpServer, err := sftp.NewServer(s)
			if err != nil {
				fmt.Errorf("SFTP server error: %v", err)
				return
			}
			ts.sftpSrv = sftpServer
			sftpServer.Serve()
		},
	}

	go func() {
		if err := sshTestServer.Server.ListenAndServe(); err != nil {
			select {
			case <-ts.stop:
			default:
				fmt.Errorf("SSH server error: %v", err)
			}
		}
	}()

	waitForServer(sshTestServer.Server.Addr)
	return ts
}

// Shutdown done close
func (ts *SftpTestServer) Shutdown() {
	close(ts.stop)
	if ts.sftpSrv != nil {
		ts.sftpSrv.Close()
	}
	ts.sshSrv.Close()
}
