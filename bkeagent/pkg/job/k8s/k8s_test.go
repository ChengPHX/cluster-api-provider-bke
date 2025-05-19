package k8s

import (
	"context"
	"fmt"
	"io/ioutil"
	"os"
	"testing"

	"gopkg.openfuyao.cn/bkeagent/pkg/executor/exec"
	_ "k8s.io/apimachinery/pkg/util/runtime"
	_ "k8s.io/client-go/kubernetes/scheme"
	ctrl "sigs.k8s.io/controller-runtime"
)

func TestExecute(t *testing.T) {
	ctx, cancel := context.WithCancel(context.TODO())
	defer cancel()

	mgr, err := ctrl.NewManager(ctrl.GetConfigOrDie(), ctrl.Options{
		Port: 9443,
	})
	if err != nil {
		fmt.Println(err.Error())
		os.Exit(1)
	}
	go mgr.Start(ctx)

	// Test execution method
	t1 := Task{
		K8sClient: mgr.GetClient(),
		Exec:      &exec.CommandExecutor{},
	}
	// workspace
	_ = os.Mkdir("/tmp/bkeagent", os.ModePerm)

	command := []string{}
	t.Run("configmap", func(t *testing.T) {
		f1 := "/tmp/bkeagent/c1.sh"
		data := `#!/bin/bash
# A simple Bash script
ps aux
echo ConfigMap!
`
		err = ioutil.WriteFile(f1, []byte(data), os.ModePerm)
		if err != nil {
			t.Error(err)
		}
		command = []string{
			fmt.Sprintf("configmap:kube-system/bkeagent-configmap:rw:%s", f1),
			fmt.Sprintf("configmap:bkeagent-configmap:rw:%s", f1),
			fmt.Sprintf("configmap:kube-system/bkeagent-configmap:ro:%s", "/tmp/bkeagent/c2.sh"),
			"configmap:bkeagent-configmap:rx:shell",
			"configmap:default/bkeagent-configmap:rx:/tmp/bkeagent/result.log",
			"configmap:default/bkeagent-configmap:rx:/tmp/bkeagent/mnk/result.log",
		}
		_, err = t1.Execute(command)
		if err != nil {
			t.Error(err)
		}
		//fmt.Println(fmt.Sprintf("result: %s", result))
	})

	t.Run("secret", func(t *testing.T) {
		f1 := "/tmp/bkeagent/s1.sh"
		data := `#!/bin/bash
# A simple Bash script
ps aux
echo Secret!
`
		err = ioutil.WriteFile(f1, []byte(data), os.ModePerm)
		if err != nil {
			t.Error(err)
		}
		command = []string{
			fmt.Sprintf("secret:kube-system/bkeagent-secret:rw:%s", f1),
			fmt.Sprintf("secret:bkeagent-secret:rw:%s", f1),
			fmt.Sprintf("secret:kube-system/bkeagent-secret:ro:%s", "/tmp/bkeagent/s2.sh"),
			"secret:bkeagent-secret:rx:shell",
			"secret:default/bkeagent-secret:rx:/tmp/bkeagent/secret.log",
			"secret:default/bkeagent-secret:rx:/tmp/bkeagent/mnk/secret.log",
		}
		_, err = t1.Execute(command)
		if err != nil {
			t.Error(err)
		}
	})

	t.Run("error", func(t *testing.T) {
		command = []string{
			fmt.Sprintf("abc:kube-system/bkeagent-secret:ro:%s", "tmp/bkeagent/error.sh"),
		}
		_, err = t1.Execute(command)
		if err == nil {
			t.Error("Test Failed")
		}
		fmt.Println(err.Error())

		command = []string{
			"secret:default/bkeagent-secret:ro:tmp/bkeagent/secret.log",
		}
		_, err = t1.Execute(command)
		if err == nil {
			t.Error("Test Failed")
		}
		fmt.Println(err.Error())

		command = []string{
			"secret:default/bkeagent-secret:rxtmp/bkeagent/secret.log",
		}
		_, err = t1.Execute(command)
		if err == nil {
			t.Error("Test Failed")
		}
		fmt.Println(err.Error())

		command = []string{
			"secret:default/ns/bkeagent-secret:rx:tmp/bkeagent/secret.log",
		}
		_, err = t1.Execute(command)
		if err == nil {
			t.Error("Test Failed")
		}
		fmt.Println(err.Error())

		command = []string{
			"configmap:default/bkeagent-secret:rm:/tmp/bkeagent/secret.log",
		}
		_, err = t1.Execute(command)
		if err == nil {
			t.Error("Test Failed")
		}
		fmt.Println(err.Error())
	})
}
