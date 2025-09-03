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

	"sigs.k8s.io/controller-runtime/pkg/event"

	bkev1beta1 "gopkg.openfuyao.cn/cluster-api-provider-bke/api/v1beta1"
)

func TestPredicatesBkeCluster(t *testing.T) {

	bkecluster := &bkev1beta1.BKECluster{}

	t.Run("predicates_bkecluster", func(t *testing.T) {
		ar := BKEAgentReady()
		ar.CreateFunc(event.CreateEvent{})
		ar.UpdateFunc(event.UpdateEvent{
			ObjectNew: bkecluster,
		})
		ar.DeleteFunc(event.DeleteEvent{})
		ar.GenericFunc(event.GenericEvent{})

		cu := BKEClusterUnPause()
		cu.CreateFunc(event.CreateEvent{
			Object: bkecluster,
		})
		cu.UpdateFunc(event.UpdateEvent{
			ObjectNew: bkecluster,
		})
		cu.DeleteFunc(event.DeleteEvent{})
		cu.GenericFunc(event.GenericEvent{})

		csc := BKEClusterSpecChange()
		csc.CreateFunc(event.CreateEvent{
			Object: bkecluster,
		})
		csc.UpdateFunc(event.UpdateEvent{
			ObjectNew: bkecluster,
			ObjectOld: bkecluster,
		})

		cac := BKEClusterAnnotationsChange()
		cac.UpdateFunc(event.UpdateEvent{
			ObjectNew: bkecluster,
			ObjectOld: bkecluster,
		})

		_, err := getCurrentBkeClusterPatches(bkecluster, bkecluster)
		if err != nil {
			t.Error(err)
		}
	})
}
