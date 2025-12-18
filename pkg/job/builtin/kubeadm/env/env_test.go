/*
 * Copyright (c) 2025 Huawei Technologies Co., Ltd.
 * openFuyao is licensed under Mulan PSL v2.
 * You can use this software according to the terms and conditions of the Mulan PSL v2.
 * You may obtain a copy of Mulan PSL v2 at:
 *          http://license.coscl.org.cn/MulanPSL2
 * THIS SOFTWARE IS PROVIDED ON AN "AS IS" BASIS, WITHOUT WARRANTIES OF ANY KIND,
 * EITHER EXPRESS OR IMPLIED, INCLUDING BUT NOT LIMITED TO NON-INFRINGEMENT,
 * MERCHANTABILITY OR FIT FOR A PARTICULAR PURPOSE.
 * See the Mulan PSL v2 for more details.
 */

package env

import (
	"fmt"
	"testing"
	"time"

	"github.com/shirou/gopsutil/v3/host"
	bkev1beta1 "gopkg.openfuyao.cn/bkecommon/cluster/api/v1beta1"

	"gopkg.openfuyao.cn/cluster-api-provider-bke/pkg/crontab"
	"gopkg.openfuyao.cn/cluster-api-provider-bke/pkg/executor/exec"
	"gopkg.openfuyao.cn/cluster-api-provider-bke/utils/bkeagent/log"
)

func TestExecute(t *testing.T) {
	//t.Run("testInitHosts", testInitHosts)
	//t.Run("TestNodeInfo", TestNodeInfo)
	//t.Run("testInit", testInit)
	t.Run("testSyncTime", TestSyncTime)
	t.Run("testInitRuntime", TestInitRuntime)
}

func TestInitHosts(t *testing.T) {
	//ctx, cancel := context.WithCancel(context.TODO())
	//defer cancel()
	//
	//mgr, err := ctrl.NewManager(ctrl.GetConfigOrDie(), ctrl.Options{
	//	Port: 9443,
	//})
	//if err != nil {
	//	fmt.Println(err.Error())
	//	os.Exit(1)
	//}
	//go mgr.Start(ctx)

	c := New(&exec.CommandExecutor{}, nil)

	command := []string{
		"K8sEnv",
		"init=true",
		"scope=hosts",
		"extraHosts=host1:1.1.1.2",
	}

	result, err := c.Execute(command)
	if err != nil {
		t.Error(err)
	}
	fmt.Println(result)
}

func testInit(t *testing.T) {
	c := New(&exec.CommandExecutor{}, nil)

	command := []string{
		"K8sEnv",
		"init=true",
		"scope=kernel",
	}
	result, err := c.Execute(command)
	if err != nil {
		t.Error(err)
	}
	fmt.Println(result)

}

func TestNodeInfo(t *testing.T) {
	h, _, _, _ := host.PlatformInformation()
	log.Info(h)
}

func TestSyncTime(t *testing.T) {
	c := New(&exec.CommandExecutor{}, nil)
	command := []string{
		"K8sEnv",
		"init=true",
		"scope=time",
	}
	_, err := c.Execute(command)
	if err != nil {
		t.Error(err)
		return
	}
	for {
		if crontab.FindSyncTimeJob() {
			t.Log("job run")
		}
		time.Sleep(time.Second * 60)
		fmt.Println("pass 1 min")
	}
}

func TestInitRuntime(t *testing.T) {
	cfg := &bkev1beta1.BKEConfig{
		Cluster: bkev1beta1.Cluster{
			ContainerRuntime: bkev1beta1.ContainerRuntime{
				CRI:     "docker",
				Runtime: "runc",
			},
			HTTPRepo: bkev1beta1.Repo{
				Domain: "deploy.bocloud.k8s",
				Ip:     "172.28.8.186",
				Port:   "40080",
			},
			ImageRepo: bkev1beta1.Repo{
				Domain: "deploy.bocloud.k8s",
				Ip:     "172.28.8.186",
				Port:   "40443",
				Prefix: "kubernetes",
			},
		},
	}

	c := New(&exec.CommandExecutor{}, cfg)
	command := []string{
		"K8sEnv",
		"init=true",
		"scope=httpRepo,runtime",
	}
	_, err := c.Execute(command)
	if err != nil {
		t.Error(err)
		return
	}

}

func TestKernelParam(t *testing.T) {
	c := New(&exec.CommandExecutor{}, nil)
	command := []string{
		"K8sEnv",
		"init=true",
		"check=true",
		"scope=kernel",
	}
	_, err := c.Execute(command)
	if err != nil {
		t.Error(err)
	}
}
