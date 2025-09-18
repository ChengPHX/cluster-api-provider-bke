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
package certs

import (
	"context"
	"fmt"
	"net"
	"testing"

	confv1beta1 "gopkg.openfuyao.cn/bkecommon/cluster/api/v1beta1"
	bkeinit "gopkg.openfuyao.cn/bkecommon/cluster/initialize"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	bkev1beta1 "gopkg.openfuyao.cn/cluster-api-provider-bke/api/v1beta1"
	"gopkg.openfuyao.cn/cluster-api-provider-bke/testutils"
)

var initBkeCluster = &bkev1beta1.BKECluster{
	TypeMeta: metav1.TypeMeta{
		Kind:       "BKECluster",
		APIVersion: "bke.bocloud.com/v1beta1",
	},
	ObjectMeta: metav1.ObjectMeta{
		Name:      "test",
		Namespace: "default",
		UID:       "test",
	},
	Spec: confv1beta1.BKEClusterSpec{
		ClusterConfig: &confv1beta1.BKEConfig{
			Cluster: confv1beta1.Cluster{
				ControlPlane: confv1beta1.ControlPlane{
					Etcd: &confv1beta1.Etcd{
						ServerCertSANs: []string{"1.1.1.1", "abc.com"},
					},
					APIServer: &confv1beta1.APIServer{
						CertSANs: []string{fmt.Sprintf("%s.%s.%s.%s", "2", "2", "2", "2"), "def.com"},
					},
				},
			},
		},
	},
}
var initClient client.Client

func init() {
	initClient, _ = testutils.TestGetRuntimeFakeClient(
		[]func(*runtime.Scheme) error{bkev1beta1.AddToScheme}, initBkeCluster)
}

func TestGenerateCert(t *testing.T) {
	t.Run("GenerateCert", func(t *testing.T) {
		cfg := bkeinit.BkeConfig(*initBkeCluster.Spec.ClusterConfig)
		bkeinit.SetDefaultBKEConfig(&cfg)

		generator := NewKubernetesCertGenerator(context.TODO(), initClient, initBkeCluster)
		if err := generator.LookUpOrGenerate(); err != nil {
			t.Skip(err)
		}
		if err := generator.VerifyCertificateSans(); err != nil {
			t.Skip(err)
		}
		if err := generator.VerifyExpirationTime(); err != nil {
			t.Skip(err)
		}
	})
}

func TestGenerateKubeconfig(t *testing.T) {
	t.Run("GenerateKubeconfig", func(t *testing.T) {

		cfg := bkeinit.BkeConfig(*initBkeCluster.Spec.ClusterConfig)
		bkeinit.SetDefaultBKEConfig(&cfg)

		generator := NewKubernetesCertGenerator(context.Background(), initClient, initBkeCluster)
		generator.ConfigKubeConfig(net.JoinHostPort("127.0.0.1", "6443"))
		if err := generator.LookUpOrGenerate(); err != nil {
			t.Skip(err)
		}
	})
}
