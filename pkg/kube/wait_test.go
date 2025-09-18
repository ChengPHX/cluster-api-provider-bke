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
	"context"
	"testing"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	apiextv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	apiextv1beta1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1beta1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/util/intstr"
)

var initWaitBkecluster = &unstructured.Unstructured{
	Object: map[string]interface{}{
		"apiVersion": "bke.bocloud.com/v1beta1",
		"kind":       "BKECluster",
		"metadata": map[string]interface{}{
			"name":      "bkecluster-1",
			"namespace": "default",
		},
	},
}

func TestWait(t *testing.T) {

	t.Run("Wait", func(t *testing.T) {

		cck := newWaiterFromUnstructured(initWaitBkecluster)

		checker := newCheckerFromKubeClient(initClient)

		if _, err := checker.isReady(context.Background(), cck); err != nil {
			t.Log(err)
		}
		if _, err := checker.paasReady(context.Background(), initWaitBkecluster); err != nil {
			t.Log(err)
		}
		if _, err := checker.podsReadyForObject(context.Background(),
			initWaitBkecluster.GetNamespace(), initWaitBkecluster); err != nil {
			t.Log(err)
		}
		if _, err := checker.podsforObject(context.Background(),
			initWaitBkecluster.GetNamespace(), initWaitBkecluster); err != nil {
			t.Log(err)
		}
	})
}

func TestWait1(t *testing.T) {

	t.Run("Wait1", func(t *testing.T) {

		cck := newWaiterFromUnstructured(initWaitBkecluster)
		checker := newCheckerFromKubeClient(initClient)

		pod := initPod[0]
		checker.isPodReady(&pod)

		replicas := int32(0)
		maxSurge := intstr.IntOrString{Type: 1, IntVal: 1}
		deployment := &appsv1.Deployment{
			Spec: appsv1.DeploymentSpec{
				Replicas: &replicas,
				Strategy: appsv1.DeploymentStrategy{
					RollingUpdate: &appsv1.RollingUpdateDeployment{MaxSurge: &maxSurge, MaxUnavailable: &maxSurge},
				},
			},
			Status: appsv1.DeploymentStatus{AvailableReplicas: 0},
		}
		rs := &appsv1.ReplicaSet{
			Spec: appsv1.ReplicaSetSpec{Replicas: &replicas},
		}

		checker.deploymentReady(rs, deployment)
		checker.volumeReady(&corev1.PersistentVolumeClaim{})
		checker.serviceReady(&corev1.Service{})
		checker.daemonSetReady(&appsv1.DaemonSet{})
		checker.crdBetaReady(apiextv1beta1.CustomResourceDefinition{})
		checker.crdReady(apiextv1.CustomResourceDefinition{})
		checker.statefulSetReady(&appsv1.StatefulSet{})
		cck.setPoller(&Task{})
		cck.setChecker(initClient)
	})
}
