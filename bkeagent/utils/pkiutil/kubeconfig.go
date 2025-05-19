package pkiutil

import (
	"crypto/rsa"
	"crypto/x509"
	"fmt"
	"io/ioutil"
	"os"
	"path/filepath"

	"k8s.io/client-go/tools/clientcmd"
	"k8s.io/client-go/tools/clientcmd/api"
)

type KubeConfigGenerater struct {
	hostIP      string
	serverPort  string
	clusterName string
	userName    string
	fileName    string
	pkiPath     string
	BKECertSpec *BKECert
}

func NewKubeConfigGenerater(pkiPath, clusterName, fileName, serverPort, hostIP string) *KubeConfigGenerater {
	return &KubeConfigGenerater{
		hostIP:      hostIP,
		serverPort:  serverPort,
		clusterName: clusterName,
		fileName:    fileName,
		pkiPath:     pkiPath,
	}
}

func (k KubeConfigGenerater) server() string {
	return fmt.Sprintf("https://%s:%s", k.hostIP, k.serverPort)
}

func (k KubeConfigGenerater) contextName() string {
	return fmt.Sprintf("%s@%s", k.userName, k.clusterName)
}

func (k *KubeConfigGenerater) Generate() error {
	// step 1 find BKECert for this kubeconfig
	for _, kubeConfigSpec := range GetKubeConfigs() {
		if kubeConfigSpec.Name == k.fileName {
			k.BKECertSpec = kubeConfigSpec
			break
		}
	}
	if k.BKECertSpec == nil {
		return fmt.Errorf("not found BKE kubeconfig spec for %s", k.fileName)
	}
	k.userName = fmt.Sprintf("%s-%s", k.clusterName, k.BKECertSpec.Config.CommonName)

	//step 2 load ca cert and key
	caCertSpec := BKECertRootCA()
	caCertSpec.PkiPath = k.pkiPath
	if err := CertExists(caCertSpec); err != nil {
		return err
	}
	caCert, caKey, err := loadCACertificateAuthority(caCertSpec)
	if err != nil {
		return err
	}
	clientCert, clientKey, err := NewCertAndKey(k.BKECertSpec, caCert, caKey)
	if err != nil {
		return err
	}
	// write cert and key to file
	adminCertByte := EncodeCertToPEM(clientCert)
	adminKeyByte := EncodeKeyToPEM(clientKey)

	// todo this admin.pem and admin-key.pem used for java delvopment
	certPath := "/etc/kubernetes/pki/admin.pem"
	keyPath := "/etc/kubernetes/pki/admin-key.pem"

	if err = os.MkdirAll(filepath.Dir(pathForCert(k.BKECertSpec)), 0755); err != nil {
		return err
	}
	if err = os.WriteFile(certPath, adminCertByte, 0644); err != nil {
		return err
	}
	if err = os.WriteFile(keyPath, adminKeyByte, 0644); err != nil {
		return err
	}

	// step 3 generate kubeconfig
	cfg := k.newKubeConfigCfg(caCert, clientCert, clientKey)
	return clientcmd.WriteToFile(cfg, pathForKubeConfig(k.BKECertSpec))
}

func (k *KubeConfigGenerater) newKubeConfigCfg(caCert, clientCert *x509.Certificate, clientKey *rsa.PrivateKey) api.Config {
	return api.Config{
		Clusters: map[string]*api.Cluster{
			k.clusterName: {
				Server:                   k.server(),
				CertificateAuthorityData: EncodeCertToPEM(caCert),
			},
		},
		Contexts: map[string]*api.Context{
			k.contextName(): {
				Cluster:  k.clusterName,
				AuthInfo: k.userName,
			},
		},
		AuthInfos: map[string]*api.AuthInfo{
			k.userName: {
				ClientCertificateData: EncodeCertToPEM(clientCert),
				ClientKeyData:         EncodeKeyToPEM(clientKey),
			},
		},
		CurrentContext: k.contextName(),
	}
}

//func GenerateLocalKubeConfig(pkiPath, clusterName, fileName, serverPort string) error {
//	var spec *BKECert
//	for _, kubeConfigSpec := range GetKubeConfigs() {
//		if kubeConfigSpec.Name == fileName {
//			spec = kubeConfigSpec
//			break
//		}
//	}
//	if spec == nil {
//		return fmt.Errorf("not found kubeconfig spec for %s", fileName)
//	}
//
//	caCertSpec := BKECertRootCA()
//	caCertSpec.PkiPath = pkiPath
//	if err := CertExists(caCertSpec); err != nil {
//		return err
//	}
//
//	caCert, caKey, err := loadCACertificateAuthority(caCertSpec)
//	if err != nil {
//		return err
//	}
//
//	clientCert, clientKey, err := NewCertAndKey(spec, caCert, caKey)
//	if err != nil {
//		return err
//	}
//
//	hostIp, _ := bkenet.GetExternalIP()
//	userName := fmt.Sprintf("%s-%s", clusterName, spec.Config.CommonName)
//	server := fmt.Sprintf("https://%s:%s", hostIp, serverPort)
//	contextName := fmt.Sprintf("%s@%s", userName, clusterName)
//	cfg := api.Config{
//		Clusters: map[string]*api.Cluster{
//			clusterName: {
//				Server:                   server,
//				CertificateAuthorityData: EncodeCertToPEM(caCert),
//			},
//		},
//		Contexts: map[string]*api.Context{
//			contextName: {
//				Cluster:  clusterName,
//				AuthInfo: userName,
//			},
//		},
//		AuthInfos: map[string]*api.AuthInfo{
//			userName: {
//				ClientCertificateData: EncodeCertToPEM(clientCert),
//				ClientKeyData:         EncodeKeyToPEM(clientKey),
//			},
//		},
//		CurrentContext: contextName,
//	}
//
//	return clientcmd.WriteToFile(cfg, pathForKubeConfig(spec))
//
//}

func writeKubeConfig(certSpec *BKECert, data []byte) error {
	kubeConfigPath := pathForKubeConfig(certSpec)
	if err := os.MkdirAll(certSpec.PkiPath, 0755); err != nil {
		return err
	}
	return ioutil.WriteFile(kubeConfigPath, data, 0644)
}

func pathForKubeConfig(certSpec *BKECert) string {
	if certSpec.PkiPath == "" {
		certSpec.PkiPath = GetDefaultPkiPath()
	}
	return filepath.Join(certSpec.PkiPath, certSpec.BaseName+".conf")
}
