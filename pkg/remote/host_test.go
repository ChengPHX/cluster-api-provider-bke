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
	"testing"
)

func TestHost(t *testing.T) {
	t.Run("Host", func(t *testing.T) {
		ip := "localhost"

		h := Host{}
		h.Validate()

		h.User = "test"
		h.Validate()

		h.Password = "test"
		h.SSHKey = "test"
		h.Validate()

		h.Address = ip
		h.Validate()

		h.Port = "22"
		h.Validate()

		h1 := Host{
			User:               "asd",
			Password:           "asdf",
			Address:            "127.0.0.1",
			Port:               "22",
			SSHKey:             "11",
			Extra:              map[string]string{},
			ExtraCustomCmdFunc: func(host *Host) Command { return Command{} },
		}
		h1.Password = ""
		h1.SSHKey = ""
		h1.Validate()

		h1.Password = "1"
		h1.SSHKey = "1"
		h1.Port = ""
		h1.Validate()

		h.Fields()

		hs := Hosts{
			{
				User:               h.User,
				Password:           h.Password,
				Address:            h.Address,
				Port:               h.Port,
				SSHKey:             h.SSHKey,
				Extra:              h.Extra,
				ExtraCustomCmdFunc: h.ExtraCustomCmdFunc,
			},
		}
		hs.Remove(ip)
	})
}
