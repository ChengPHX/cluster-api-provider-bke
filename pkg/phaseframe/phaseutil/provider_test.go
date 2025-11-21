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

package phaseutil

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/utils/pointer"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
)

func TestGetDeploymentImage(t *testing.T) {
	scheme := runtime.NewScheme()
	_ = appsv1.AddToScheme(scheme)

	tests := []struct {
		name       string
		deployment *appsv1.Deployment
		target     DeploymentTarget
		want       string
		wantErr    bool
	}{
		{
			name: "成功获取镜像",
			deployment: &appsv1.Deployment{
				ObjectMeta: metav1.ObjectMeta{Name: "test-deploy", Namespace: "test-ns"},
				Spec: appsv1.DeploymentSpec{
					Template: corev1.PodTemplateSpec{
						Spec: corev1.PodSpec{
							Containers: []corev1.Container{
								{Name: "manager", Image: "test/image:v1.0.0"},
							},
						},
					},
				},
			},
			target: DeploymentTarget{
				Namespace: "test-ns",
				Name:      "test-deploy",
				Container: "manager",
			},
			want:    "test/image:v1.0.0",
			wantErr: false,
		},
		{
			name: "容器不存在",
			deployment: &appsv1.Deployment{
				ObjectMeta: metav1.ObjectMeta{Name: "test-deploy", Namespace: "test-ns"},
				Spec: appsv1.DeploymentSpec{
					Template: corev1.PodTemplateSpec{
						Spec: corev1.PodSpec{
							Containers: []corev1.Container{
								{Name: "other", Image: "test/image:v1.0.0"},
							},
						},
					},
				},
			},
			target: DeploymentTarget{
				Namespace: "test-ns",
				Name:      "test-deploy",
				Container: "manager",
			},
			wantErr: true,
		},
		{
			name:       "Deployment不存在",
			deployment: nil,
			target: DeploymentTarget{
				Namespace: "test-ns",
				Name:      "not-exist",
				Container: "manager",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			objs := []client.Object{}
			if tt.deployment != nil {
				objs = append(objs, tt.deployment)
			}

			fakeClient := fake.NewClientBuilder().
				WithScheme(scheme).
				WithObjects(objs...).
				Build()

			got, err := GetDeploymentImage(context.Background(), fakeClient, tt.target)
			if tt.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
				assert.Equal(t, tt.want, got)
			}
		})
	}
}

func TestPatchDeploymentImage(t *testing.T) {
	scheme := runtime.NewScheme()
	_ = appsv1.AddToScheme(scheme)

	tests := []struct {
		name       string
		deployment *appsv1.Deployment
		target     DeploymentTarget
		newImage   string
		wantErr    bool
	}{
		{
			name: "成功更新镜像",
			deployment: &appsv1.Deployment{
				ObjectMeta: metav1.ObjectMeta{Name: "test-deploy", Namespace: "test-ns"},
				Spec: appsv1.DeploymentSpec{
					Replicas: pointer.Int32(1),
					Template: corev1.PodTemplateSpec{
						Spec: corev1.PodSpec{
							Containers: []corev1.Container{
								{Name: "manager", Image: "test/image:v1.0.0"},
							},
						},
					},
				},
			},
			target: DeploymentTarget{
				Namespace: "test-ns",
				Name:      "test-deploy",
				Container: "manager",
			},
			newImage: "test/image:v2.0.0",
			wantErr:  false,
		},
		{
			name: "容器不存在",
			deployment: &appsv1.Deployment{
				ObjectMeta: metav1.ObjectMeta{Name: "test-deploy", Namespace: "test-ns"},
				Spec: appsv1.DeploymentSpec{
					Template: corev1.PodTemplateSpec{
						Spec: corev1.PodSpec{
							Containers: []corev1.Container{
								{Name: "other", Image: "test/image:v1.0.0"},
							},
						},
					},
				},
			},
			target: DeploymentTarget{
				Namespace: "test-ns",
				Name:      "test-deploy",
				Container: "manager",
			},
			newImage: "test/image:v2.0.0",
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fakeClient := fake.NewClientBuilder().
				WithScheme(scheme).
				WithObjects(tt.deployment).
				Build()

			err := PatchDeploymentImage(context.Background(), fakeClient, tt.target, tt.newImage)
			if tt.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)

				// 验证镜像已更新
				var deploy appsv1.Deployment
				_ = fakeClient.Get(context.Background(), client.ObjectKey{
					Namespace: tt.target.Namespace,
					Name:      tt.target.Name,
				}, &deploy)

				found := false
				for _, c := range deploy.Spec.Template.Spec.Containers {
					if c.Name == tt.target.Container {
						assert.Equal(t, tt.newImage, c.Image)
						found = true
					}
				}
				assert.True(t, found, "容器未找到")

				// 验证注解已添加
				assert.NotEmpty(t, deploy.Spec.Template.Annotations["bke.openfuyao.cn/restartedAt"])
			}
		})
	}
}

func TestPodHasImage(t *testing.T) {
	tests := []struct {
		name  string
		pod   corev1.Pod
		image string
		want  bool
	}{
		{
			name: "Pod包含指定镜像",
			pod: corev1.Pod{
				Spec: corev1.PodSpec{
					Containers: []corev1.Container{
						{Image: "test/image:v1.0.0"},
					},
				},
			},
			image: "test/image:v1.0.0",
			want:  true,
		},
		{
			name: "Pod不包含指定镜像",
			pod: corev1.Pod{
				Spec: corev1.PodSpec{
					Containers: []corev1.Container{
						{Image: "test/image:v1.0.0"},
					},
				},
			},
			image: "test/image:v2.0.0",
			want:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := podHasImage(tt.pod, tt.image)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestPodIsReady(t *testing.T) {
	tests := []struct {
		name string
		pod  corev1.Pod
		want bool
	}{
		{
			name: "Pod就绪",
			pod: corev1.Pod{
				Status: corev1.PodStatus{
					Conditions: []corev1.PodCondition{
						{Type: corev1.PodReady, Status: corev1.ConditionTrue},
					},
				},
			},
			want: true,
		},
		{
			name: "Pod未就绪",
			pod: corev1.Pod{
				Status: corev1.PodStatus{
					Conditions: []corev1.PodCondition{
						{Type: corev1.PodReady, Status: corev1.ConditionFalse},
					},
				},
			},
			want: false,
		},
		{
			name: "Pod无Ready条件",
			pod: corev1.Pod{
				Status: corev1.PodStatus{
					Conditions: []corev1.PodCondition{},
				},
			},
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := podIsReady(tt.pod)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestWaitDeploymentReady_ContextCanceled(t *testing.T) {
	scheme := runtime.NewScheme()
	_ = appsv1.AddToScheme(scheme)
	_ = corev1.AddToScheme(scheme)

	deploy := &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{Name: "test-deploy", Namespace: "test-ns"},
		Spec: appsv1.DeploymentSpec{
			Replicas: pointer.Int32(1),
			Selector: &metav1.LabelSelector{
				MatchLabels: map[string]string{"app": "test"},
			},
			Template: corev1.PodTemplateSpec{
				Spec: corev1.PodSpec{
					Containers: []corev1.Container{
						{Name: "manager", Image: "test/image:v1.0.0"},
					},
				},
			},
		},
		Status: appsv1.DeploymentStatus{
			Replicas:          0, // 未就绪
			UpdatedReplicas:   0,
			AvailableReplicas: 0,
		},
	}

	fakeClient := fake.NewClientBuilder().
		WithScheme(scheme).
		WithObjects(deploy).
		Build()

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // 立即取消

	target := DeploymentTarget{
		Namespace: "test-ns",
		Name:      "test-deploy",
		Container: "manager",
	}

	err := WaitDeploymentReady(ctx, fakeClient, target, "test/image:v1.0.0", 1*time.Second)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "context canceled")
}
