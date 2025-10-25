package certs

import (
	"context"
	"encoding/json"
	"net"
	"strings"
	"text/template"

	"github.com/pkg/errors"
	"go.uber.org/zap"
	"gopkg.openfuyao.cn/bkeagent/utils/pkiutil"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"

	bkev1beta1 "gopkg.openfuyao.cn/cluster-api-provider-bke/api/v1beta1"
)

// CertPolicy represents a certificate signing policy
type CertPolicy struct {
	Signing struct {
		Default struct {
			Expiry string `json:"expiry"`
		} `json:"default"`
		Profiles map[string]struct {
			Usages       []string `json:"usages"`
			Expiry       string   `json:"expiry"`
			CAConstraint *struct {
				IsCA           bool `json:"is_ca"`
				MaxPathLen     int  `json:"max_path_len"`
				MaxPathLenZero bool `json:"max_path_len_zero"`
			} `json:"ca_constraint,omitempty"`
		} `json:"profiles"`
	} `json:"signing"`
}

// CertCSR represents a certificate signing request template
type CertCSR struct {
	CN  string `json:"CN"`
	O   string `json:"O"`
	C   string `json:"C"`
	ST  string `json:"ST"`
	L   string `json:"L"`
	OU  string `json:"OU"`
	Key struct {
		Algo string `json:"algo"`
		Size int    `json:"size"`
	} `json:"key"`
	Hosts []string `json:"hosts"`
}

// CertConfigData holds all certificate configuration data from ConfigMap
type CertConfigData struct {
	ClusterCAPolicy           CertPolicy `json:"cluster-ca-policy"`
	ClusterCACSR              CertCSR    `json:"cluster-ca-csr"`
	SignPolicy                CertPolicy `json:"sign-policy"`
	APIServerCSR              CertCSR    `json:"apiserver-csr"`
	APIServerEtcdClientCSR    CertCSR    `json:"apiserver-etcd-client-csr"`
	FrontProxyClientCSR       CertCSR    `json:"front-proxy-client-csr"`
	APIServerKubeletClientCSR CertCSR    `json:"apiserver-kubelet-client-csr"`
	ControllerManagerCSR      CertCSR    `json:"controller-manager-csr"`
	SchedulerCSR              CertCSR    `json:"scheduler-csr"`
	FrontProxyCACSR           CertCSR    `json:"front-proxy-ca-csr"`
	EtcdCACSR                 CertCSR    `json:"etcd-ca-csr"`
	EtcdServerCSR             CertCSR    `json:"etcd-server-csr"`
	EtcdHealthcheckClientCSR  CertCSR    `json:"etcd-healthcheck-client-csr"`
	EtcdPeerCSR               CertCSR    `json:"etcd-peer-csr"`
	KubeletCSR                CertCSR    `json:"kubelet-csr"`
	// KubeConfig CSR templates
	AdminKubeConfigCSR        CertCSR    `json:"admin-kubeconfig-csr"`
	KubeletKubeConfigCSR      CertCSR    `json:"kubelet-kubeconfig-csr"`
	ControllerManagerKubeConfigCSR CertCSR `json:"controller-manager-kubeconfig-csr"`
	SchedulerKubeConfigCSR   CertCSR    `json:"scheduler-kubeconfig-csr"`
}

// CertConfigLoader handles loading certificate configuration from ConfigMap
type CertConfigLoader struct {
	client     client.Client
	ctx        context.Context
	log        *zap.SugaredLogger
	bkeCluster *bkev1beta1.BKECluster
}

// NewCertConfigLoader creates a new certificate configuration loader
func NewCertConfigLoader(ctx context.Context, client client.Client, bkeCluster *bkev1beta1.BKECluster, log *zap.SugaredLogger) *CertConfigLoader {
	return &CertConfigLoader{
		client:     client,
		ctx:        ctx,
		log:        log,
		bkeCluster: bkeCluster,
	}
}

// LoadConfigMapData loads certificate configuration from ConfigMap
func (l *CertConfigLoader) LoadConfigMapData() (*CertConfigData, error) {
	configMap, err := l.getCertConfigMap()
	if err != nil {
		return nil, err
	}

	return l.parseConfigMapData(configMap)
}

// getCertConfigMap retrieves the certificate configuration ConfigMap
func (l *CertConfigLoader) getCertConfigMap() (*corev1.ConfigMap, error) {
	configMap := &corev1.ConfigMap{}
	err := l.client.Get(l.ctx, types.NamespacedName{
		Namespace: CertConfigMapNamespace,
		Name:      CertConfigMapName,
	}, configMap)

	if err != nil {
		if apierrors.IsNotFound(err) {
			return nil, errors.Errorf("certificate configuration ConfigMap %s/%s not found",
				CertConfigMapNamespace, CertConfigMapName)
		}
		return nil, errors.Errorf("failed to get ConfigMap %s/%s: %v",
			CertConfigMapNamespace, CertConfigMapName, err)
	}

	return configMap, nil
}

// parseConfigMapData parses JSON data from ConfigMap into CertConfigData
func (l *CertConfigLoader) parseConfigMapData(configMap *corev1.ConfigMap) (*CertConfigData, error) {
	configData := &CertConfigData{}

	// Define mapping between ConfigMap keys and target fields
	configMappings := map[string]interface{}{
		"cluster-ca-policy.json":            &configData.ClusterCAPolicy,
		"cluster-ca-csr.json":               &configData.ClusterCACSR,
		"sign-policy.json":                  &configData.SignPolicy,
		"apiserver-csr.json":                &configData.APIServerCSR,
		"apiserver-etcd-client-csr.json":    &configData.APIServerEtcdClientCSR,
		"front-proxy-client-csr.json":       &configData.FrontProxyClientCSR,
		"apiserver-kubelet-client-csr.json": &configData.APIServerKubeletClientCSR,
		"controller-manager-csr.json":       &configData.ControllerManagerCSR,
		"scheduler-csr.json":                &configData.SchedulerCSR,
		"front-proxy-ca-csr.json":           &configData.FrontProxyCACSR,
		"etcd-ca-csr.json":                  &configData.EtcdCACSR,
		"etcd-server-csr.json":              &configData.EtcdServerCSR,
		"etcd-healthcheck-client-csr.json":  &configData.EtcdHealthcheckClientCSR,
		"etcd-peer-csr.json":                &configData.EtcdPeerCSR,
		"kubelet-csr.json":                  &configData.KubeletCSR,
		// KubeConfig CSR templates
		"admin-kubeconfig-csr.json":         &configData.AdminKubeConfigCSR,
		"kubelet-kubeconfig-csr.json":       &configData.KubeletKubeConfigCSR,
		"controller-manager-kubeconfig-csr.json": &configData.ControllerManagerKubeConfigCSR,
		"scheduler-kubeconfig-csr.json":     &configData.SchedulerKubeConfigCSR,
	}

	// Parse all configurations using a loop
	for key, target := range configMappings {
		if err := l.parseJSONFromConfigMap(configMap, key, target); err != nil {
			return nil, err
		}
	}

	return configData, nil
}

// parseJSONFromConfigMap parses a specific JSON field from ConfigMap
func (l *CertConfigLoader) parseJSONFromConfigMap(configMap *corev1.ConfigMap, key string, target interface{}) error {
	data, exists := configMap.Data[key]
	if !exists {
		return errors.Errorf("key %s not found in ConfigMap", key)
	}

	return json.Unmarshal([]byte(data), target)
}

// ApplyConfigToCerts applies the loaded configuration to certificates
func (l *CertConfigLoader) ApplyConfigToCerts(certs pkiutil.Certificates, configData *CertConfigData, clusterName string) error {
	for i, cert := range certs {
		if err := l.applyConfigToCert(certs[i], configData, clusterName); err != nil {
			return errors.Wrapf(err, "failed to apply config to cert %s", cert.Name)
		}
	}

	return nil
}

// applyConfigToCert applies configuration to a specific certificate
func (l *CertConfigLoader) applyConfigToCert(cert *pkiutil.BKECert, configData *CertConfigData, clusterName string) error {
	// Apply CSR template based on certificate type
	csr, err := l.getCSRForCert(cert, configData)
	if err != nil {
		return err
	}

	// Process template variables in hosts
	processedHosts, err := l.processTemplateHosts(csr.Hosts, clusterName)
	if err != nil {
		return err
	}

	// Apply CSR configuration to certificate
	l.applyCSRToCert(cert, csr, processedHosts)

	return nil
}

// getCSRForCert returns the appropriate CSR template for the certificate
func (l *CertConfigLoader) getCSRForCert(cert *pkiutil.BKECert, configData *CertConfigData) (*CertCSR, error) {
	// Define mapping between certificate types and their corresponding CSR fields
	certTypeToCSR := map[string]*CertCSR{
		// 集群根CA证书
		pkiutil.CACertAndKeyBaseName: &configData.ClusterCACSR,

		// APIServer服务端证书，作为client访问Etcd，访问FrontProxy，访问kubelet的证书
		pkiutil.APIServerCertAndKeyBaseName:              &configData.APIServerCSR,
		pkiutil.APIServerEtcdClientCertAndKeyBaseName:    &configData.APIServerEtcdClientCSR,
		pkiutil.FrontProxyClientCertAndKeyBaseName:       &configData.FrontProxyClientCSR,
		pkiutil.APIServerKubeletClientCertAndKeyBaseName: &configData.APIServerKubeletClientCSR,

		// 4个KubeConfig
		// Admin KubeConfig
		pkiutil.AdminKubeConfigFileName: &configData.AdminKubeConfigCSR,
		// Kubelet 作为client访问APIServer的 KubeConfig
		pkiutil.KubeletKubeConfigFileName: &configData.KubeletKubeConfigCSR,
		// ControllerManager 作为client访问APIServer的 KubeConfig
		pkiutil.ControllerManagerKubeConfigFileName: &configData.ControllerManagerKubeConfigCSR,
		// Scheduler 作为client访问APIServer的 KubeConfig
		pkiutil.SchedulerKubeConfigFileName: &configData.SchedulerKubeConfigCSR,

		// FrontProxy的根CA证书，它只需要签发client证书给APIServer使用，kube-apiserver 内置的 front-proxy（Aggregator）不需要单独的服务端证书
		pkiutil.FrontProxyCACertAndKeyBaseName: &configData.FrontProxyCACSR,

		// Etcd 根CA证书
		pkiutil.EtcdCACertAndKeyBaseName: &configData.EtcdCACSR,
		// Etcd 挂载作为服务端的server证书，还有peer证书和healthcheck证书
		pkiutil.EtcdServerCertAndKeyBaseName:            &configData.EtcdServerCSR,
		pkiutil.EtcdHealthcheckClientCertAndKeyBaseName: &configData.EtcdHealthcheckClientCSR,
		pkiutil.EtcdPeerCertAndKeyBaseName:              &configData.EtcdPeerCSR,

		// kubelet证书，还缺一个作为server的证书，启动serverTLSBootstrap可以自己生成
		//pkiutil.KubeletCertAndKeyBaseName: &configData.KubeletCSR,
	}

	// Look up the CSR template for the certificate type
	if csr, exists := certTypeToCSR[cert.BaseName]; exists {
		return csr, nil
	}

	return nil, errors.Errorf("unknown certificate type: %s", cert.BaseName)
}

// processTemplateHosts processes template variables in host list
func (l *CertConfigLoader) processTemplateHosts(hosts []string, clusterName string) ([]string, error) {
	processedHosts := make([]string, 0, len(hosts))

	for _, host := range hosts {
		processedHost, err := l.processTemplateString(host, clusterName)
		if err != nil {
			return nil, errors.Wrapf(err, "failed to process template host: %s", host)
		}
		processedHosts = append(processedHosts, processedHost)
	}

	return processedHosts, nil
}

// processTemplateString processes template variables in a string
func (l *CertConfigLoader) processTemplateString(templateStr string, clusterName string) (string, error) {
	tmpl, err := template.New("cert").Parse(templateStr)
	if err != nil {
		return "", err
	}

	data := l.getTemplateData(clusterName)
	var result strings.Builder
	if err := tmpl.Execute(&result, data); err != nil {
		return "", err
	}

	return result.String(), nil
}

// getTemplateData returns template data for certificate generation
func (l *CertConfigLoader) getTemplateData(clusterName string) map[string]interface{} {
	data := map[string]interface{}{
		"ClusterName": clusterName,
	}

	if l.bkeCluster != nil && l.bkeCluster.Spec.ControlPlaneEndpoint.IsValid() {
		data["AdvertiseAddress"] = l.bkeCluster.Spec.ControlPlaneEndpoint.Host
	}

	return data
}

// applyCSRToCert applies CSR configuration to certificate
func (l *CertConfigLoader) applyCSRToCert(cert *pkiutil.BKECert, csr *CertCSR, hosts []string) {
	// Apply basic CSR fields
	cert.Config.Config.CommonName = csr.CN
	cert.Config.Config.Organization = []string{csr.O}
	cert.Config.Country = []string{csr.C}
	cert.Config.Province = []string{csr.ST}
	cert.Config.Locality = []string{csr.L}
	cert.Config.OrganizationalUnit = []string{csr.OU}

	// Apply hosts to AltNames with deduplication
	l.applyHostsToAltNames(cert, hosts)
}

// applyHostsToAltNames applies hosts to AltNames with deduplication
func (l *CertConfigLoader) applyHostsToAltNames(cert *pkiutil.BKECert, hosts []string) {
	// Create maps for deduplication
	ipSet := make(map[string]net.IP)
	dnsSet := make(map[string]bool)

	// Add existing IPs and DNS names to sets for deduplication
	for _, ip := range cert.Config.AltNames.IPs {
		ipSet[ip.String()] = ip
	}
	for _, dns := range cert.Config.AltNames.DNSNames {
		dnsSet[dns] = true
	}

	// Process hosts from CSR template
	for _, host := range hosts {
		if l.isIPAddress(host) {
			if ip := l.parseIPAddress(host); ip != nil {
				ipStr := ip.String()
				if _, exists := ipSet[ipStr]; !exists {
					ipSet[ipStr] = ip
				}
			}
		} else {
			if !dnsSet[host] {
				dnsSet[host] = true
			}
		}
	}

	// Convert sets back to slices
	cert.Config.AltNames.IPs = make([]net.IP, 0, len(ipSet))
	for _, ip := range ipSet {
		cert.Config.AltNames.IPs = append(cert.Config.AltNames.IPs, ip)
	}

	cert.Config.AltNames.DNSNames = make([]string, 0, len(dnsSet))
	for dns := range dnsSet {
		cert.Config.AltNames.DNSNames = append(cert.Config.AltNames.DNSNames, dns)
	}
}

// isIPAddress checks if a string is an IP address
func (l *CertConfigLoader) isIPAddress(host string) bool {
	return strings.Contains(host, ".") && !strings.Contains(host, "localhost") &&
		!strings.Contains(host, "kubernetes") && !strings.Contains(host, "127.0.0.1")
}

// parseIPAddress parses IP address string to net.IP
func (l *CertConfigLoader) parseIPAddress(host string) net.IP {
	// Simple IP parsing - in production, use net.ParseIP
	if host == "127.0.0.1" {
		return net.ParseIP("127.0.0.1")
	}
	// For other IPs, try to parse them
	if ip := net.ParseIP(host); ip != nil {
		return ip
	}
	return nil
}
