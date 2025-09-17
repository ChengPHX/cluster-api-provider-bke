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
	"net"
	"testing"
	"time"

	gossh "golang.org/x/crypto/ssh"
)

func TestUtilsSsh(t *testing.T) {
	t.Run("ssh", func(t *testing.T) {
		initSshServer := StartTestSSHServer(initUser, initPassword)
		defer initSshServer.Shutdown()

		config := &gossh.ClientConfig{
			User:            initUser,
			Auth:            []gossh.AuthMethod{gossh.Password(initPassword)},
			Timeout:         30 * time.Second,
			HostKeyCallback: func(hostname string, remote net.Addr, key gossh.PublicKey) error { return nil },
		}
		//config.SetDefaults()

		sshClient, err := gossh.Dial("tcp", initSshServer.Server.Addr, config)
		if err != nil {
			fmt.Println(fmt.Sprintf("err %v", err))
		}

		session, err := sshClient.NewSession()
		if err != nil {
			fmt.Println(fmt.Sprintf("err %v", err))
		}
		defer session.Close()

		if err := session.Run("echo"); err != nil {
			fmt.Println(fmt.Sprintf("err %v", err))
		}
		if err := session.Run("error"); err != nil {
			fmt.Println(fmt.Sprintf("err %v", err))
		}
	})
}
