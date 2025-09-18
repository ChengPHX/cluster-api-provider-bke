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
package phaseutil

import (
	"fmt"
	"context"
	"testing"

	v1 "k8s.io/api/core/v1"
	v12 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"gopkg.openfuyao.cn/cluster-api-provider-bke/api/v1beta1"
	"gopkg.openfuyao.cn/cluster-api-provider-bke/utils/log"
)

func TestUpgrade(t *testing.T) {

	t.Run("Write", func(t *testing.T) {

		wt := writer{
			logFunc: func(reason, msg string, args ...interface{}) {
				fmt.Println("")
			},
		}
		wt.Write([]byte("this is test"))
	})

	t.Run("NewDrainer", func(t *testing.T) {
		tlog := log.Named("BkeCluster").With("ut", initBkeCluster.Name, "consts", "consts")
		tLog := v1beta1.NewBKELogger(tlog, initMgr.GetEventRecorderFor("bke-cluster"), initBkeCluster)
		pod := v1.Pod{
			ObjectMeta: v12.ObjectMeta{Name: initCluster.Name, Namespace: initCluster.Namespace},
		}
		NewDrainer(context.Background(), nil, nil, true, tLog).OnPodDeletedOrEvicted(&pod, false)
		NewDrainer(context.Background(), nil, nil, false, tLog).OnPodDeletedOrEvicted(&pod, true)
	})
}
