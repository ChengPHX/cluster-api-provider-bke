package certs

import (
	"context"
	"crypto/rsa"
	"crypto/x509"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/pkg/errors"
	bkev1beta1 "gopkg.openfuyao.cn/bkecommon/cluster/api/v1beta1"
	bkeinit "gopkg.openfuyao.cn/bkecommon/cluster/initialize"
	bkenode "gopkg.openfuyao.cn/bkecommon/cluster/node"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"gopkg.openfuyao.cn/bkeagent/pkg/executor/exec"
	"gopkg.openfuyao.cn/bkeagent/pkg/job/builtin/plugin"
	"gopkg.openfuyao.cn/bkeagent/utils"
	"gopkg.openfuyao.cn/bkeagent/utils/log"
	"gopkg.openfuyao.cn/bkeagent/utils/pkiutil"
)

const (
	Name = "Cert"
	// CertChainFileName defines certificate ca and chain name
	CertCAAndChainFileName = "ca-chain.crt"
)

type CertPlugin struct {
	k8sClient   client.Client
	bkeConfig   *bkev1beta1.BKEConfig
	exec        exec.Executor
	clusterName string
	namespace   string
	currentNode *bkenode.Node

	altNames []string
	pkiPath  string
}

func New(c client.Client, exec exec.Executor, cfg *bkev1beta1.BKEConfig) plugin.Plugin {
	return &CertPlugin{
		k8sClient: c,
		bkeConfig: cfg,
		exec:      exec,
	}
}

func (cp *CertPlugin) Name() string {
	return Name
}
func (cp *CertPlugin) Param() map[string]plugin.PluginParam {
	return map[string]plugin.PluginParam{
		"generate": {
			Key:         "generate",
			Value:       "true,false",
			Required:    false,
			Default:     "true",
			Description: "generate certificates and keys",
		},
		"altDNSNames": {
			Key:         "altDNSNames",
			Value:       "abc.com",
			Required:    false,
			Default:     "",
			Description: "alternative DNS names for cert generation, split by ','",
		},
		"altIPs": {
			Key:         "altIPs",
			Value:       "",
			Required:    false,
			Default:     "127.0.0.1",
			Description: "alternative IPs for cert generation, split by ','",
		},

		"generateKubeConfig": {
			Key:         "kubeConfig",
			Value:       "",
			Required:    false,
			Default:     "false",
			Description: "generate kubeConfig",
		},
		// todo support controller,scheduler
		"localKubeConfigScope": {
			Key:         "localKubeConfigScope",
			Value:       "kubeconfig,controller-manager,scheduler",
			Required:    false,
			Default:     "kubeconfig,controller-manager,scheduler",
			Description: "Specify the scope to generate kubeConfig",
		},

		"loadCACert": {
			Key:         "loadCACert",
			Value:       "true,false",
			Required:    false,
			Default:     "false",
			Description: "load CA cert from cluster api secret",
		},
		"caCertNames": {
			Key:         "caCertNames",
			Value:       "Names1,Names2,...",
			Required:    false,
			Default:     "ca,sa,etcd,proxy",
			Description: "NameSpace/Names of CA cert from cluster api secret,Names optional [ca,sa,etcd,proxy]",
		},

		"loadTargetClusterCert": {
			Key:         "loadTargetClusterCert",
			Value:       "true,false",
			Required:    false,
			Default:     "false",
			Description: "load all cert from cluster api secret, which create by bke",
		},
		"loadAdminKubeconfig": {
			Key:         "loadAdminKubeconfig",
			Value:       "true,false",
			Required:    false,
			Default:     "false",
			Description: "load admin kubeconfig from cluster api secret",
		},

		"uploadCerts": {
			Key:         "upload",
			Value:       "true,false",
			Required:    false,
			Default:     "false",
			Description: "upload certs to manager k8s as secret,",
		},

		"certificatesDir": {
			Key:         "certificatesDir",
			Value:       "",
			Required:    false,
			Default:     pkiutil.GetDefaultPkiPath(),
			Description: "Path to the PKI file,default is /etc/kubernetes/pki ",
		},

		"clusterName": {
			Key:         "clusterName",
			Value:       "",
			Required:    false,
			Default:     "",
			Description: "cluster name",
		},
		"namespace": {
			Key:         "namespace",
			Value:       "",
			Required:    false,
			Default:     "",
			Description: "bke cluster namespace,which is used to load cert secret",
		},
		"isManagerCluster": {
			Key:         "isManagerCluster",
			Value:       "true,false",
			Required:    false,
			Default:     "false",
			Description: "whether the BKECluster is manager",
		},
	}
}

// Execute  implements the plugin.Plugin interface.
// example:
// 1. load CA cert from cluster api secret,and generate other certs with CA cert
// ["Cert", "generate=true","loadCACert=true","caCertNames=ca,sa,kubeconfig,etcd,proxy"]
// 2. generate all certificates required for k8s to run
// ["Cert", "generate=true"]
// 3. load CA cert from cluster api secret, but only loads one or more to generate other certs
// ["Cert", "generate=true","loadCACert=true","caCertNames=ca"]
func (cp *CertPlugin) Execute(commands []string) ([]string, error) {
	certParamMap, err := plugin.ParseCommands(cp, commands)
	if err != nil {
		return nil, err
	}

	if err := cp.initializeParams(certParamMap); err != nil {
		return nil, err
	}

	// loadCACert has highest priority
	if err := cp.handleLoadCACert(certParamMap); err != nil {
		return nil, err
	}

	if err := cp.handleLoadAdminKubeconfig(certParamMap); err != nil {
		return nil, err
	}

	if err := cp.handleIsManagerCluster(certParamMap); err != nil {
		return nil, err
	}

	if err := cp.handleLoadTargetClusterCert(certParamMap); err != nil {
		return nil, err
	}

	if err := cp.handleGenerateCerts(certParamMap); err != nil {
		return nil, err
	}

	if err := cp.handleGenerateKubeConfig(certParamMap); err != nil {
		return nil, err
	}

	if err := cp.handleUploadCerts(certParamMap); err != nil {
		return nil, err
	}

	return nil, nil
}

// initializeParams initializes plugin parameters and current node from certParamMap
func (cp *CertPlugin) initializeParams(certParamMap map[string]string) error {
	cp.pkiPath = certParamMap["certificatesDir"]
	cp.namespace = certParamMap["namespace"]
	cp.clusterName = certParamMap["clusterName"]

	if cp.bkeConfig != nil {
		nodes := bkenode.Nodes(cp.bkeConfig.Nodes)
		currentNode, err := nodes.CurrentNode()
		if err == nil {
			cp.currentNode = &currentNode
		}
	}
	return nil
}

// handleLoadCACert handles loading CA certificates from cluster API secret
func (cp *CertPlugin) handleLoadCACert(certParamMap map[string]string) error {
	if certParamMap["loadCACert"] != "true" {
		return nil
	}

	if certParamMap["caCertNames"] == "" {
		log.Error("caCertNames is required when loadCACert is true")
		return errors.New("caCertNames is required when loadCACert is true")
	}

	caCertNames := strings.Split(certParamMap["caCertNames"], ",")
	if cp.clusterName == "" || cp.namespace == "" {
		log.Error("clusterName and namespace are required when caCertNames is not empty")
		return errors.New("clusterName and namespace are required when caCertNames is not empty")
	}

	log.Infof("load CA cert from cluster api secret")
	// get CA cert from cluster api secret
	for _, secretName := range caCertNames {
		if err := cp.getCertFromSecret(secretName, cp.pkiPath); err != nil {
			log.Debug(err)
			return errors.Wrapf(err, "failed to get CA cert from namespace %q secret %q", cp.namespace, secretName)
		}
	}

	return nil
}

// handleLoadAdminKubeconfig handles loading admin kubeconfig from cluster API secret
func (cp *CertPlugin) handleLoadAdminKubeconfig(certParamMap map[string]string) error {
	if certParamMap["loadAdminKubeconfig"] != "true" {
		return nil
	}

	log.Infof("load admin kubeconfig from cluster api secret")
	if cp.namespace == "" {
		log.Error("'namespace' is required when 'loadAdminKubeconfig' is true")
		return errors.New("'namespace' is required when 'loadAdminKubeconfig' is true")
	}
	// get kubeconfig from cluster api secret，该kubeconfig是集群的入口
	if err := cp.getCertFromSecret("kubeconfig", pkiutil.KubernetesDir); err != nil {
		log.Debug(err)
		return errors.Wrapf(err, "failed to get kubeConfig from namespace %q secret %q", cp.namespace, "kubeconfig")
	}

	if cp.currentNode != nil {
		cp.copyAdminKubeConfig(cp.currentNode.Username)
	} else {
		cp.copyAdminKubeConfig("root")
	}

	return nil
}

// handleManagerCluster handles management cluster specific logic
func (cp *CertPlugin) handleIsManagerCluster(certParamMap map[string]string) error {
	if certParamMap["isManagerCluster"] != "true" {
		globalCAAndCertChainSecret, err := cp.getGlobalCASecretFromParentCluster()
		if err != nil {
			return err
		}
		if globalCAAndCertChainSecret == nil {
			log.Warnf("No data in global CA secret")
			return nil
		}
		cp.saveCertChain(globalCAAndCertChainSecret)
		return nil
	}

	log.Infof("detected management cluster, loading global CA from parent cluster")
	if err := cp.loadGlobalCACert(); err != nil {
		// 这里不返回错误，如果用户不传入global-ca，走自签证书逻辑，则不需要这一步
		log.Warnf("No global CA from parent cluster api: %v", err)
	}
	if err := cp.loadConfigMapFromParentCluster(); err != nil {
		log.Warnf("No user costom ConfigMap for signing certification： %v", err)
	}

	return nil
}

// handleLoadTargetClusterCert handles loading all certificates from cluster API secret
func (cp *CertPlugin) handleLoadTargetClusterCert(certParamMap map[string]string) error {
	if certParamMap["loadTargetClusterCert"] != "true" {
		return nil
	}

	log.Infof("load all cert from cluster api secret, which create by bke")
	if cp.namespace == "" {
		return errors.New("'namespace' is required when 'loadTargetClusterCert' is true")
	}
	certList := pkiutil.GetTargetClusterCertList()
	certList.SetPkiPath(cp.pkiPath)
	for _, cert := range certList {
		if err := cp.getCertFromSecret(cert.Name, cp.pkiPath); err != nil {
			return errors.Wrapf(err, "failed to get cert from namespace %q secret %q", cp.namespace, cert.Name)
		}
	}

	return nil
}

// handleGenerateCerts handles certificate generation
func (cp *CertPlugin) handleGenerateCerts(certParamMap map[string]string) error {
	if certParamMap["generate"] != "true" {
		return nil
	}

	log.Infof("generate certificates and keys,if ca.crt and ca.key exist,will generate other certs with ca.crt and ca.key")
	if cp.altNames == nil {
		cp.altNames = []string{}
	}
	if v, ok := certParamMap["altIPs"]; ok {
		altIPs := strings.Split(v, ",")
		cp.altNames = append(cp.altNames, altIPs...)
		log.Infof("add extra altIPs for generate certs: %v", altIPs)
	}
	if v, ok := certParamMap["altDNSNames"]; ok {
		altDNSNames := strings.Split(v, ",")
		cp.altNames = append(cp.altNames, altDNSNames...)
		log.Infof("add extra altDNSNames for generate certs: %v", altDNSNames)
	}

	if err := cp.generateCerts(); err != nil {
		return errors.Wrap(err, "failed to generate certs")
	}

	return nil
}

// handleGenerateKubeConfig handles kubeconfig generation
func (cp *CertPlugin) handleGenerateKubeConfig(certParamMap map[string]string) error {
	if certParamMap["generateKubeConfig"] != "true" {
		return nil
	}

	log.Debug("generate kubeConfig")
	serverPort := bkeinit.DefaultAPIBindPort
	nodeIP := "127.0.0.1"
	user := "root"
	if cp.currentNode != nil {
		if cp.currentNode.IsWorker() {
			log.Warn("current node is not master node, skip generate kubeconfig(admin.conf)")
		} else {
			serverPort = int(cp.bkeConfig.Cluster.APIServer.Port)
			if cp.currentNode.APIServer != nil && cp.currentNode.APIServer.Port != 0 {
				serverPort = int(cp.currentNode.APIServer.Port)
			}
			nodeIP = cp.currentNode.IP
			user = cp.currentNode.Username
		}
	}
	log.Debugf("apiserver port is %d", serverPort)

	scopes := strings.Split(certParamMap["localKubeConfigScope"], ",")
	log.Infof("generate kubeconfig for %v", scopes)
	if err := cp.loadKubeConfigFromClusterAPI(); err != nil {
		log.Warnf("No kubeconfigs from cluster api, need generate locally, err: %v", err)
	}

	for _, scope := range scopes {
		// 该方法创建的kubeconfig文件，只能用于当前节点，固定存储在/etc/kubernetes目录下
		kubeConfigGenerater := pkiutil.NewKubeConfigGenerater(cp.pkiPath, cp.clusterName, scope, strconv.Itoa(serverPort), nodeIP)
		if err := kubeConfigGenerater.Generate(); err != nil {
			return errors.Errorf("failed to generate local kubeconfig, err: %v", err)
		}
	}
	// cp /etc/kubernetes/admin.conf to /root/.kube/config
	if utils.ContainsString(scopes, "kubeconfig") {
		cp.copyAdminKubeConfig(user)
	}

	return nil
}

// handleUploadCerts handles uploading certificates to manager k8s as secret
func (cp *CertPlugin) handleUploadCerts(certParamMap map[string]string) error {
	if certParamMap["uploadCerts"] != "true" {
		return nil
	}

	log.Infof("upload all certs to manager k8s as secret")
	if cp.namespace == "" {
		log.Error("'namespace' is required when 'uploadCerts' is true")
		return errors.New("'namespace' is required when 'uploadCerts' is true")
	}
	if err := cp.uploadCerts(cp.namespace); err != nil {
		return errors.Wrap(err, "failed to upload certs")
	}

	return nil
}

// generateCerts generates all the certificates and keys necessary to run k8s
// If the CA certificate exists, use the existing CA certificate to generate other certificates
func (cp *CertPlugin) generateCerts() error {
	certList, err := cp.prepareCertList()
	if err != nil {
		return err
	}
	certList.SetPkiPath(cp.pkiPath)
	var lastCACert *pkiutil.BKECert
	for _, cert := range certList {
		if cert.CAName == "" {
			if err := pkiutil.GenerateCACert(cert); err != nil {
				return err
			}
			lastCACert = cert
		} else {
			if err := pkiutil.GenerateCertWithCA(cert, lastCACert); err != nil {
				return err
			}
		}
	}

	if err := pkiutil.GenerateRSACert(pkiutil.BKECertServiceAccount()); err != nil {
		return err
	}

	return nil
}

// uploadCerts uploads all the certificates and keys to the manager k8s, expect the CA cert
func (cp *CertPlugin) uploadCerts(nameSpace string) error {
	errInfo := "failed to upload cert"
	certList := pkiutil.GetCertsWithoutCA()
	certList.SetPkiPath(cp.pkiPath)
	for _, cert := range certList {
		if err := pkiutil.CertExists(cert); err != nil {
			return errors.Wrapf(err, "%s %q", errInfo, cert.Name)
		}
	}
	for _, cert := range certList {
		if err := cp.uploadCertToSecret(cert, nameSpace); err != nil {
			return errors.Wrapf(err, "%s %q", errInfo, cert.Name)
		}
	}
	return nil
}

func (cp *CertPlugin) getCertFromSecret(name, saveTo string) error {
	certSecret := &corev1.Secret{}

	certName := fmt.Sprintf("%s-%s", cp.clusterName, name)

	log.Debugf("get cert %q from secret %s", name, cp.namespace+"/"+certName)

	err := cp.k8sClient.Get(context.Background(), client.ObjectKey{Namespace: cp.namespace, Name: certName}, certSecret)
	if err != nil {
		return err
	}

	if err := pkiutil.StoreClusterAPICert(certSecret, saveTo); err != nil {
		return err
	}
	return nil
}

func (cp *CertPlugin) uploadCertToSecret(certSpec *pkiutil.BKECert, namespace string) error {
	return pkiutil.UploadBKECertToClusterAPI(cp.k8sClient, certSpec, namespace, cp.clusterName)
}

// prepareCertList returns a pkiutil.Certificates object
// fill each certificate the AltNames fields from the kubeadm config and node.json
func (cp *CertPlugin) prepareCertList() (pkiutil.Certificates, error) {
	certList := pkiutil.GetDefaultCertList()

	if cp.bkeConfig == nil {
		return certList, nil
	}

	for _, cert := range certList {
		switch cert.BaseName {
		case pkiutil.APIServerCertAndKeyBaseName:
			altNames, err := pkiutil.GetAPIServerCertAltNamesFromBkeConfig(cp.bkeConfig)
			if err != nil {
				return nil, errors.Wrapf(err, "failed to get alt names from bke config")
			}
			cert.Config.AltNames.DNSNames = append(cert.Config.AltNames.DNSNames, altNames.DNSNames...)
			cert.Config.AltNames.IPs = append(cert.Config.AltNames.IPs, altNames.IPs...)
			if err := pkiutil.AppendSANsToAltNames(&cert.Config.AltNames, cp.altNames, cert.BaseName); err != nil {
				return nil, errors.Wrapf(err, "failed to append alt names to %q", cert.BaseName)
			}
		case pkiutil.EtcdServerCertAndKeyBaseName:
			altnames, err := pkiutil.GetEtcdCertAltNamesFromBkeConfig(cp.bkeConfig, true)
			if err != nil {
				return nil, errors.Wrapf(err, "failed to get alt names from bke config")
			}
			cert.Config.AltNames.DNSNames = append(cert.Config.AltNames.DNSNames, altnames.DNSNames...)
			cert.Config.AltNames.IPs = append(cert.Config.AltNames.IPs, altnames.IPs...)
			if err := pkiutil.AppendSANsToAltNames(&cert.Config.AltNames, cp.altNames, cert.BaseName); err != nil {
				return nil, errors.Wrapf(err, "failed to append alt names to %q", cert.BaseName)
			}
		case pkiutil.EtcdPeerCertAndKeyBaseName:
			altnames, err := pkiutil.GetEtcdCertAltNamesFromBkeConfig(cp.bkeConfig, true)
			if err != nil {
				return nil, errors.Wrapf(err, "failed to get alt names from bke config")
			}
			cert.Config.AltNames.DNSNames = append(cert.Config.AltNames.DNSNames, altnames.DNSNames...)
			cert.Config.AltNames.IPs = append(cert.Config.AltNames.IPs, altnames.IPs...)
			if err := pkiutil.AppendSANsToAltNames(&cert.Config.AltNames, cp.altNames, cert.BaseName); err != nil {
				return nil, errors.Wrapf(err, "failed to append alt names to %q", cert.BaseName)
			}
		}
	}

	return certList, nil
}

// splitNameSpaceName split name space and name
func splitNameSpaceName(nn string) (string, []string, error) {
	ns := strings.Split(nn, ":")
	if len(ns) != 2 {
		return "", nil, errors.New("invalid namespace:name format")
	}
	return ns[0], strings.Split(ns[1], ","), nil
}

// copyAdminKubeConfig copy admin kube config to user's home dir and root's home dir
func (cp *CertPlugin) copyAdminKubeConfig(user string) {
	// ignore error
	rootDir := "/root/.kube"
	configDir := "/root/.kube"

	if user != "root" {
		configDir = fmt.Sprintf("/home/%s/.kube", user)
	}

	cmd := fmt.Sprintf("cp -f /etc/kubernetes/admin.conf %s/config", configDir)

	if configDir == rootDir && !utils.Exists(configDir) {
		err := os.MkdirAll(configDir, pkiutil.DirDefaultPermission)
		if err != nil {
			log.Warnf("(ignore) failed to mkdir %s, err: %v", rootDir, err)
		}
	} else {
		err := os.MkdirAll(configDir, pkiutil.DirDefaultPermission)
		if err != nil {
			log.Warnf("(ignore) failed to mkdir %s, err: %v", configDir, err)
		}
		err = os.MkdirAll(rootDir, pkiutil.DirDefaultPermission)
		if err != nil {
			log.Warnf("(ignore) failed to mkdir %s, err: %v", rootDir, err)
		}
		cmd = cmd + fmt.Sprintf(" && cp -f /etc/kubernetes/admin.conf %s/config", rootDir)
		cmd = cmd + fmt.Sprintf(" && chown -R %s:%s %s", user, user, configDir)
	}

	// todo 合并到一个文件中并设置kubectl context
	out, err := cp.exec.ExecuteCommandWithOutput("/bin/sh", "-c", cmd)
	if err != nil {
		log.Warnf("(ignore) failed to cp /etc/kubernetes/admin.conf, output: %s, error: %v", out, err)
	}
}

// loadGlobalCACert loads the global CA from the parent cluster and saves it to the local filesystem
func (cp *CertPlugin) loadGlobalCACert() error {
	globalCAAndCertChainSecret, err := cp.getGlobalCASecretFromParentCluster()
	if err != nil {
		return err
	}
	if globalCAAndCertChainSecret == nil {
		log.Warnf("No data in global CA secret")
		return nil
	}

	certBytes, keyBytes, err := cp.validateGlobalCASecretData(globalCAAndCertChainSecret)
	if err != nil {
		log.Errorf("failed to validate global CA secret: %v", err)
		return err
	}
	if certBytes == nil || keyBytes == nil {
		log.Infof("No certBytes or keyBytes in global CA secret")
		return nil
	}

	cert, key, err := cp.parseGlobalCACertAndKey(certBytes, keyBytes)
	if err != nil {
		return err
	}

	if err := cp.saveGlobalCACertAndKey(cert, key); err != nil {
		return err
	}

	cp.saveCertChain(globalCAAndCertChainSecret)
	return nil
}

// getGlobalCASecretFromParentCluster gets the global CA Secret from the parent cluster
func (cp *CertPlugin) getGlobalCASecretFromParentCluster() (*corev1.Secret, error) {
	globalCASecret := &corev1.Secret{}
	secretNamespace := utils.GlobalCANamespace
	secretName := utils.GlobalCASecretName

	log.Debugf("loading global CA from parent cluster secret %s/%s", secretNamespace, secretName)

	err := cp.k8sClient.Get(
		context.Background(),
		client.ObjectKey{Namespace: secretNamespace, Name: secretName},
		globalCASecret,
	)
	if err != nil {
		if apierrors.IsNotFound(err) {
			log.Infof("global CA secret %s/%s not in parent cluster", secretNamespace, secretName)
			return nil, nil
		}
		return nil, errors.Wrapf(err, "failed to get global CA secret %s/%s from parent cluster", secretNamespace, secretName)
	}
	return globalCASecret, nil
}

// validateGlobalCASecretData validates whether the global CA Secret data is valid
func (cp *CertPlugin) validateGlobalCASecretData(secret *corev1.Secret) ([]byte, []byte, error) {
	secretNamespace := utils.GlobalCANamespace
	secretName := utils.GlobalCASecretName

	if secret.Data == nil {
		log.Warnf("global CA secret %s/%s has no data", secretNamespace, secretName)
		return nil, nil, nil
	}

	certBytes, hasCert := secret.Data[pkiutil.TLSCrtDataName]
	keyBytes, hasKey := secret.Data[pkiutil.TLSKeyDataName]

	if !hasCert || !hasKey {
		log.Warnf("global CA secret %s/%s missing certificate or key data", secretNamespace, secretName)
		return nil, nil, nil
	}

	if len(certBytes) == 0 || len(keyBytes) == 0 {
		log.Warnf("global CA secret %s/%s has empty data", secretNamespace, secretName)
		return nil, nil, nil
	}

	return certBytes, keyBytes, nil
}

// parseGlobalCACertAndKey parses the global CA certificate and key
func (cp *CertPlugin) parseGlobalCACertAndKey(certBytes, keyBytes []byte) (*x509.Certificate, *rsa.PrivateKey, error) {
	certs, err := pkiutil.ParseCertsPEM(certBytes)
	if err != nil {
		return nil, nil, errors.Wrap(err, "failed to parse global CA certificate")
	}

	key, err := pkiutil.ParsePrivateKeyPEM(keyBytes)
	if err != nil {
		return nil, nil, errors.Wrap(err, "failed to parse global CA key")
	}

	return certs[0], key, nil
}

// saveGlobalCACertAndKey saves the global CA certificate and key to the local filesystem
func (cp *CertPlugin) saveGlobalCACertAndKey(cert *x509.Certificate, key *rsa.PrivateKey) error {
	globalCACert := &pkiutil.BKECert{
		Name:     "global-ca",
		BaseName: pkiutil.GlobalCACertAndKeyBaseName,
		IsCA:     true,
		Config:   pkiutil.CertConfig{},
		PkiPath:  cp.pkiPath,
	}

	if err := pkiutil.WriteCertAndKey(globalCACert, cert, key); err != nil {
		return errors.Wrap(err, "failed to write global CA certificate and key")
	}
	return nil
}

// saveCertChain saves the certificate chain to local filesystem. If the chain exists in the Secret,
// it gets the CA cert from cluster CA secret and merges them together
func (cp *CertPlugin) saveCertChain(secret *corev1.Secret) {
	if secret.Data == nil {
		log.Infof("global CA secret %s/%s has no data for cert chain", secret.Namespace, secret.Name)
		return
	}

	chainBytes, hasChain := secret.Data[pkiutil.ChainCrtDataName]
	if !hasChain || len(chainBytes) == 0 {
		log.Infof("global CA secret %s/%s missing chain data", secret.Namespace, secret.Name)
		return
	}

	caCertBytes, err := cp.getCACertFromClusterSecret()
	if err != nil {
		log.Warnf("failed to get CA cert from cluster secret: %v", err)
		return
	}

	chainCerts, err := cp.parseChainCerts(chainBytes)
	if err != nil {
		log.Warnf("failed to parse certificate chain: %v", err)
		return
	}

	allCerts, err := cp.mergeCertChain(caCertBytes, chainBytes)
	if err != nil {
		log.Warnf("failed to merge certificate chain: %v", err)
		return
	}

	chainPath := filepath.Join(cp.pkiPath, pkiutil.CertChainFileName)
	caChainPath := filepath.Join(cp.pkiPath, CertCAAndChainFileName)

	if err := cp.writeCertChainToFile(chainPath, chainCerts); err != nil {
		log.Warnf("failed to write chain only file: %v", err)
	}

	if err := cp.writeCertChainToFile(caChainPath, allCerts); err != nil {
		log.Warnf("failed to write CA and chain file: %v", err)
		return
	}
}

// getCACertFromClusterSecret gets the CA certificate from the cluster CA secret
func (cp *CertPlugin) getCACertFromClusterSecret() ([]byte, error) {
	if cp.clusterName == "" || cp.namespace == "" {
		return nil, errors.New("clusterName and namespace are required to get CA cert")
	}

	caSecretName := fmt.Sprintf("%s-%s", cp.clusterName, pkiutil.CACertAndKeyBaseName)
	caSecret := &corev1.Secret{}

	log.Debugf("get CA cert from secret %s/%s", cp.namespace, caSecretName)

	err := cp.k8sClient.Get(context.Background(), client.ObjectKey{Namespace: cp.namespace, Name: caSecretName}, caSecret)
	if err != nil {
		return nil, errors.Wrapf(err, "failed to get CA secret %s/%s", cp.namespace, caSecretName)
	}

	if caSecret.Data == nil {
		return nil, errors.Errorf("CA secret %s/%s has no data", cp.namespace, caSecretName)
	}

	caCertBytes, hasCert := caSecret.Data[pkiutil.TLSCrtDataName]
	if !hasCert || len(caCertBytes) == 0 {
		return nil, errors.Errorf("CA secret %s/%s missing tls.crt data", cp.namespace, caSecretName)
	}

	return caCertBytes, nil
}

// parseChainCerts parses the certificate chain byte array into a certificate list
func (cp *CertPlugin) parseChainCerts(chainBytes []byte) ([]*x509.Certificate, error) {
	chainCerts, err := pkiutil.ParseCertsPEM(chainBytes)
	if err != nil {
		return nil, errors.Wrap(err, "failed to parse certificate chain")
	}
	return chainCerts, nil
}

// mergeCertChain merges the CA certificate and certificate chain
func (cp *CertPlugin) mergeCertChain(caCertBytes, chainBytes []byte) ([]*x509.Certificate, error) {
	caCerts, err := pkiutil.ParseCertsPEM(caCertBytes)
	if err != nil {
		return nil, errors.Wrap(err, "failed to parse CA certificate")
	}

	chainCerts, err := pkiutil.ParseCertsPEM(chainBytes)
	if err != nil {
		return nil, errors.Wrap(err, "failed to parse certificate chain")
	}

	allCerts := append(caCerts, chainCerts...)
	return allCerts, nil
}

// writeCertChainToFile writes the certificate chain to the specified file path
func (cp *CertPlugin) writeCertChainToFile(filePath string, certs []*x509.Certificate) error {
	if !utils.Exists(cp.pkiPath) {
		if err := os.MkdirAll(cp.pkiPath, pkiutil.DirDefaultPermission); err != nil {
			return errors.Wrapf(err, "failed to create directory %s", cp.pkiPath)
		}
	}

	chainPEM := cp.encodeCertsToPEM(certs)
	if err := os.WriteFile(filePath, chainPEM, pkiutil.FileDefaultPermission); err != nil {
		return errors.Wrapf(err, "failed to write certificate chain to %s", filePath)
	}
	log.Infof("saved certificate chain to %s", filePath)
	return nil
}

// encodeCertsToPEM encodes the certificate list to PEM format
func (cp *CertPlugin) encodeCertsToPEM(certs []*x509.Certificate) []byte {
	if len(certs) == 0 {
		return nil
	}
	chainPEM := pkiutil.EncodeCertToPEM(certs[0])
	for i := 1; i < len(certs); i++ {
		chainPEM = append(chainPEM, pkiutil.EncodeCertToPEM(certs[i])...)
	}
	return chainPEM
}

// loadConfigMapFromParentCluster load config from cluster api and save locally
func (cp *CertPlugin) loadConfigMapFromParentCluster() error {
	log.Infof("loading cert config ConfigMap %s/%s from parent cluster", pkiutil.CertConfigMapNamespace, pkiutil.CertConfigMapName)
	cm := &corev1.ConfigMap{}
	err := cp.k8sClient.Get(
		context.Background(),
		client.ObjectKey{Namespace: pkiutil.CertConfigMapNamespace, Name: pkiutil.CertConfigMapName},
		cm,
	)
	if err != nil {
		if apierrors.IsNotFound(err) {
			log.Infof("ConfigMap %s/%s not found in parent cluster", pkiutil.CertConfigMapNamespace, pkiutil.CertConfigMapName)
			return nil
		}
		log.Infof("get ConfigMap %s/%s from parent cluster", pkiutil.CertConfigMapNamespace, pkiutil.CertConfigMapName)
		return err
	}
	if len(cm.Data) == 0 {
		log.Infof("ConfigMap %s/%s has no data, nothing to write", pkiutil.CertConfigMapNamespace, pkiutil.CertConfigMapName)
		return nil
	}
	if err := os.MkdirAll(pkiutil.CertConfigDir, pkiutil.DirDefaultPermission); err != nil {
		return errors.Wrapf(err, "mkdir %s", pkiutil.CertConfigDir)
	}
	written := 0
	for name, content := range cm.Data {
		if !strings.HasSuffix(name, ".json") {
			log.Debugf("skip non-json entry %s in ConfigMap", name)
			continue
		}
		path := filepath.Join(pkiutil.CertConfigDir, name)
		if err := os.WriteFile(path, []byte(content), pkiutil.FileDefaultPermission); err != nil {
			log.Warnf("write file %s failed: %v", path, err)
			continue
		}
		written++
	}
	if written == 0 {
		log.Infof("no json entries written from ConfigMap %s/%s", pkiutil.CertConfigMapNamespace, pkiutil.CertConfigMapName)
	}
	return nil
}

// loadKubeConfigFromClusterAPI load user custom csr and signing policy config from cluster api
func (cp *CertPlugin) loadKubeConfigFromClusterAPI() error {
	certList := pkiutil.GetKubeConfigs()
	for i, cert := range certList {
		if cert.Name == "kubeconfig" {
			certList[i].Name = "admin"
		}
		if err := cp.getCertFromSecret(cert.Name, cert.PkiPath); err != nil {
			log.Errorf("failed to get cert from namespace %q secret %q", cp.namespace, cert.Name)
			return err
		}
	}
	return nil
}
