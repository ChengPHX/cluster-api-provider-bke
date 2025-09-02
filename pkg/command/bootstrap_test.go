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
package command

import (
	"testing"

	"gopkg.openfuyao.cn/bkeagent/api/v1beta1"
	confv1beta1 "gopkg.openfuyao.cn/bkecommon/cluster/api/v1beta1"

	bkev1beta1 "gopkg.openfuyao.cn/cluster-api-provider-bke/api/v1beta1"
	"gopkg.openfuyao.cn/cluster-api-provider-bke/testutils"
)

func TestCommandBootstrap(t *testing.T) {
	t.Run("Bootstrap", func(t *testing.T) {

		bs := Bootstrap{
			Phase:     bkev1beta1.InitControlPlane,
			BKEConfig: "dd",
			Node: &confv1beta1.Node{
				IP: "localhost",
			},
		}

		mgr, scheme := testutils.TestGetManagerClient(v1beta1.AddToScheme, &v1beta1.Command{})
		bs.Client = mgr.GetClient()
		bs.Scheme = scheme
		bs.NameSpace = "kube-system"

		if err := bs.New(); err != nil {
			t.Error(err)
		}
	})
}
