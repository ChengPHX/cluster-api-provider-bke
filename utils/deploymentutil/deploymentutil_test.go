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
	apps "k8s.io/api/apps/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	v12 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	intstrutil "k8s.io/apimachinery/pkg/util/intstr"

	"gopkg.openfuyao.cn/cluster-api-provider-bke/testutils"
)

var initUid = types.UID("a5ab267f-c20c-41b1-8fb6-dc7153dd0991")
var initDeployment = apps.Deployment{}
var initRs = []*apps.ReplicaSet{}

func init() {
	initDeployment = apps.Deployment{
		ObjectMeta: v12.ObjectMeta{
			Namespace: "kube-system",
			Name:      "test",
			Labels:    nil,
		},
	}
	initRs = []*apps.ReplicaSet{
		{
			ObjectMeta: v12.ObjectMeta{
				UID: initUid,
			},
		},
	}
}

func TestDeploymentutilListReplicaSets(t *testing.T) {

	t.Run("ListReplicaSets", func(t *testing.T) {
		rlfun := func(string, metav1.ListOptions) ([]*apps.ReplicaSet, error) {
			return nil, errors.New("error")
		}

		ListReplicaSets(&initDeployment, rlfun)

		rlfun = func(string, metav1.ListOptions) ([]*apps.ReplicaSet, error) {
			return initRs, nil
		}
		initDeployment = apps.Deployment{
			ObjectMeta: v12.ObjectMeta{
				Namespace: "kube-system",
				Name:      "test",
				Labels:    map[string]string{},
				UID:       initUid,
			},
		}
		ListReplicaSets(&initDeployment, rlfun)
	})
}
func TestDeploymentutilFindNewReplicaSet(t *testing.T) {

	t.Run("FindNewReplicaSet", func(t *testing.T) {
		FindNewReplicaSet(&initDeployment, initRs)
	})

	appClient := testutils.TestGetClientGoFakeClient(nil).AppsV1()
	t.Run("GetNewReplicaSet", func(t *testing.T) {
		GetNewReplicaSet(&initDeployment, appClient)
	})

	t.Run("IsRollingUpdate", func(t *testing.T) {
		IsRollingUpdate(&initDeployment)
	})

	t.Run("MaxUnavailable", func(t *testing.T) {
		replicas := int32(1)
		maxSurge := intstrutil.FromInt32(0)
		maxUnavailable := intstrutil.FromInt32(0)
		initDeployment.Spec = apps.DeploymentSpec{
			Replicas: &replicas,
			Strategy: apps.DeploymentStrategy{
				Type: apps.RollingUpdateDeploymentStrategyType,
				RollingUpdate: &apps.RollingUpdateDeployment{
					MaxSurge:       &maxSurge,
					MaxUnavailable: &maxUnavailable,
				},
			},
		}
		MaxUnavailable(initDeployment)
	})
}
func TestDeploymentutil(t *testing.T) {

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
					UID:       initUid,
				},
			},
		}
		rs.Len()
		i := 0
		j := 2
		rs.Swap(i, j)
		rs.Less(i, j)
	})
}
