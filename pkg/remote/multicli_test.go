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
)

func TestMulticli(t *testing.T) {
	t.Run("Multicli", func(t *testing.T) {
		h := Host{
			Port:     "22",
			Address:  "localhost",
			User:     "root",
			Password: "beyond#11",
			SSHKey:   "",
		}

		multiCli := NewMultiCli(context.Background())
		multiCli.SetLogger(&zap.SugaredLogger{})

		if err := multiCli.RegisterHosts([]Host{h}); err != nil {
			t.Log(err)
		}

		multiCli.AvailableHosts()

		multiCli.RegisterHostsCustomCmdFunc(func(host *Host) Command {
			return Command{}
		})

		multiCli.Run(Command{})

		if err := multiCli.RegisterHostsInfo(); err != nil {
			t.Log(err)
		}
		multiCli.RemoveHost(h.Address)

		if err := multiCli.RegisterHosts([]Host{h}); err != nil {
			t.Log(err)
		}

		if err := multiCli.RegisterHosts([]Host{h}); err != nil {
			t.Log(err)
		}
		multiCli.RemoveHostsCustomCmdFunc()
		multiCli.Close()
	})
}
