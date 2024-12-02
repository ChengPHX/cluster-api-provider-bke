package reset

import (
	"gitee.com/openfuyao/bkeagent/pkg/executor/exec"
	"strings"
	"testing"
)

func TestReset(t *testing.T) {
	r := New()

	commands := []string{
		Name,
		"scope=containerRuntime",
	}

	_, err := r.Execute(commands)
	if err != nil {
		t.Error(err)
	}
}

func TestDockerClean(t *testing.T) {
	ec := &exec.CommandExecutor{}
	out, err := ec.ExecuteCommandWithOutput("/bin/sh", "-c", dockerListContainers)
	if err != nil {
		t.Error(err)
		return
	}
	pods := strings.Fields(out)
	for _, pod := range pods {
		println(pod)
	}
}
