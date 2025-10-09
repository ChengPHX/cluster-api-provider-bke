package certs

import (
	"context"
	"fmt"
	"os"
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
			Default:     "kubeconfig",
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
		"loadGlobalCACert": {
			Key:         "loadGlobalCACert",
			Value:       "true,false",
			Required:    false,
			Default:     "false",
			Description: "whether the global ca needs to be loaded",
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

	// loadCACert has highest priority
	if certParamMap["loadCACert"] == "true" {
		if certParamMap["caCertNames"] == "" {
			log.Error("caCertNames is required when loadCACert is true")
			return nil, errors.New("caCertNames is required when loadCACert is true")
		}

		caCertNames := strings.Split(certParamMap["caCertNames"], ",")
		if cp.clusterName == "" || cp.namespace == "" {
			log.Error("clusterName and namespace are required when caCertNames is not empty")
			return nil, errors.New("clusterName and namespace are required when caCertNames is not empty")
		}

		log.Infof("load CA cert from cluster api secret")
		// get CA cert from cluster api secret
		for _, secretName := range caCertNames {
			if err := cp.getCertFromSecret(secretName, cp.pkiPath); err != nil {
				log.Debug(err)
				return nil, errors.Wrapf(err, "failed to get CA cert from namespace %q secret %q", cp.namespace, secretName)
			}
		}

	}

	if certParamMap["loadAdminKubeconfig"] == "true" {
		log.Infof("load admin kubeconfig from cluster api secret")
		if cp.namespace == "" {
			log.Error("'namespace' is required when 'loadAdminKubeconfig' is true")
			return nil, errors.New("'namespace' is required when 'loadAdminKubeconfig' is true")
		}
		// get kubeconfig from cluster api secret，该kubeconfig是集群的入口
		if err := cp.getCertFromSecret("kubeconfig", pkiutil.KubernetesDir); err != nil {
			log.Debug(err)
			return nil, errors.Wrapf(err, "failed to get kubeConfig from namespace %q secret %q", cp.namespace, "kubeconfig")
		}

		if cp.currentNode != nil {
			cp.copyAdminKubeConfig(cp.currentNode.Username)
		} else {
			cp.copyAdminKubeConfig("root")
		}
	}

	// 如果是管理集群，需要从上级集群获取全局 CA 并保存到本地文件系统
	if certParamMap["loadGlobalCACert"] == "true" {
		log.Infof("detected management cluster, loading global CA from parent cluster")
		if err := cp.loadGlobalCACert(); err != nil {
			// 这里不返回错误，如果用户不传入global-ca，走自签证书逻辑，则不需要这一步
			log.Warnf("failed to load global CA from parent cluster: %v", err)
		}
	}

	if certParamMap["loadTargetClusterCert"] == "true" {
		log.Infof("load all cert from cluster api secret, which create by bke")
		if cp.namespace == "" {
			return nil, errors.New("'namespace' is required when 'loadTargetClusterCert' is true")
		}
		certList := pkiutil.GetTargetClusterCertList()
		certList.SetPkiPath(cp.pkiPath)
		for _, cert := range certList {
			if err := cp.getCertFromSecret(cert.Name, cp.pkiPath); err != nil {
				return nil, errors.Wrapf(err, "failed to get cert from namespace %q secret %q", cp.namespace, cert.Name)
			}
		}
	}

	// generateCerts func will truncate the existing cert and generate new cert except CA cert
	if certParamMap["generate"] == "true" {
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
			return nil, errors.Wrap(err, "failed to generate certs")
		}
	}

	// 该方法创建的kubeconfig文件，只能用于当前节点，固定存储在/etc/kubernetes目录下
	if certParamMap["generateKubeConfig"] == "true" {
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
		for _, scope := range scopes {
			// 该方法创建的kubeconfig文件，只能用于当前节点，固定存储在/etc/kubernetes目录下
			kubeConfigGenerater := pkiutil.NewKubeConfigGenerater(cp.pkiPath, cp.clusterName, scope, strconv.Itoa(serverPort), nodeIP)
			if err := kubeConfigGenerater.Generate(); err != nil {
				return nil, errors.Errorf("failed to generate local kubeconfig, err: %v", err)
			}
		}
		// cp /etc/kubernetes/pki/admin.conf to /root/.kube/config
		if utils.ContainsString(scopes, "kubeconfig") {
			cp.copyAdminKubeConfig(user)
		}
	}

	// 弃用但保留，现在证书都是通过bke管理创建
	if certParamMap["uploadCerts"] == "true" {
		log.Infof("upload all certs to manager k8s as secret")
		if cp.namespace == "" {
			log.Error("'namespace' is required when 'uploadCerts' is true")
			return nil, errors.New("'namespace' is required when 'uploadCerts' is true")
		}
		if err := cp.uploadCerts(cp.namespace); err != nil {
			return nil, errors.Wrap(err, "failed to upload certs")
		}
	}
	return nil, nil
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

// loadGlobalCACert 从上级集群加载全局 CA 并保存到本地文件系统
func (cp *CertPlugin) loadGlobalCACert() error {
	// 从上级集群获取全局 CA
	globalCASecret := &corev1.Secret{}

	log.Debugf("loading global CA from parent cluster secret %s/%s", utils.GlobalCANamespace, utils.GlobalCASecretName)

	err := cp.k8sClient.Get(context.Background(), client.ObjectKey{Namespace: utils.GlobalCANamespace, Name: utils.GlobalCASecretName}, globalCASecret)
	if err != nil {
		if apierrors.IsNotFound(err) {
			log.Infof("global CA secret %s/%s not found in parent cluster, skipping", utils.GlobalCANamespace, utils.GlobalCASecretName)
			return nil
		}
		return errors.Wrapf(err, "failed to get global CA secret %s/%s from parent cluster", utils.GlobalCANamespace, utils.GlobalCASecretName)
	}

	// 验证 Secret 数据
	if globalCASecret.Data == nil {
		log.Warnf("global CA secret %s/%s has no data", utils.GlobalCANamespace, utils.GlobalCASecretName)
		return nil
	}

	crtBytes, hasCert := globalCASecret.Data[pkiutil.TLSCrtDataName]
	keyBytes, hasKey := globalCASecret.Data[pkiutil.TLSKeyDataName]

	if !hasCert || !hasKey {
		log.Warnf("global CA secret %s/%s missing certificate or key data", utils.GlobalCANamespace, utils.GlobalCASecretName)
		return nil
	}

	if len(crtBytes) == 0 || len(keyBytes) == 0 {
		log.Warnf("global CA secret %s/%s has empty certificate or key data", utils.GlobalCANamespace, utils.GlobalCASecretName)
		return nil
	}

	certs, err := pkiutil.ParseCertsPEM(crtBytes)
	if err != nil {
		return err
	}

	key, err := pkiutil.ParsePrivateKeyPEM(keyBytes)
	if err != nil {
		return err
	}

	globalCACert := &pkiutil.BKECert{
		Name:     "global-ca",
		BaseName: pkiutil.GlobalCACertAndKeyBaseName,
		IsCA:     true,
		Config:   pkiutil.CertConfig{},
	}

	err = pkiutil.WriteCertAndKey(globalCACert, certs[0], key)
	if err != nil {
		return err
	}
	return nil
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
		err := os.MkdirAll(configDir, 0755)
		if err != nil {
			log.Warnf("(ignore) failed to mkdir %s, err: %v", rootDir, err)
		}
	} else {
		err := os.MkdirAll(configDir, 0755)
		if err != nil {
			log.Warnf("(ignore) failed to mkdir %s, err: %v", configDir, err)
		}
		err = os.MkdirAll(rootDir, 0755)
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
