package selfupdate

import (
	"gitee.com/openfuyao/bkeagent/pkg/executor/exec"
	"testing"
)

func TestUpdatePlugin_Execute(t *testing.T) {

	updater := New(&exec.CommandExecutor{})

	commands := []string{
		Name,
		"agentUrl=http://http.bocloud.k8s:40080/files/bkeagent-latest-linux-amd64",
	}

	_, err := updater.Execute(commands)
	if err != nil {
		t.Errorf("Execute error: %v", err)
		return
	}

}
