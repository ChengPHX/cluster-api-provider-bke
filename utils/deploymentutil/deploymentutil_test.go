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
package deploymentutil

import (
	"testing"

	"github.com/pkg/errors"
	"gopkg.openfuyao.cn/bkeagent/testutils"
	apps "k8s.io/api/apps/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	v12 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	intstrutil "k8s.io/apimachinery/pkg/util/intstr"
)

func TestDeploymentutil(t *testing.T) {
	uid := types.UID("a5ab267f-c20c-41b1-8fb6-dc7153dd0991")

	rlfun := func(string, metav1.ListOptions) ([]*apps.ReplicaSet, error) {
		return nil, errors.New("error")
	}
	deployment := apps.Deployment{
		ObjectMeta: v12.ObjectMeta{
			Namespace: "kube-system",
			Name:      "test",
			Labels:    nil,
		},
	}
	rs := []*apps.ReplicaSet{
		{
			ObjectMeta: v12.ObjectMeta{
				UID: uid,
			},
		},
	}
	t.Run("ListReplicaSets", func(t *testing.T) {
		ListReplicaSets(&deployment, rlfun)

		rlfun = func(string, metav1.ListOptions) ([]*apps.ReplicaSet, error) {
			return rs, nil
		}
		deployment = apps.Deployment{
			ObjectMeta: v12.ObjectMeta{
				Namespace: "kube-system",
				Name:      "test",
				Labels:    map[string]string{},
				UID:       uid,
			},
		}
		ListReplicaSets(&deployment, rlfun)
	})

	t.Run("FindNewReplicaSet", func(t *testing.T) {
		FindNewReplicaSet(&deployment, rs)
	})

	appClient := testutils.TestGetClientGoFakeClient().AppsV1()
	t.Run("GetNewReplicaSet", func(t *testing.T) {
		GetNewReplicaSet(&deployment, appClient)
	})

	t.Run("IsRollingUpdate", func(t *testing.T) {
		IsRollingUpdate(&deployment)
	})

	t.Run("MaxUnavailable", func(t *testing.T) {
		replicas := int32(1)
		maxSurge := intstrutil.FromInt32(0)
		maxUnavailable := intstrutil.FromInt32(0)
		deployment.Spec = apps.DeploymentSpec{
			Replicas: &replicas,
			Strategy: apps.DeploymentStrategy{
				Type: apps.RollingUpdateDeploymentStrategyType,
				RollingUpdate: &apps.RollingUpdateDeployment{
					MaxSurge:       &maxSurge,
					MaxUnavailable: &maxUnavailable,
				},
			},
		}
		MaxUnavailable(deployment)
	})

	t.Run("ReplicaSetsByCreationTimestamp", func(t *testing.T) {

		uid1 := types.UID("8a302e31-19ab-48ef-852f-58553cb0e698")
		uid2 := types.UID("a2a05dea-3248-4509-8eb7-707d6d5a04fe")
		rs := ReplicaSetsByCreationTimestamp{
			{
				ObjectMeta: v12.ObjectMeta{
					Name:      "rs1",
					Namespace: "kube-system",
					UID:       uid1,
				},
			},
			{
				ObjectMeta: v12.ObjectMeta{
					Name:      "rs2",
					Namespace: "kube-system",
					UID:       uid2,
				},
			},
			{
				ObjectMeta: v12.ObjectMeta{
					Name:      "rs3",
					Namespace: "kube-system",
					UID:       uid,
				},
			},
		}
		rs.Len()
		rs.Swap(0, 2)
		rs.Less(0, 2)
	})
}
