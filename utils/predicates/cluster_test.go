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

	clusterv1 "sigs.k8s.io/cluster-api/api/v1beta1"
	"sigs.k8s.io/controller-runtime/pkg/event"
)

func TestPredicatesCluser(t *testing.T) {
	t.Run("predicates_cluster", func(t *testing.T) {
		var nilCluster *clusterv1.Cluster

		cp := ClusterUnPause()
		cp.CreateFunc(event.CreateEvent{
			Object: &clusterv1.Cluster{
				Spec: clusterv1.ClusterSpec{
					Paused: false,
				},
			},
		})
		cp.CreateFunc(event.CreateEvent{
			Object: &clusterv1.Cluster{
				Spec: clusterv1.ClusterSpec{
					Paused: true,
				},
			},
		})
		cp.CreateFunc(event.CreateEvent{
			Object: nilCluster,
		})

		cp.UpdateFunc(event.UpdateEvent{
			ObjectNew: &clusterv1.Cluster{
				Spec: clusterv1.ClusterSpec{
					Paused: false,
				},
			},
		})
		cp.UpdateFunc(event.UpdateEvent{
			ObjectNew: &clusterv1.Cluster{
				Spec: clusterv1.ClusterSpec{
					Paused: true,
				},
			},
		})
		cp.UpdateFunc(event.UpdateEvent{
			ObjectNew: nilCluster,
		})
		cp.DeleteFunc(event.DeleteEvent{})
		cp.GenericFunc(event.GenericEvent{})
	})
}
