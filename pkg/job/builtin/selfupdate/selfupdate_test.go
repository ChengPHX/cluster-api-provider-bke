package selfupdate

import (
	"testing"

	"gopkg.openfuyao.cn/cluster-api-provider-bke/pkg/executor/exec"
)

func TestUpdatePlugin_Execute(t *testing.T) {

	updater := New(&exec.CommandExecutor{})

	commands := []string{
		Name,
	}

	updater.Execute(commands)

}
