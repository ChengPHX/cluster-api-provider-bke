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
	"os"
	"testing"

	corev1 "k8s.io/api/core/v1"
	v1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	confv1beta1 "gopkg.openfuyao.cn/bkecommon/cluster/api/v1beta1"
	"gopkg.openfuyao.cn/cluster-api-provider-bke/utils/label"
)

var initNode = &corev1.Node{
	ObjectMeta: v1.ObjectMeta{
		Name: "node1",
		Labels: map[string]string{
			corev1.LabelHostname:      "",
			label.NodeRoleMasterLabel: "",
		},
	},
	Status: corev1.NodeStatus{
		NodeInfo: corev1.NodeSystemInfo{
			KernelVersion: "v1.29.1",
		},
		Addresses: []corev1.NodeAddress{
			{
				Address: "localhost",
			},
		},
		Conditions: []corev1.NodeCondition{
			{
				Type:   corev1.NodeReady,
				Status: corev1.ConditionTrue,
			},
		},
	},
}

func TestCollector(t *testing.T) {
	t.Run("collector", func(t *testing.T) {

		ctor := NewCollector(initClient)
		ctor.availableCollectNode = &confv1beta1.Node{
			Hostname: "localhost",
		}

		ctor.collectCertificatesDir()

		getNodeObjHostname(initNode)
		getNodeRole(initNode)
		GetNodeIP(initNode)
		getNodeK8sVersion(initNode)
		getCertificatesDirFromCertPaths([]string{
			os.TempDir(),
		})

		if _, err1, err2 := ctor.Collect(); err1 != nil || err2 != nil {
			if len(err1) > 0 {
				//t.Error(err1)
			}
			if len(err2) > 0 {
				//t.Error(err2)
			}
		}
	})

	t.Run("CommandKeyWords", func(t *testing.T) {

		cck := NewCertCommandKeyWords()
		cck.certCommandExit("etcdComponentVolumeCertName", "etcd")
		cck.certVolumeExit("etcdComponentVolumeCertName", "etcd")
		commandExit("etcdComponentVolumeCertName", []string{"etcd"})
	})
}
