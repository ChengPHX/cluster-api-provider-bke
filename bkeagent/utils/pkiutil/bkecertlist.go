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
func GetDefaultCertList() Certificates {
	return Certificates{
		BKECertRootCA(),
		BKECertKubeControllerManager(),
		BKECertAPIServer(),
		BKECertKubeScheduler(),
		BKECertKubeletClient(),
		// Front Proxy certs
		BKECertFrontProxyCA(),
		BKECertAggregator(),
		BKECertFrontProxyClient(),
		// etcd certs
		BKECertEtcdCA(),
		BKECertEtcdServer(),
		BKECertEtcdPeer(),
		BKECertEtcdHealthcheck(),
		BKECertEtcdAPIClient(),
	}
}
func GetTargetClusterCertList() Certificates {
	return Certificates{
		// CA
		BKECertRootCA(),
		BKECertEtcdCA(),
		BKECertFrontProxyCA(),

		// SA
		BKECertServiceAccount(),

		//certificates
		BKECertKubeScheduler(),
		BKECertAPIServer(),
		BKECertKubeletClient(),
		BKECertKubeControllerManager(),
		BKECertAggregator(),

		// Front Proxy certs
		BKECertFrontProxyClient(),
		// etcd certs
		BKECertEtcdServer(),
		BKECertEtcdPeer(),
		BKECertEtcdHealthcheck(),
		BKECertEtcdAPIClient(),
	}
}

// GetUserCustomCerts get user custom certs
func GetUserCustomCerts() Certificates {
	return Certificates{
		BKECertRootCA(),
		BKECertAPIServer(),
		BKECertKubeletClient(),

		BKECertKubeControllerManager(),
		BKECertKubeScheduler(),

		// Front Proxy certs
		BKECertFrontProxyCA(),
		BKECertFrontProxyClient(),
		BKECertAggregator(),

		// etcd certs
		BKECertEtcdCA(),
		BKECertEtcdServer(),
		BKECertEtcdPeer(),
		BKECertEtcdHealthcheck(),
		BKECertEtcdAPIClient(),
	}
}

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
		BKECertAggregator(),
		BKECertAPIServer(),
		BKECertKubeletClient(),
		BKECertKubeControllerManager(),
		BKECertKubeScheduler(),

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
func GetCertsWithoutCA() Certificates {
	return Certificates{
		BKECertKubeControllerManager(),
		BKECertKubeScheduler(),
		BKECertAPIServer(),
		BKECertAggregator(),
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

func GetKubeConfigs() Certificates {
	return Certificates{
		BKEAdminKubeConfig(),
		BKEKubeletKubeConfig(),
		BKEControllerKubeConfig(),
		BKESchedulerKubeConfig(),
	}
}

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

func BKECertServiceAccount() *BKECert {
	return &BKECert{
		Name:     "sa",
		LongName: "certificate for the service account token issuer",
		BaseName: ServiceAccountKeyBaseName,
	}
}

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
		BaseName: EtcdCACertAndKeyBaseName,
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

// BKECertKubeScheduler is the definition of the cert used by scheduler.
func BKECertKubeScheduler() *BKECert {
	return &BKECert{
		Name:     "scheduler",
		LongName: "certificate for the API server to connect to kubelet",
		BaseName: SchedulerCertAndKeyBaseName,
		CAName:   "ca",
		Config: CertConfig{
			Config: certutil.Config{
				CommonName: SchedulerUser,
				Usages: []x509.ExtKeyUsage{
					x509.ExtKeyUsageServerAuth,
					x509.ExtKeyUsageClientAuth,
				},
			},
		},
	}
}

// BKECertKubeControllerManager is the definition of the cert used by controller-manager.
func BKECertKubeControllerManager() *BKECert {
	return &BKECert{
		Name:     "controller-manager",
		LongName: "certificate for the API server to connect to kubelet",
		BaseName: ControllerManagerCertAndKeyBaseName,
		CAName:   "ca",
		Config: CertConfig{
			Config: certutil.Config{
				CommonName: ControllerManagerUser,
				Usages: []x509.ExtKeyUsage{
					x509.ExtKeyUsageServerAuth,
					x509.ExtKeyUsageClientAuth,
				},
			},
		},
	}
}

// BKECertAggregator is the definition of the cert used by aggregator.
func BKECertAggregator() *BKECert {
	return &BKECert{
		Name:     "aggregator",
		LongName: "certificate for extension apiserver (aggregator)",
		BaseName: AggregatorCertAndKeyBaseName,
		CAName:   "front-proxy-ca",
		Config: CertConfig{
			Config: certutil.Config{
				CommonName: AggregatorCommonName,
				Usages: []x509.ExtKeyUsage{
					x509.ExtKeyUsageServerAuth,
					x509.ExtKeyUsageClientAuth,
				},
			},
		},
	}
}
