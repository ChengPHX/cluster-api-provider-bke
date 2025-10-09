package pkiutil

import (
	"crypto/x509"
	"net"
	"time"

	"gopkg.openfuyao.cn/bkeagent/utils"
	certutil "k8s.io/client-go/util/cert"
)

// BKECert represents a certificate that bkeagent will create to function properly.
type BKECert struct {
	Name     string
	LongName string
	BaseName string
	CAName   string
	PkiPath  string
	IsCA     bool
	// Some attributes will depend on the InitConfiguration, only known at runtime.
	// These functions will be run in series, passed both the InitConfiguration and a cert Config.
	Config CertConfig
}

// CertConfig is a wrapper around certutil.Config extending it with PublicKeyAlgorithm.
type CertConfig struct {
	certutil.Config
	BaseUsages         []x509.KeyUsage
	Validity           time.Duration
	PublicKeyAlgorithm x509.PublicKeyAlgorithm

	KeySize            int
	Country            []string // C
	Province           []string // ST
	Locality           []string // L
	OrganizationalUnit []string // OU
}

type Certificates []*BKECert

func (c *Certificates) SetPkiPath(pkiPath string) {
	for _, cert := range *c {
		cert.PkiPath = pkiPath
	}
}

func (c *Certificates) Export(pkiDirPath string) []string {
	c.SetPkiPath(pkiDirPath)
	var files []string
	for _, cert := range *c {
		if cert.BaseName == ServiceAccountKeyBaseName {
			files = append(files, pathForPublicKey(cert))
			files = append(files, pathForKey(cert))
			continue
		}
		files = append(files, pathForCert(cert))
		files = append(files, pathForKey(cert))
	}
	return files
}

// GetDefaultCertList returns the default list of certificates that should be created.
// without sa and kubeconfig
// 10个证书
func GetDefaultCertList() Certificates {
	return Certificates{
		BKECertRootCA(),
		BKECertAPIServer(),
		BKECertKubeletClient(),
		// Front Proxy certs
		BKECertFrontProxyCA(),
		BKECertFrontProxyClient(),
		// etcd certs
		BKECertEtcdCA(),
		BKECertEtcdServer(),
		BKECertEtcdPeer(),
		BKECertEtcdHealthcheck(),
		BKECertEtcdAPIClient(),
	}
}

// 从管理集群同步到下级集群的证书
// 11 个证书，  without kubeconfig
func GetTargetClusterCertList() Certificates {
	return Certificates{
		// CA
		BKECertRootCA(),
		BKECertEtcdCA(),
		BKECertFrontProxyCA(),
		// SA
		BKECertServiceAccount(),
		//certificates
		BKECertAPIServer(),
		BKECertKubeletClient(),
		// Front Proxy certs
		BKECertFrontProxyClient(),
		// etcd certs
		BKECertEtcdServer(),
		BKECertEtcdPeer(),
		BKECertEtcdHealthcheck(),
		BKECertEtcdAPIClient(),
	}
}

// 用于将上级集群的secret的证书进行存储到本地
// 12个证书
func GetClusterAPICertList() Certificates {
	return Certificates{
		// CA
		BKECertRootCA(),
		BKECertEtcdCA(),
		BKECertFrontProxyCA(),

		// SA
		BKECertServiceAccount(),

		// kubeconfig
		BKEAdminKubeConfig(),

		// certificates
		BKECertAPIServer(),
		BKECertKubeletClient(),
		// Front Proxy certs
		BKECertFrontProxyClient(),
		// etcd certs
		BKECertEtcdServer(),
		BKECertEtcdPeer(),
		BKECertEtcdHealthcheck(),
		BKECertEtcdAPIClient(),
	}
}

// GetCertsWithoutCA returns all of the certificates except the CA certs.
// bkeagent中用于上传到bke管理集群，已弃用，但保留；provider-bke有使用，用于创建证书
func GetCertsWithoutCA() Certificates {
	return Certificates{
		BKECertAPIServer(),
		BKECertKubeletClient(),
		// Front Proxy certs
		BKECertFrontProxyClient(),
		// etcd certs
		BKECertEtcdServer(),
		BKECertEtcdPeer(),
		BKECertEtcdHealthcheck(),
		BKECertEtcdAPIClient(),
	}
}

// GetCACerts returns all of the CA certificates.
func GetCACerts() Certificates {
	return Certificates{
		BKECertRootCA(),
		BKECertEtcdCA(),
		BKECertFrontProxyCA(),
	}
}

// GetCertsWithoutEtcd returns all of the certificates BKE needs when etcd is hosted externally.
func GetCertsWithoutEtcd() Certificates {
	return Certificates{
		// CA
		BKECertRootCA(),
		// certificates
		BKECertAPIServer(),
		BKECertKubeletClient(),
		// SA
		BKECertServiceAccount(),
		// Front Proxy certs
		BKECertFrontProxyCA(),
		BKECertFrontProxyClient(),
	}
}

func GetEtcdCerts() Certificates {
	return Certificates{
		BKECertEtcdCA(),
		BKECertEtcdServer(),
		BKECertEtcdPeer(),
		BKECertEtcdHealthcheck(),
		BKECertEtcdAPIClient(),
	}
}

// if certParamMap["generateKubeConfig"] == "true"时候会用到
func GetKubeConfigs() Certificates {
	return Certificates{
		BKEAdminKubeConfig(),
		BKEKubeletKubeConfig(),
		BKEControllerKubeConfig(),
		BKESchedulerKubeConfig(),
	}
}

//func GetUserCustomCerts(certList *bkev1beta1.BKECertList) Certificates {
//
//	var certs Certificates
//
//	for _, item := range certList.Items {
//		// 从 mock 函数中获取 CSR 配置和签发策略
//		csr := item.Spec.CSR
//		signPolicy := item.Spec.SigningPolicy
//
//		cert := &BKECert{
//			Name:     csr.CN,
//			CAName:   "cluster-ca", // 可能需要修改
//			LongName: "",
//			BaseName: "",
//			PkiPath:  KubernetesDir, // 可能需要改
//			Config: CertConfig{
//				Config: certutil.Config{
//					CommonName:   csr.CN,
//					Organization: extractField(csr.Organization, "O"),
//					Usages:       []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth},
//				},
//				Validity:           parseDuration(signPolicy.Expiry),
//				PublicKeyAlgorithm: x509.RSA, // mock 使用 RSA
//				KeySize:            csr.Key.Size,
//				Country:            extractField(csr.Country, "C"),
//				Province:           extractField(csr.Province, "ST"),
//				Locality:           extractField(csr.Locality, "L"),
//				OrganizationalUnit: extractField(csr.OrganizationalUnit, "OU"),
//			},
//		}
//
//		certs = append(certs, cert)
//	}
//
//	return certs
//
//}

// 用于创建client
func BKEAdminKubeConfig() *BKECert {
	return &BKECert{
		Name:     "kubeconfig",
		LongName: "admin kubeconfig used by the superuser/admin of the cluster",
		BaseName: AdminKubeConfigFileName,
		PkiPath:  KubernetesDir,
		Config: CertConfig{
			Config: certutil.Config{
				CommonName:   "kubernetes-admin",
				Organization: []string{SystemPrivilegedGroup},
				Usages:       []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth},
			},
		},
	}
}

func BKEKubeletKubeConfig() *BKECert {
	nodeName := utils.HostName()
	return &BKECert{
		Name:     "kubelet",
		LongName: "kubeconfig for kubelet",
		BaseName: KubeletKubeConfigFileName,
		PkiPath:  KubernetesDir,
		Config: CertConfig{
			Config: certutil.Config{
				CommonName:   "system:node:" + nodeName,
				Organization: []string{NodesGroup},
				Usages:       []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth},
			},
		},
	}
}

func BKEControllerKubeConfig() *BKECert {
	return &BKECert{
		Name:     "controller-manager",
		LongName: "kubeconfig for controller-manager",
		BaseName: ControllerManagerKubeConfigFileName,
		PkiPath:  KubernetesDir,
		Config: CertConfig{
			Config: certutil.Config{
				CommonName: ControllerManagerUser,
				Usages:     []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth},
			},
		},
	}
}

func BKESchedulerKubeConfig() *BKECert {
	return &BKECert{
		Name:     "scheduler",
		LongName: "kubeconfig for scheduler",
		BaseName: SchedulerKubeConfigFileName,
		PkiPath:  KubernetesDir,
		Config: CertConfig{
			Config: certutil.Config{
				CommonName: SchedulerUser,
				Usages:     []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth},
			},
		},
	}
}

// 会被command下发用于创建sa
func BKECertServiceAccount() *BKECert {
	return &BKECert{
		Name:     "sa",
		LongName: "certificate for the service account token issuer",
		BaseName: ServiceAccountKeyBaseName,
	}
}

// 会被command下发用于创建kubeconfig
func BKECertRootCA() *BKECert {
	return &BKECert{
		Name:     "ca",
		LongName: "Root Certificate Authority",
		BaseName: CACertAndKeyBaseName,
		Config: CertConfig{
			Validity: CertificateValidity,
			Config: certutil.Config{
				CommonName: CACertCommonName,
			},
		},
	}
}

// BKECertAPIServer is the definition of the cert used to serve the Kubernetes API.
func BKECertAPIServer() *BKECert {
	return &BKECert{
		Name:     "apiserver",
		LongName: "certificate for serving the Kubernetes API",
		BaseName: APIServerCertAndKeyBaseName,
		CAName:   "ca",
		Config: CertConfig{
			Config: certutil.Config{
				CommonName: APIServerCertCommonName,
				Usages:     []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
				AltNames: certutil.AltNames{
					DNSNames: []string{
						"master.bocloud.com",
						"kubernetes",
						"kubernetes.default",
						"kubernetes.default.svc",
						"kubernetes.default.svc.cluster",
					},
					IPs: []net.IP{
						net.IPv4(127, 0, 0, 1),
						net.IPv6loopback,
						net.IPv6zero,
					},
				},
			},
		},
	}
}

// BKECertKubeletClient is the definition of the cert used by the API server to access the kubelet.
func BKECertKubeletClient() *BKECert {
	return &BKECert{
		Name:     "apiserver-kubelet-client",
		LongName: "certificate for the API server to connect to kubelet",
		BaseName: APIServerKubeletClientCertAndKeyBaseName,
		CAName:   "ca",
		Config: CertConfig{
			Config: certutil.Config{
				CommonName:   APIServerKubeletClientCertCommonName,
				Organization: []string{SystemPrivilegedGroup},
				Usages:       []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth},
			},
		},
	}
}

// BKECertFrontProxyCA is the definition of the CA used for the front end proxy.
func BKECertFrontProxyCA() *BKECert {
	return &BKECert{
		Name:     "proxy",
		LongName: "self-signed CA to provision identities for front proxy",
		BaseName: FrontProxyCACertAndKeyBaseName,
		Config: CertConfig{
			Validity: CertificateValidity,
			Config: certutil.Config{
				CommonName: "front-proxy-ca",
			},
		},
	}
}

// BKECertFrontProxyClient is the definition of the cert used by the API server to access the front proxy.
func BKECertFrontProxyClient() *BKECert {
	return &BKECert{
		Name:     "front-proxy-client",
		BaseName: FrontProxyClientCertAndKeyBaseName,
		LongName: "certificate for the front proxy client",
		CAName:   "front-proxy-ca",
		Config: CertConfig{
			Config: certutil.Config{
				CommonName: FrontProxyClientCertCommonName,
				Usages:     []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth},
			},
		},
	}
}

// BKECertEtcdCA is the definition of the root CA used by the hosted etcd server.
func BKECertEtcdCA() *BKECert {
	return &BKECert{
		Name:     "etcd",
		LongName: "self-signed CA to provision identities for etcd",
		BaseName: EtcdCACertAndKeyBaseName,
		CAName:   "root-ca",
		Config: CertConfig{
			Validity: CertificateValidity,
			Config: certutil.Config{
				CommonName: "etcd-ca",
			},
		},
	}
}

// BKECertEtcdServer is the definition of the cert used to serve etcd to clients.
func BKECertEtcdServer() *BKECert {
	return &BKECert{
		Name:     "etcd-server",
		LongName: "certificate for serving etcd",
		BaseName: EtcdServerCertAndKeyBaseName,
		CAName:   "etcd-ca",
		Config: CertConfig{
			Config: certutil.Config{
				// TODO: etcd 3.2 introduced an undocumented requirement for ClientAuth usage on the
				// server cert: https://github.com/coreos/etcd/issues/9785#issuecomment-396715692
				// Once the upstream issue is resolved, this should be returned to only allowing
				// ServerAuth usage.
				Usages: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth, x509.ExtKeyUsageClientAuth},
				AltNames: certutil.AltNames{
					DNSNames: []string{
						"localhost",
					},
					IPs: []net.IP{
						net.IPv4(127, 0, 0, 1),
						net.IPv6loopback,
						net.IPv6zero,
					},
				},
			},
		},
	}
}

// BKECertEtcdPeer is the definition of the cert used by etcd peers to access each other.
func BKECertEtcdPeer() *BKECert {
	return &BKECert{
		Name:     "etcd-peer",
		LongName: "certificate for etcd nodes to communicate with each other",
		BaseName: EtcdPeerCertAndKeyBaseName,
		CAName:   "etcd-ca",
		Config: CertConfig{
			Config: certutil.Config{
				Usages: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth, x509.ExtKeyUsageClientAuth},
				AltNames: certutil.AltNames{
					DNSNames: []string{
						"localhost",
					},
					IPs: []net.IP{
						net.IPv4(127, 0, 0, 1),
						net.IPv6loopback,
						net.IPv6zero,
					},
				},
			},
		},
	}
}

// BKECertEtcdHealthcheck is the definition of the cert used by Kubernetes to check the health of the etcd server.
func BKECertEtcdHealthcheck() *BKECert {
	return &BKECert{
		Name:     "etcd-healthcheck-client",
		LongName: "certificate for liveness probes to healthcheck etcd",
		BaseName: EtcdHealthcheckClientCertAndKeyBaseName,
		CAName:   "etcd-ca",
		Config: CertConfig{
			Config: certutil.Config{
				CommonName:   EtcdHealthcheckClientCertCommonName,
				Organization: []string{SystemPrivilegedGroup},
				Usages:       []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth},
			},
		},
	}
}

// BKECertEtcdAPIClient is the definition of the cert used by the API server to access etcd.
func BKECertEtcdAPIClient() *BKECert {
	return &BKECert{
		Name:     "apiserver-etcd-client",
		LongName: "certificate the apiserver uses to access etcd",
		BaseName: APIServerEtcdClientCertAndKeyBaseName,
		CAName:   "etcd-ca",
		Config: CertConfig{
			Config: certutil.Config{
				CommonName:   APIServerEtcdClientCertCommonName,
				Organization: []string{SystemPrivilegedGroup},
				Usages:       []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth},
			},
		},
	}
}

func parseDuration(d string) time.Duration {
	dur, err := time.ParseDuration(d)
	if err != nil {
		return 365 * 24 * time.Hour
	}
	return dur
}

func GetUserCustomCerts() Certificates {
	return Certificates{
		BKECertRootCA(),
		BKECertAPIServer(),
		BKECertKubeletClient(),
		// Front Proxy certs
		BKECertFrontProxyCA(),
		BKECertFrontProxyClient(),
		// etcd certs
		BKECertEtcdCA(),
		BKECertEtcdServer(),
		BKECertEtcdPeer(),
		BKECertEtcdHealthcheck(),
		BKECertEtcdAPIClient(),

		//BKECustomCertClusterCA(),
		//
		//BKECustomCertAPIServer(),
		//BKECustomCertKubeAdmin(),
		//BKECustomCertKubeletClient(),
		//BKECustomCertKubeScheduler(),
		//BKECustomCertKubeControllerManager(),
		//
		//// Front Proxy certs
		//BKECustomCertFrontProxyCA(),
		//BKECustomCertFrontProxyClient(),
		//// etcd certs
		//BKECustomCertEtcdCA(),
		//BKECustomCertEtcdServer(),
		//BKECustomCertEtcdPeer(),
		//BKECustomCertEtcdHealthcheck(),
		//BKECustomCertEtcdAPIClient(),
	}
}

func extractField(names []NameSpec, field string) []string {
	vals := []string{}
	for _, n := range names {
		switch field {
		case "C":
			if n.C != "" {
				vals = append(vals, n.C)
			}
		case "ST":
			if n.ST != "" {
				vals = append(vals, n.ST)
			}
		case "L":
			if n.L != "" {
				vals = append(vals, n.L)
			}
		case "OU":
			if n.OU != "" {
				vals = append(vals, n.OU)
			}
		case "O":
			if n.O != "" {
				vals = append(vals, n.OU)
			}
		}
	}
	return vals
}

func BKECustomCertClusterCA() *BKECert {
	return &BKECert{
		Name:     "cluster-ca",
		LongName: "Root Certificate Authority For Cluster",
		CAName:   "global-ca",
		BaseName: ClusterCACertAndKeyBaseName,
		IsCA:     true,
		Config: CertConfig{
			Validity: CertificateValidity,
			Config: certutil.Config{
				CommonName: CACertCommonName,
			},
		},
	}
}

func BKECustomCertAPIServer() *BKECert {
	return &BKECert{
		Name:     "APIServer",
		LongName: "certificate for serving the Kubernetes API",
		BaseName: APIServerCertAndKeyBaseName,
		CAName:   "ClusterCA",
		Config: CertConfig{
			Config: certutil.Config{
				CommonName: APIServerCertCommonName,
				Usages:     []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
				AltNames: certutil.AltNames{
					DNSNames: []string{
						"kubernetes",
						"kubernetes.default",
						"kubernetes.default.svc",
						"kubernetes.default.svc.cluster",
						"kubernetes.default.svc.cluster.local",
					},
					IPs: []net.IP{
						net.IPv4(127, 0, 0, 1),
					},
				},
			},
		},
	}
}

// kubeconfig
func BKECustomCertKubeletClient() *BKECert {
	return &BKECert{
		Name:     "apiserver-kubelet-client",
		LongName: "certificate for the API server to connect to kubelet",
		BaseName: APIServerKubeletClientCertAndKeyBaseName,
		CAName:   "Cluster-CA",
		Config: CertConfig{
			Config: certutil.Config{
				CommonName:   APIServerKubeletClientCertCommonName,
				Organization: []string{SystemPrivilegedGroup},
				Usages:       []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth},
			},
		},
	}

}

// kubeconfig
func BKECustomCertKubeScheduler() *BKECert {
	return &BKECert{
		Name:     "scheduler",
		LongName: "certificate for the API server to connect to kubelet",
		BaseName: APIServerKubeletClientCertAndKeyBaseName,
		CAName:   "Cluster-CA",
		Config: CertConfig{
			Config: certutil.Config{
				CommonName:   APIServerKubeletClientCertCommonName,
				Organization: []string{SystemPrivilegedGroup},
				Usages:       []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth},
			},
		},
	}
}

// kubeconfig
func BKECustomCertKubeControllerManager() *BKECert {
	return &BKECert{
		Name:     "controller-manager",
		LongName: "certificate for the API server to connect to kubelet",
		BaseName: APIServerKubeletClientCertAndKeyBaseName,
		CAName:   "Cluster-CA",
		Config: CertConfig{
			Config: certutil.Config{
				CommonName:   APIServerKubeletClientCertCommonName,
				Organization: []string{SystemPrivilegedGroup},
				Usages:       []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth},
			},
		},
	}
}

// kubeconfig
func BKECustomCertKubeAdmin() *BKECert {
	return &BKECert{
		Name:     "apiserver-kubelet-client",
		LongName: "certificate for the API server to connect to kubelet",
		BaseName: APIServerKubeletClientCertAndKeyBaseName,
		CAName:   "Cluster-CA",
		Config: CertConfig{
			Config: certutil.Config{
				CommonName:   APIServerKubeletClientCertCommonName,
				Organization: []string{SystemPrivilegedGroup},
				Usages:       []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth},
			},
		},
	}
}

func BKECustomCertFrontProxyCA() *BKECert {
	return &BKECert{
		Name:     "Front-Proxy",
		LongName: "Front-Proxy CA signed by ClusterCA to provision identities for front proxy",
		BaseName: FrontProxyCACertAndKeyBaseName,
		CAName:   "ClusterCA",
		IsCA:     true,
		Config: CertConfig{
			Validity: CertificateValidity,
			Config: certutil.Config{
				CommonName: "front-proxy-ca",
			},
		},
	}
}
func BKECustomCertFrontProxyClient() *BKECert {
	return &BKECert{
		Name:     "front-proxy-client",
		BaseName: FrontProxyClientCertAndKeyBaseName,
		LongName: "certificate for the front proxy client",
		CAName:   "front-proxy-ca",
		Config: CertConfig{
			Config: certutil.Config{
				CommonName: FrontProxyClientCertCommonName,
				Usages:     []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth},
			},
		},
	}
}

// aggregator的证书应该就是front-proxy的
//func BKECustomCertAggregator() *BKECert {
//	return &BKECert{
//		Name:     "aggregator",
//		LongName: "certificate for extension apiserver (aggregator)",
//		BaseName: "aggregator",
//		CAName:   "front-proxy-ca",
//		Config: CertConfig{
//			Config: certutil.Config{
//				CommonName: "aggregator",
//				Usages: []x509.ExtKeyUsage{
//					x509.ExtKeyUsageServerAuth,
//				},
//			},
//		},
//	}
//}

func BKECustomCertEtcdCA() *BKECert {
	return &BKECert{
		Name:     "etcd",
		LongName: "Etcd CA signed by ClusterCA to provision identities for etcd",
		BaseName: EtcdCACertAndKeyBaseName,
		CAName:   "ClusterCA",
		IsCA:     true,
		Config: CertConfig{
			Validity: CertificateValidity,
			Config: certutil.Config{
				CommonName: "etcd-ca",
			},
		},
	}
}
func BKECustomCertEtcdServer() *BKECert {
	return &BKECert{
		Name:     "Etcd-Server",
		LongName: "certificate for serving etcd",
		BaseName: EtcdServerCertAndKeyBaseName,
		CAName:   "Etcd-CA",
		Config: CertConfig{
			Config: certutil.Config{
				Usages: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth, x509.ExtKeyUsageClientAuth},
				AltNames: certutil.AltNames{
					DNSNames: []string{
						"localhost",
					},
					IPs: []net.IP{
						net.IPv4(127, 0, 0, 1),
						net.IPv6loopback,
						net.IPv6zero,
					},
				},
			},
		},
	}
}
func BKECustomCertEtcdPeer() *BKECert {
	return &BKECert{
		Name:     "Etcd-Peer",
		LongName: "certificate for etcd nodes to communicate with each other",
		BaseName: EtcdPeerCertAndKeyBaseName,
		CAName:   "Etcd-CA",
		Config: CertConfig{
			Config: certutil.Config{
				Usages: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth, x509.ExtKeyUsageClientAuth},
				AltNames: certutil.AltNames{
					DNSNames: []string{
						"localhost",
					},
					IPs: []net.IP{
						net.IPv4(127, 0, 0, 1),
						net.IPv6loopback,
						net.IPv6zero,
					},
				},
			},
		},
	}
}
func BKECustomCertEtcdHealthcheck() *BKECert {
	return &BKECert{
		Name:     "Etcd-Healthcheck-Client",
		LongName: "certificate for liveness probes to healthcheck etcd",
		BaseName: EtcdHealthcheckClientCertAndKeyBaseName,
		CAName:   "Etcd-CA",
		Config: CertConfig{
			Config: certutil.Config{
				CommonName:   EtcdHealthcheckClientCertCommonName,
				Organization: []string{SystemPrivilegedGroup},
				Usages:       []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth},
			},
		},
	}
}
func BKECustomCertEtcdAPIClient() *BKECert {
	return &BKECert{
		Name:     "Apiserver-Etcd-Client",
		LongName: "certificate the apiserver uses to access etcd",
		BaseName: APIServerEtcdClientCertAndKeyBaseName,
		CAName:   "Etcd-CA",
		Config: CertConfig{
			Config: certutil.Config{
				CommonName:   APIServerEtcdClientCertCommonName,
				Organization: []string{SystemPrivilegedGroup},
				Usages:       []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth},
			},
		},
	}
}
