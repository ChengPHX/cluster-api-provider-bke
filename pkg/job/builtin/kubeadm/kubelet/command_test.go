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

package kubelet

import (
	"testing"
)

func TestRunKubeletCommand(t *testing.T) {
	c := NewRunKubeletCommand().
		SetContainerRuntime("containerd").
		SetKubeletImage("k8s.gcr.io/hyperkube:v1.21.1").
		SetPauseImage("k8s.gcr.io/pause:3.9").
		SetKubeConfigPath("/etc/kubernetes/kubelet.conf").
		SetExtraVolumes([]string{"/var/lib/kubelet/pki:/var/lib/kubelet/pki"}).
		SetExtraKubeletArgs([]string{"--root-dir=/data/root"}).
		SetK8sVersion("v1.23.17").
		SetRootDirPath("/data/root").
		SetHostIP("1")

	err := c.ExportKubeletScript(true)
	if err != nil {
		return
	}

	//cmd, args, err := c.Command()
	//if err != nil {
	//	t.Fatal(err)
	//}
	//fmt.Println(cmd)
	//fmt.Println(args)
}
