package pkiutil

import "testing"

func TestGenerateKubeConfig(t *testing.T) {
	clusterName := "upgrade-test"
	fileName := "kubeconfig"
	serverPort := "6443"
	pkiPath := GetDefaultPkiPath()
	generater := NewKubeConfigGenerater(pkiPath, clusterName, fileName, serverPort, "10.10.37.52")
	err := generater.Generate()
	if err != nil {
		t.Error(err)
	}
}
