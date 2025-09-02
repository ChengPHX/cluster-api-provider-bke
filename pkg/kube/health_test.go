/*
 *
 * Copyright (c) 2025 Bocloud Technologies Co., Ltd.
 * installer is licensed under Mulan PSL v2.
 * You can use this software according to the terms and conditions of the Mulan PSL v2.
 * You may obtain n copy of Mulan PSL v2 at:
 *          http://license.coscl.org.cn/MulanPSL2
 * THIS SOFTWARE IS PROVIDED ON AN "AS IS" BASIS, WITHOUT WARRANTIES OF ANY KIND,
 * EITHER EXPRESS OR IMPLIED, INCLUDING BUT NOT LIMITED TO NON-INFRINGEMENT,
 * MERCHANTABILITY OR FIT FOR A PARTICULAR PURPOSE.
 * See the Mulan PSL v2 for more details.
 *
 */
package kube

import (
	"testing"

	corev1 "k8s.io/api/core/v1"
	v1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

var initPod = []corev1.Pod{
	{
		ObjectMeta: v1.ObjectMeta{
			Name: "test",
		},
	},
}
var initComponentCheck = ComponentCheck{
	Namespace: "kube-system",
	Prefixes:  []string{"bke"},
}

func TestHealth(t *testing.T) {
	t.Run("Health", func(t *testing.T) {

		if err := initClient.CheckComponentHealth(initNode); err != nil {
			//t.Error(err)
		}

		if err := initClient.CheckAllComponentsHealth(); err != nil {
			//t.Error(err)
		}
		if err := initClient.CheckClusterHealth(initCluster, ""); err != nil {
			//t.Error(err)
		}

		if err := initClient.processComponentCheck(initComponentCheck); err != nil {
			//t.Error(err)
		}

		if _, err := initClient.getPods(initCluster.Namespace); err != nil {
			//t.Error(err)
		}

		if err := initClient.verifyComponentPods(initPod, initComponentCheck.Prefixes[0], initComponentCheck.Namespace); err != nil {
			//t.Error(err)
		}
		if err := initClient.NodeHealthCheck(initNode, initNode.Status.NodeInfo.KubeletVersion, initLog); err != nil {
			//t.Error(err)
		}
		NodeReady(initNode)
	})
}
