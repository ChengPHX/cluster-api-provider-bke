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

	"gopkg.openfuyao.cn/bkeagent/utils"
	"gopkg.openfuyao.cn/bkeagent/utils/log"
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

type clientCertAndKeyResult struct {
	Cert            *x509.Certificate
	Key             *rsa.PrivateKey
	LoadedFromLocal bool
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
	// step 2.5 load or generate client cert and key
	result, err := k.loadOrGenerateClientCertAndKey(caCert, caKey)
	if err != nil {
		return err
	}

	// generate pem format cert and key files only if not loaded from local .crt/.key files
	// used for java development, each kubeconfig has its own cert and key files
	if !result.LoadedFromLocal {
		clientCertByte := EncodeCertToPEM(result.Cert)
		clientKeyByte := EncodeKeyToPEM(result.Key)
		certPath := filepath.Join(pemDir, fmt.Sprintf("%s.pem", k.BKECertSpec.BaseName))
		keyPath := filepath.Join(pemDir, fmt.Sprintf("%s-key.pem", k.BKECertSpec.BaseName))

		if err = os.MkdirAll(pemDir, DirDefaultPermission); err != nil {
			return err
		}
		if err = os.WriteFile(certPath, clientCertByte, FileDefaultPermission); err != nil {
			return err
		}
		if err = os.WriteFile(keyPath, clientKeyByte, FileDefaultPermission); err != nil {
			return err
		}
	}

	// step 3 generate kubeconfig
	cfg := k.newKubeConfigCfg(caCert, result.Cert, result.Key)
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

// loadOrGenerateClientCertAndKey attempts to load client certificate and key from local .crt and .key files.
// If the files don't exist, it generates new certificate and key using the CA.
// Returns: result containing cert, key, and loadedFromLocal flag, error
func (k *KubeConfigGenerater) loadOrGenerateClientCertAndKey(caCert *x509.Certificate, caKey *rsa.PrivateKey) (*clientCertAndKeyResult, error) {
	certSpec := k.BKECertSpec
	certPath := pathForCert(certSpec)
	keyPath := pathForKey(certSpec)
	log.Infof("kubeconfig cert path = %s, cert is exist %v, key path = %s, key is exist %v", certPath, utils.Exists(certPath), keyPath, utils.Exists(certPath))
	if utils.Exists(certPath) && utils.Exists(keyPath) {
		certPemBlock, err := os.ReadFile(certPath)
		if err != nil {
			log.Infof("failed to read cert file %q: %v", certPath, err)
			return nil, fmt.Errorf("failed to read cert file: %w", err)
		}
		certs, err := ParseCertsPEM(certPemBlock)
		if err != nil {
			log.Infof("failed to parse cert from file %q: %v", certPath, err)
			return nil, fmt.Errorf("failed to parse cert: %w", err)
		}
		keyPemBlock, err := os.ReadFile(keyPath)
		if err != nil {
			log.Infof("failed to read key file %q: %v", keyPath, err)
			return nil, fmt.Errorf("failed to read key file: %w", err)
		}
		key, err := ParsePrivateKeyPEM(keyPemBlock)
		if err != nil {
			log.Infof("failed to parse key from file %q: %v", keyPath, err)
			return nil, fmt.Errorf("failed to parse key: %w", err)
		}
		log.Infof("loaded client cert and key from local files for %q", certSpec.Name)
		return &clientCertAndKeyResult{
			Cert:            certs[0],
			Key:             key,
			LoadedFromLocal: true,
		}, nil
	}

	clientCert, clientKey, err := NewCertAndKey(certSpec, caCert, caKey)
	if err != nil {
		log.Infof("failed to generate new cert and key for %q: %v", certSpec.Name, err)
		return nil, err
	}
	log.Infof("generated and saved new client cert and key for %q", certSpec.Name)
	return &clientCertAndKeyResult{
		Cert:            clientCert,
		Key:             clientKey,
		LoadedFromLocal: false,
	}, nil
}
