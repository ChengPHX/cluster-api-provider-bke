package selfupdate

import (
	"gopkg.openfuyao.cn/bkeagent/pkg/executor/exec"
	"testing"
)

func TestUpdatePlugin_Execute(t *testing.T) {

	updater := New(&exec.CommandExecutor{})

	commands := []string{
		Name,
	}

	_, err := updater.Execute(commands)
	if err != nil {
		t.Errorf("Execute error: %v", err)
		return
	}

}
