package kubelet

import (
	"gitee.com/openfuyao/bkeagent/pkg/executor/exec"
	"gitee.com/openfuyao/bkeagent/pkg/job/builtin/plugin"
	bkeinit "gitee.com/openfuyao/bkecommon/cluster/initialize"
	"fmt"
	"strings"
	"testing"
)

func TestRun(t *testing.T) {
	//t.Run("testRun", testRun)
	//t.Run("GenerationNerdctl", testRunGenerationNerdctl)
	t.Run("runKubeletWithDocker", testRunKubeletWithDocker)
}

func testRunKubeletWithDocker(t *testing.T) {
	bkeconfig := &bkeinit.BkeConfig{}
	bkeinit.SetDefaultBKEConfig(bkeconfig)
	kp := &kubeletPlugin{
		exec: &exec.CommandExecutor{},
	}
	commands := []string{
		kp.Name(),
		"phase=InitControlPlane",
		"extraArgs=--provider-id=bke://bke-docker",
		"generate=true",
	}

	_, err := kp.Execute(commands)
	if err != nil {
		t.Error(err)
	}
}

func TestRunGenerationNerdctl(t *testing.T) {
	kp := &kubeletPlugin{}
	commands := []string{
		kp.Name(),
		"imageRepo=deploy.bocloud.k8s:40443/kubernetes",
		"certificatesDir=/etc/kubernetes/pki",
		"manifestDir=/etc/kubernetes/manifests",
		"kubernetesVersion=v1.25.6",
		"pauseImage=deploy.bocloud.k8s:40443/kubernetes/pause:3.4.1",
		"clusterDNSDomain=cluster.local",
		"kubeconfigPath=/etc/kubernetes/kubelet.conf",
		"providerID=bke://bke-docker/1",
		"hostIP=1.1.1.1",
	}
	config, err := plugin.ParseCommands(kp, commands)
	if err != nil {
		t.Error(err)
		return
	}
	config["kubeletImage"] = "registry.cn-hangzhou.aliyuncs.com/bocloud/kubelet:v1.21.1"
	config["pauseImage"] = "registry.cn-hangzhou.aliyuncs.com/bocloud/pause:3.4.1"

	command, args, err := nerdctlRunKubeletCommand(config)
	if err != nil {
		t.Error(err)
	}

	fmt.Println(command)
	fmt.Println(strings.Join(args, " "))
}

func testRun(t *testing.T) {
	bkeconfig := &bkeinit.BkeConfig{}
	bkeinit.SetDefaultBKEConfig(bkeconfig)
	kp := &kubeletPlugin{
		exec: &exec.CommandExecutor{},
	}
	commands := []string{
		kp.Name(),
		"phase=InitControlPlane",
		"imageRepo=registry.cn-hangzhou.aliyuncs.com/bocloud",
	}

	_, err := kp.Execute(commands)
	if err != nil {
		t.Error(err)
	}
}
