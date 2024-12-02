package ping

import (
	"gitee.com/openfuyao/bkeagent/pkg/job/builtin/plugin"
	"gitee.com/openfuyao/bkeagent/utils"
)

const name = "Ping"

type Ping struct{}

func New() plugin.Plugin {
	return &Ping{}
}

func (Ping) Name() string {
	return name
}

func (Ping) Param() map[string]plugin.PluginParam {
	return nil
}

func (Ping) Execute(commands []string) ([]string, error) {
	return []string{"pong", utils.HostName()}, nil
}
