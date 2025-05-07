package backup

import (
	"fmt"
	"strings"
	"testing"

	"gopkg.openfuyao.cn/bkeagent/pkg/executor/exec"
)

func TestBackup(t *testing.T) {
	// backup /etc/kubernetes it's a must
	dirs := []string{
		"/etc/kubernetes",
	}
	command := []string{
		Name,
		fmt.Sprintf("backupDirs=%s", strings.Join(dirs, ",")),
	}
	e := &exec.CommandExecutor{}

	bp := New(e)
	if _, err := bp.Execute(command); err != nil {
		t.Fatal(err)
	}
	return
}
