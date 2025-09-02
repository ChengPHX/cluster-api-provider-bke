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
package phaseframe

import (
	"testing"

	"go.uber.org/zap"
	v1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"

	confv1beta1 "gopkg.openfuyao.cn/bkecommon/cluster/api/v1beta1"
	bkenode "gopkg.openfuyao.cn/bkecommon/cluster/node"
	bkev1beta1 "gopkg.openfuyao.cn/cluster-api-provider-bke/api/v1beta1"
	"gopkg.openfuyao.cn/cluster-api-provider-bke/testutils"
)

func TestPhaseFrameBase(t *testing.T) {
	t.Run("BasePhase", func(t *testing.T) {
		bkeCluster := &bkev1beta1.BKECluster{
			ObjectMeta: v1.ObjectMeta{
				Name:      "bkecluster",
				Namespace: "kube-system",
			},
			Spec: confv1beta1.BKEClusterSpec{
				ClusterConfig: &confv1beta1.BKEConfig{
					Cluster: confv1beta1.Cluster{
						ImageRepo: confv1beta1.Repo{
							Domain: "deploy.bocloud.k8s",
							Ip:     "10.10.21.61",
							Port:   "40443",
							Prefix: "kubernetes",
						},
						KubernetesVersion: "v1.23.17",
					},
					Nodes: []confv1beta1.Node{
						{
							Hostname: "cluster",
							Port:     "22",
							Role: []string{
								bkenode.MasterWorkerNodeRole,
								bkenode.EtcdNodeRole,
							},
						},
					},
					Addons:      nil,
					CustomExtra: nil,
				},
			},
		}
		newBkeCluster := &bkev1beta1.BKECluster{
			ObjectMeta: v1.ObjectMeta{
				Name:      "bkecluster",
				Namespace: "kube-system",
			},
		}

		client, scheme := testutils.TestGetRuntimeFakeClient([]func(*runtime.Scheme) error{bkev1beta1.AddToScheme}, bkeCluster)
		cxt := &PhaseContext{
			BKECluster: bkeCluster,
			Client:     client,
			Scheme:     scheme,
			Log: &bkev1beta1.BKELogger{
				NormalLogger: &zap.SugaredLogger{},
			},
		}
		bkeClustPhaseName := confv1beta1.BKEClusterPhase("EnsureDeleteOrReset")
		bp := NewBasePhase(cxt, bkeClustPhaseName)
		bp.SetStatus(bkev1beta1.PhaseSucceeded)

		if err := bp.DefaultPreHook(); err != nil {
			t.Error(err)
		}

		if err := bp.DefaultPostHook(nil); err != nil {
			t.Error(err)
		}

		bp.SetStatus(bkev1beta1.PhaseSkipped)
		if err := bp.DefaultPostHook(nil); err != nil {
			t.Error(err)
		}
		bp.SetStatus(bkev1beta1.PhaseSucceeded)
		if err := bp.DefaultPostHook(nil); err != nil {
			t.Error(err)
		}

		if err := bp.ExecutePreHook(); err != nil {
			t.Error(err)
		}

		bp.DefaultNeedExecute(bkeCluster, newBkeCluster)

		bp.NormalNeedExecute(bkeCluster, newBkeCluster)

		//bp.Execute()

		bp.NeedExecute(bkeCluster, newBkeCluster)

		if err := bp.ExecutePostHook(nil); err != nil {
			t.Error(err)
		}

		bp.RegisterPreHooks(func(p Phase) error {
			return nil
		})

		bp.RegisterPostHooks(func(p Phase, err error) error {
			return nil
		})

		bp.CName()
		bp.SetCName("test")

		bp.GetStartTime()
		bp.GetPhaseContext()
		bp.SetPhaseContext(cxt)
	})
}
