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
	"context"
	"fmt"
	"net"
	"strings"
	"time"

	"github.com/gliderlabs/ssh"
)

// SshTestServer for get port、ip、close
type SshTestServer struct {
	addr   string
	Port   string
	Ip     string
	Server *ssh.Server
	stop   chan struct{}
}

// StartTestSSHServer ssh test server
func StartTestSSHServer(user, passwd string, handlers ...ssh.Handler) *SshTestServer {
	if len(handlers) == 0 {
		handlers = append(handlers, defaultHandler)
	}

	port := findFreePort()

	addr := fmt.Sprintf("127.0.0.1:%d", port)

	server := &ssh.Server{
		Addr:    addr,
		Handler: handlers[0],
		PasswordHandler: func(ctx ssh.Context, pass string) bool {
			return ctx.User() == user && pass == passwd
		},
	}
	ts := &SshTestServer{
		addr:   addr,
		Port:   fmt.Sprintf("%d", port),
		Server: server,
		stop:   make(chan struct{}),
	}

	go func() {
		if err := server.ListenAndServe(); err != nil {
			select {
			case <-ts.stop:
			default:
				fmt.Errorf("SSH server error: %v", err)
			}
		}
	}()

	waitForServer(addr)
	return ts
}

// Shutdown done close
func (ts *SshTestServer) Shutdown() {
	ts.Server.Close()
	close(ts.stop)
}
func defaultHandler(s ssh.Session) {

	cmd := s.Command()

	if len(cmd) == 0 {
		fmt.Fprint(s, "default response")
		return
	}

	switch cmd[0] {
	case "echo":
		fmt.Fprint(s, strings.Join(cmd[1:], " "))
	case "error":
		fmt.Fprint(s.Stderr(), "error occurred")
		s.Exit(1)
	default:
		fmt.Fprint(s, "unknown command")
	}
}
func waitForServer(addr string) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second) // 5秒钟超时时间
	defer cancel()

	for {
		select {
		case <-ctx.Done():
			fmt.Println("SSH server failed to start")
		default:
			//conn, err := net.Dial("tcp", addr)
			//if err == nil {
			//	if err := conn.Close(); err != nil {
			//	}
			//	return
			//}

			conn, err := net.Dial("tcp", addr)
			if err != nil {
				time.Sleep(100 * time.Millisecond) // 暂停100毫秒
			}
			if err := conn.Close(); err != nil {
				fmt.Println(err)
			}
			return
		}
	}
}
func findFreePort() int {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
	}
	defer listener.Close()
	addr, ok := listener.Addr().(*net.TCPAddr)
	if !ok {
		fmt.Println(ok)
	}

	return addr.Port
}
