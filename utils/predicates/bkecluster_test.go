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
package predicates

import (
	"testing"
	"time"

	"gopkg.openfuyao.cn/bkecommon/cluster/api/v1beta1"
	v1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/event"

	bkev1beta1 "gopkg.openfuyao.cn/cluster-api-provider-bke/api/v1beta1"
	"gopkg.openfuyao.cn/cluster-api-provider-bke/utils/annotation"
	"gopkg.openfuyao.cn/cluster-api-provider-bke/utils/config"
)

var initGenerationNum = int64(1111)
var initBkecluster = &bkev1beta1.BKECluster{
	ObjectMeta: v1.ObjectMeta{
		Generation:        initGenerationNum,
		Annotations:       map[string]string{},
		Labels:            map[string]string{},
		ResourceVersion:   "weraasdfaqweradg",
		DeletionTimestamp: &v1.Time{time.Now()},
	},
}
var initBkeMachine = &bkev1beta1.BKEMachine{}

func TestPredicatesBkeCluster1(t *testing.T) {
	t.Run("BKEAgentReady", func(t *testing.T) {
		ar := BKEAgentReady()
		ar.CreateFunc(event.CreateEvent{})
		ar.DeleteFunc(event.DeleteEvent{})
		ar.GenericFunc(event.GenericEvent{})

		ar.UpdateFunc(event.UpdateEvent{
			ObjectNew: initBkecluster,
		})

		var nilBkeCluster *bkev1beta1.BKECluster
		ar.UpdateFunc(event.UpdateEvent{
			ObjectNew: nilBkeCluster,
		})
	})
}

func TestPredicatesBkeCluster2(t *testing.T) {
	t.Run("BKEClusterUnPause", func(t *testing.T) {

		cu := BKEClusterUnPause()
		cu.DeleteFunc(event.DeleteEvent{})
		cu.GenericFunc(event.GenericEvent{})

		cu.CreateFunc(event.CreateEvent{
			Object: initBkecluster,
		})
		cu.UpdateFunc(event.UpdateEvent{
			ObjectNew: initBkecluster,
		})
		cu.CreateFunc(event.CreateEvent{
			Object: nil,
		})
		cu.UpdateFunc(event.UpdateEvent{
			ObjectNew: nil,
		})
	})
}

func TestPredicatesBkeCluster3(t *testing.T) {
	t.Run("BKEClusterSpecChange", func(t *testing.T) {
		csc := BKEClusterSpecChange()
		csc.CreateFunc(event.CreateEvent{
			Object: nil,
		})

		csc.CreateFunc(event.CreateEvent{
			Object: initBkecluster,
		})
		csc.UpdateFunc(event.UpdateEvent{
			ObjectNew: initBkecluster,
			ObjectOld: initBkeMachine,
		})
		csc.UpdateFunc(event.UpdateEvent{
			ObjectNew: initBkeMachine,
			ObjectOld: initBkecluster,
		})

		csc.UpdateFunc(event.UpdateEvent{
			ObjectNew: initBkecluster,
			ObjectOld: initBkecluster,
		})

		oldBkecluster := initBkecluster.DeepCopy()
		oldBkecluster.SetGeneration(int64(3)) // 3状态值
		oldBkecluster.Spec.Pause = true
		csc.UpdateFunc(event.UpdateEvent{
			ObjectNew: initBkecluster,
			ObjectOld: oldBkecluster,
		})

		oldBkecluster.DeletionTimestamp = nil
		initBkecluster.DeletionTimestamp = nil
		csc.UpdateFunc(event.UpdateEvent{
			ObjectNew: initBkecluster,
			ObjectOld: oldBkecluster,
		})

		oldBkecluster.Spec.Pause = false
		config.EnableInternalUpdate = true
		csc.UpdateFunc(event.UpdateEvent{
			ObjectNew: initBkecluster,
			ObjectOld: oldBkecluster,
		})
	})
}
func TestPredicatesBkeCluster5(t *testing.T) {
	t.Run("BKEClusterSpecChange1", func(t *testing.T) {
		csc := BKEClusterSpecChange()

		oldBkecluster := initBkecluster.DeepCopy()
		oldBkecluster.SetGeneration(int64(3)) // 3状态值
		oldBkecluster.DeletionTimestamp = nil
		oldBkecluster.Spec.Pause = false

		newBkeCluster := initBkecluster.DeepCopy()
		newBkeCluster.Status.Conditions = v1beta1.ClusterConditions{
			{Type: bkev1beta1.InternalSpecChangeCondition},
		}
		csc.UpdateFunc(event.UpdateEvent{
			ObjectNew: newBkeCluster,
			ObjectOld: oldBkecluster,
		})

		newBkeCluster.Status.ClusterHealthState = bkev1beta1.Deploying
		newBkeCluster.Status.Conditions[0].Type = bkev1beta1.TypeOfManagementClusterGuessCondition
		csc.UpdateFunc(event.UpdateEvent{
			ObjectNew: newBkeCluster,
			ObjectOld: oldBkecluster,
		})

		newBkeCluster.Status.ClusterHealthState = bkev1beta1.DeployFailed
		csc.UpdateFunc(event.UpdateEvent{
			ObjectNew: newBkeCluster,
			ObjectOld: oldBkecluster,
		})

		csc.UpdateFunc(event.UpdateEvent{
			ObjectNew: nil,
			ObjectOld: oldBkecluster,
		})
		csc.UpdateFunc(event.UpdateEvent{
			ObjectNew: newBkeCluster,
			ObjectOld: nil,
		})
	})
}

func TestPredicatesBkeCluster4(t *testing.T) {
	t.Run("BKEClusterAnnotationsChange", func(t *testing.T) {
		cac := BKEClusterAnnotationsChange()

		cac.UpdateFunc(event.UpdateEvent{
			ObjectNew: nil,
			ObjectOld: initBkecluster,
		})

		cac.UpdateFunc(event.UpdateEvent{
			ObjectNew: initBkecluster,
			ObjectOld: nil,
		})
		cac.UpdateFunc(event.UpdateEvent{
			ObjectNew: initBkecluster,
			ObjectOld: initBkecluster,
		})

		newBke := initBkecluster.DeepCopy()
		oldBke := initBkecluster.DeepCopy()
		newBke.SetAnnotations(map[string]string{
			annotation.AppointmentDeletedNodesAnnotationKey: "",
		})
		cac.UpdateFunc(event.UpdateEvent{
			ObjectNew: newBke,
			ObjectOld: oldBke,
		})
	})
}

func TestPredicatesBkeCluster(t *testing.T) {
	t.Run("getCurrentBkeClusterPatches", func(t *testing.T) {

		if _, err := getCurrentBkeClusterPatches(initBkecluster, initBkecluster); err != nil {
			t.Log(err)
		}
	})
}
