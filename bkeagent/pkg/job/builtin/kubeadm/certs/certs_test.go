package certs

import (
	_ "embed"
	"testing"

	bkev1beta1 "gopkg.openfuyao.cn/bkecommon/cluster/api/v1beta1"
	bkeinit "gopkg.openfuyao.cn/bkecommon/cluster/initialize"
	bkenode "gopkg.openfuyao.cn/bkecommon/cluster/node"
	bkenet "gopkg.openfuyao.cn/bkecommon/utils/net"

	"gopkg.openfuyao.cn/bkeagent/pkg/executor/exec"
)

var (
	ip, _ = bkenet.GetExternalIP()
	cfg   = &bkev1beta1.BKEConfig{
		Cluster: bkev1beta1.Cluster{
			ControlPlane: bkev1beta1.ControlPlane{
				APIServer: &bkev1beta1.APIServer{
					APIEndpoint: bkev1beta1.APIEndpoint{
						Port: 6443,
					},
					ControlPlaneComponent: bkev1beta1.ControlPlaneComponent{},
					CertSANs:              nil,
				},
			},
		},
		Nodes: []bkev1beta1.Node{
			bkev1beta1.Node{
				Role:         []string{bkenode.EtcdNodeRole, bkenode.MasterNodeRole},
				IP:           "172.28.100.203",
				Port:         "22",
				Username:     "root",
				Password:     "123123",
				Hostname:     "abc",
				ControlPlane: bkev1beta1.ControlPlane{},
				Kubelet:      &bkev1beta1.Kubelet{},
			},
		},
	}
)

func init() {
	bkeinit.SetDefaultBKEConfig((*bkeinit.BkeConfig)(cfg))
}

func TestGenerateCerts(t *testing.T) {
	t.Run("testGenerateCerts", testGenerateCerts)
	//t.Run("testGenerateKubeConfig", testGenerateKubeConfig)
}

func testGenerateCerts(t *testing.T) {
	cp := &CertPlugin{
		bkeConfig: cfg,
		exec:      &exec.CommandExecutor{},
	}

	command := []string{
		Name,
		"generate=true",
		"altDNSNames=222.com",
	}

	_, err := cp.Execute(command)
	if err != nil {
		t.Error(err)
	}
}

func testGenerateKubeConfig(t *testing.T) {
	cp := &CertPlugin{
		bkeConfig: (*bkev1beta1.BKEConfig)(cfg),
	}
	command := []string{
		Name,
		"generate=false",
		"loadClusterAPICert=false",
		"kubeconfig=true",
	}
	_, err := cp.Execute(command)
	if err != nil {
		t.Error(err)
	}
}
