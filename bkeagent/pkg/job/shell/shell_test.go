package shell

import (
	"gitee.com/openfuyao/bkeagent/pkg/executor/exec"
	"fmt"
	"testing"
)

func TestExecute(t *testing.T) {

	t1 := Task{Exec: &exec.CommandExecutor{}}

	t.Run("iptables", func(t *testing.T) {
		command := []string{"iptables", "--table", "nat", "--list"}

		result, err := t1.Execute(command)
		if err != nil {
			t.Errorf("execute failed %s", err.Error())
		}
		fmt.Println(len(result))
	})

	t.Run("file", func(t *testing.T) {
		command2 := []string{"iptables", "--table", "nat", "--list", ">", "/tmp/iptables.rule"}

		result, err := t1.Execute(command2)
		if err != nil {
			t.Errorf("execute failed %s", err.Error())
		}
		fmt.Println(len(result))
	})

}
