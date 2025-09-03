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

package clusterutil

import (
	"context"
	"os"
	"testing"

	bkenode "gopkg.openfuyao.cn/bkecommon/cluster/node"

	"gopkg.openfuyao.cn/cluster-api-provider-bke/testutils"

	confv1beta1 "gopkg.openfuyao.cn/bkecommon/cluster/api/v1beta1"
)

func TestClusterutil(t *testing.T) {
	hostName, err := os.Hostname()
	if err != nil {
		t.Log(err)
	}
	t.Run("AvailableLoadBalancerEndPoint", func(t *testing.T) {
		endPoint := confv1beta1.APIEndpoint{
			Host: hostName,
			Port: int32(123),
		}
		nodes := bkenode.Nodes{}

		AvailableLoadBalancerEndPoint(endPoint, nodes)
	})

	t.Run("GetIngressConfig", func(t *testing.T) {
		addons := []confv1beta1.Product{
			{
				Name: "beyondELB",
				Param: map[string]string{
					"lbVIP":   hostName,
					"lbNodes": hostName,
				},
			},
		}

		GetIngressConfig(addons)
	})

	t.Run("GetBKEConfigCMData", func(t *testing.T) {
		c, _ := testutils.TestGetRuntimeFakeClient(nil)
		GetBKEConfigCMData(context.Background(), c)
	})
}
