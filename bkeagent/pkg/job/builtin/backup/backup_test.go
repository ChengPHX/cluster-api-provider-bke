package backup

import (
	"gitee.com/openfuyao/bkeagent/pkg/executor/exec"
	"fmt"
	"strings"
	"testing"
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
