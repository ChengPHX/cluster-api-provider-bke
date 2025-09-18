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
	"time"

	"github.com/pkg/errors"
	apps "k8s.io/api/apps/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	v12 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/selection"
	"k8s.io/apimachinery/pkg/types"
	intstrutil "k8s.io/apimachinery/pkg/util/intstr"

	"gopkg.openfuyao.cn/cluster-api-provider-bke/testutils"
)

var initUid = types.UID("a5ab267f-c20c-41b1-8fb6-dc7153dd0991")
var initDeployment = apps.Deployment{
	ObjectMeta: v12.ObjectMeta{
		Namespace: "kube-system",
		Name:      "test",
		Labels:    nil,
		UID:       initUid,
	},
}
var isController = true
var initRs = &apps.ReplicaSet{
	ObjectMeta: v12.ObjectMeta{
		Namespace:       "kube-system",
		Name:            "test",
		OwnerReferences: []v12.OwnerReference{{UID: initUid, Controller: &isController}},
	},
}
var initRss = []*apps.ReplicaSet{initRs}

func TestDeploymentutilListReplicaSets(t *testing.T) {
	t.Run("ListReplicaSets", func(t *testing.T) {
		rlfun := func(string, metav1.ListOptions) ([]*apps.ReplicaSet, error) {
			return nil, errors.New("error")
		}
		newDeployment := initDeployment.DeepCopy()
		if _, err := ListReplicaSets(newDeployment, rlfun); err != nil {
			t.Log(err)
		}

		rlfun = func(string, metav1.ListOptions) ([]*apps.ReplicaSet, error) { return initRss, nil }
		if _, err := ListReplicaSets(newDeployment, rlfun); err != nil {
			t.Log(err)
		}

		newDeployment.Spec.Selector = &metav1.LabelSelector{
			MatchLabels: map[string]string{"app": "app"},
			MatchExpressions: []v12.LabelSelectorRequirement{{Key: "app",
				Operator: v12.LabelSelectorOperator(selection.In), Values: []string{"app"},
			}},
		}
		if _, err := ListReplicaSets(newDeployment, rlfun); err != nil {
			t.Log(err)
		}
	})
}
func TestDeploymentutilFindNewReplicaSet(t *testing.T) {
	t.Run("FindNewReplicaSet", func(t *testing.T) {
		FindNewReplicaSet(&initDeployment, initRss)
	})

	client, _, tServer := testutils.TestGetClientGoFakeClient(map[string]interface{}{
		"/apis/apps/v1/namespaces/kube-system/replicasets": apps.ReplicaSetList{Items: []apps.ReplicaSet{*initRs}},
	})
	defer tServer.Close()
	appClient := client.AppsV1()

	t.Run("GetNewReplicaSet", func(t *testing.T) {

		newDeployment := initDeployment.DeepCopy()
		GetNewReplicaSet(newDeployment, appClient)

		newDeployment.Spec.Selector = &metav1.LabelSelector{
			MatchExpressions: []v12.LabelSelectorRequirement{
				{Key: "asdf", Operator: v12.LabelSelectorOperator(selection.In)},
			},
		}
		GetNewReplicaSet(newDeployment, appClient)
	})

	t.Run("RsListFromClient", func(t *testing.T) {
		RsListFromClient(appClient)("kube-system", metav1.ListOptions{})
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

		replicas = int32(0)
		initDeployment.Spec.Replicas = &replicas
		MaxUnavailable(initDeployment)

		replicas = int32(1)
		maxUnavailable = intstrutil.FromInt32(2) // 32位最大不可用数2
		maxSurge = intstrutil.FromInt32(2)       // 32位滚动升级超过副本最大数
		initDeployment.Spec.Replicas = &replicas
		initDeployment.Spec.Strategy.RollingUpdate.MaxUnavailable = &maxUnavailable
		initDeployment.Spec.Strategy.RollingUpdate.MaxSurge = &maxSurge
		MaxUnavailable(initDeployment)
	})
}
func TestDeploymentutil(t *testing.T) {
	t.Run("ReplicaSetsByCreationTimestamp", func(t *testing.T) {
		uid1 := types.UID("8a302e31-19ab-48ef-852f-58553cb0e698")
		uid2 := types.UID("a2a05dea-3248-4509-8eb7-707d6d5a04fe")
		nowTime := v12.Time{Time: time.Now()}
		rs := ReplicaSetsByCreationTimestamp{
			{
				ObjectMeta: v12.ObjectMeta{
					CreationTimestamp: nowTime,
					Name:              "rs1",
					Namespace:         "kube-system",
					UID:               uid1,
				},
			},
			{
				ObjectMeta: v12.ObjectMeta{
					CreationTimestamp: nowTime,
					Name:              "rs2",
					Namespace:         "kube-system",
					UID:               uid2,
				},
			},
			{
				ObjectMeta: v12.ObjectMeta{
					CreationTimestamp: nowTime,
					Name:              "rs3",
					Namespace:         "kube-system",
					UID:               initUid,
				},
			},
		}
		rs.Len()
		i := 0
		j := 2
		rs.Swap(i, j)
		rs.Less(i, j)

		nowTime = v12.Time{Time: time.Now()}
		rs[j].CreationTimestamp = nowTime
		rs.Less(i, j)
	})
}

func TestDeploymentutilResolveFenceposts(t *testing.T) {
	t.Run("ResolveFenceposts", func(t *testing.T) {
		desired := int32(1)
		maxSurge := intstrutil.IntOrString{Type: 1, StrVal: "asdf"}
		maxUnavailable := intstrutil.IntOrString{Type: 1, StrVal: "asdf"}

		ResolveFenceposts(&maxSurge, &maxUnavailable, desired)

		maxSurge.StrVal = "0"
		ResolveFenceposts(&maxSurge, &maxUnavailable, desired)

		maxUnavailable.StrVal = "0"
		ResolveFenceposts(&maxSurge, &maxUnavailable, desired)
	})
}
