package containerd

import (
	"gitee.com/openfuyao/bkeagent/pkg/executor/exec"
	"fmt"
	"testing"
)

func TestExecute(t *testing.T) {

	c := New(&exec.CommandExecutor{})

	command := []string{
		"InstallContainerd",
		"repo=deploy.bocloud.k8s:40443",
		"sandbox=deploy.bocloud.k8s:40443/kubernetes/pause:3.8",
		"url=http://deploy.bocloud.k8s:40080/files/containerd-1.6.16-linux-amd64.tar.gz",
		"directory=/tmp",
		"insecureRegistries=deploy.bocloud.k8s:40443,dcr.io:5000,abcsys.cn:5000,registry01.com:5000,registry.com:5000",
	}

	result, err := c.Execute(command)
	if err != nil {
		t.Error(err)
	}
	fmt.Println(result)
}
