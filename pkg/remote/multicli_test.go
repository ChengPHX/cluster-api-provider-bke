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
	"testing"

	"go.uber.org/zap"
	"gopkg.openfuyao.cn/cluster-api-provider-bke/testutils"
)

var initHost = Host{
	Port:     "22",
	Address:  "127.0.0.1",
	User:     "root",
	Password: "beyond#11",
	SSHKey:   "",
}
var initLog *zap.SugaredLogger
var initSshServer *testutils.SshTestServer
var initsftpServer *testutils.SftpTestServer

func TestMain(m *testing.M) {
	startServer()
	initLog = testutils.NewLog()
	m.Run()
	initsftpServer.Shutdown()
	initSshServer.Shutdown()
}
func startServer() {
	initSshServer = testutils.StartTestSSHServer(initHost.User, initHost.Password)
	//defer initSshServer.Shutdown()
	initsftpServer = testutils.StartTestSFTPServer(initSshServer)
	//defer sftpServer.Shutdown()
	initHost.Port = initSshServer.Port
}
func TestMulticli(t *testing.T) {
	t.Run("Multicli", func(t *testing.T) {

		multiCli := NewMultiCli(context.Background())
		multiCli.SetLogger(initLog)

		if err := multiCli.RegisterHosts([]Host{}); err != nil {
			t.Log(err)
		}
		if err := multiCli.RegisterHosts([]Host{{Port: "1122"}}); err != nil {
			t.Log(err)
		}
		if err := multiCli.RegisterHosts([]Host{initHost}); err != nil {
			t.Log(err)
		}

		multiCli.AvailableHosts()

		multiCli.RegisterHostsCustomCmdFunc(func(host *Host) Command {
			return Command{}
		})
		multiCli.RemoveHostsCustomCmdFunc()

		multiCli.RemoveHost(initHost.Address)

		multiCli.Close()
	})

}
func TestMulticli2(t *testing.T) {
	t.Run("Multicli2", func(t *testing.T) {
		//cxt, _ := context.WithTimeout(context.Background(), 1*time.Second)
		cxt := context.Background()
		multiCli := NewMultiCli(cxt)
		multiCli.SetLogger(initLog)

		if err := multiCli.RegisterHosts([]Host{initHost}); err != nil {
			t.Log(err)
		}

		multiCli.RegisterHostsCustomCmdFunc(func(host *Host) Command {
			return Command{}
		})

		multiCli.RegisterCustomCmdFunc(initHost.Address, func(host *Host) Command {
			return Command{}
		})

		multiCli.RemoveCustomCmdFunc(initHost.Address)

		//multiCli.Run(Command{Cmds: Commands{"echo"}})
		multiCli.Close()
	})
}
