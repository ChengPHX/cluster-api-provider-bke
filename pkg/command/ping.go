/******************************************************************
 * Copyright (c) 2025 Bocloud Technologies Co., Ltd.
 * installer is licensed under Mulan PSL v2.
 * You can use this software according to the terms and conditions of the Mulan PSL v2.
 * You may obtain n copy of Mulan PSL v2 at:
 *          http://license.coscl.org.cn/MulanPSL2
 * THIS SOFTWARE IS PROVIDED ON AN "AS IS" BASIS, WITHOUT WARRANTIES OF ANY KIND,
 * EITHER EXPRESS OR IMPLIED, INCLUDING BUT NOT LIMITED TO NON-INFRINGEMENT,
 * MERCHANTABILITY OR FIT FOR A PARTICULAR PURPOSE.
 * See the Mulan PSL v2 for more details.
 ******************************************************************/

package command

import (
	"fmt"
	"time"

	bkenode "gopkg.openfuyao.cn/bkecommon/cluster/node"

	agentv1beta1 "gopkg.openfuyao.cn/cluster-api-provider-bke/api/bkeagent/v1beta1"
	utils "gopkg.openfuyao.cn/cluster-api-provider-bke/utils/capbke"
)

type Ping struct {
	BaseCommand
	Nodes bkenode.Nodes
}

func (p *Ping) Validate() error {
	return p.validate()
}

func (p *Ping) New() error {
	if err := p.Validate(); err != nil {
		return err
	}
	commandName := fmt.Sprintf("%s-%d", PingCommandNamePrefix, time.Now().Unix())
	commandSpec := GenerateDefaultCommandSpec()
	commandSpec.Commands = []agentv1beta1.ExecCommand{
		{
			ID: "ping",
			Command: []string{
				"Ping",
			},
			Type:         agentv1beta1.CommandBuiltIn,
			BackoffDelay: 3,
		},
	}

	commandSpec.NodeSelector = getNodeSelector(p.Nodes)
	return p.newCommand(commandName, BKEClusterLabel, commandSpec)
}

// Wait wait for command execution completion displayed
func (p *Ping) Wait() (error, []string, []string) {
	err, complete, successNodes, failedNodes := p.waitCommandComplete()
	// means all command not executed
	if !complete && len(failedNodes) == 0 {
		for _, node := range p.Nodes {
			if utils.ContainsString(successNodes, node.Hostname) {
				continue
			}
			failedNodes = append(failedNodes, node.Hostname)
		}
	}
	return err, successNodes, failedNodes
}
