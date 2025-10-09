package certs

import (
	"context"
	"crypto/x509"
	"fmt"
	"reflect"
	"strings"
	"time"

	"github.com/pkg/errors"
	"go.uber.org/zap"
	agentutils "gopkg.openfuyao.cn/bkeagent/utils"
	"gopkg.openfuyao.cn/bkeagent/utils/pkiutil"
	bkenode "gopkg.openfuyao.cn/bkecommon/cluster/node"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/tools/clientcmd"
	"sigs.k8s.io/cluster-api/util"
	"sigs.k8s.io/cluster-api/util/kubeconfig"
	"sigs.k8s.io/controller-runtime/pkg/client"

	bkev1beta1 "gopkg.openfuyao.cn/cluster-api-provider-bke/api/v1beta1"
	"gopkg.openfuyao.cn/cluster-api-provider-bke/utils"
	"gopkg.openfuyao.cn/cluster-api-provider-bke/utils/constant"
	"gopkg.openfuyao.cn/cluster-api-provider-bke/utils/log"
)

const (
	// TLSKeyDataName is the key used to store a TLS private key in the secret's data field.
	TLSKeyDataName = "tls.key"

	// TLSCrtDataName is the key used to store a TLS certificate in the secret's data field.
	TLSCrtDataName     = "tls.crt"
	GlobalCANamespace  = "kube-system"
	GlobalCASecretName = "global-ca"
)

type BKEKubernetesCertGenerator struct {
	certNamespace   string
	certClusterName string

	bkeCluster *bkev1beta1.BKECluster
	client     client.Client
	ctx        context.Context

	bkeCerts              pkiutil.Certificates
	caCertificatesContent map[string]map[string][]byte
	certificatesContent   map[string]map[string][]byte
	log                   *zap.SugaredLogger

	kubeConfigEndpoint   string
	needCreateKubeConfig bool
	isUserCustomCA       bool
}

func NewKubernetesCertGenerator(ctx context.Context, client client.Client, bkeCluster *bkev1beta1.BKECluster) *BKEKubernetesCertGenerator {
	return &BKEKubernetesCertGenerator{
		certNamespace:        bkeCluster.Namespace,
		certClusterName:      bkeCluster.Name,
		bkeCluster:           bkeCluster,
		client:               client,
		ctx:                  ctx,
		log:                  log.Named("certsGenerator").Named(utils.ClientObjNS(bkeCluster)),
		needCreateKubeConfig: true,
		kubeConfigEndpoint:   bkeCluster.Spec.ControlPlaneEndpoint.String(),
	}
}

func (k *BKEKubernetesCertGenerator) ConfigKubeConfig(endpoint string) {
	k.needCreateKubeConfig = true
	if endpoint == "" {
		k.kubeConfigEndpoint = k.bkeCluster.Spec.ControlPlaneEndpoint.String()
		return
	}
	k.kubeConfigEndpoint = endpoint
}

// LookUpOrGenerate generate kubernetes certs,exclude sa cert and kubeconfig
func (k *BKEKubernetesCertGenerator) LookUpOrGenerate() error {

	// 不管对于引导节点还是管理集群，直接加载对应的global-ca
	globalCASecret, err := k.LoadGlobalCA()
	if err != nil {
		return err
	}

	// 如果找到了用户提供的全局 CA，则使用它；否则使用自签名 CA
	if globalCASecret != nil {
		k.fillInCertificateContent(globalCASecret[TLSCrtDataName], globalCASecret[TLSKeyDataName], GlobalCASecretName, true)
		k.SetCertsCAName()
	}

	if err := k.prepareBkeCerts(false); err != nil {
		return err
	}
	var needCreateSecret = false
	// 生成ca证书，以及其他证书
	for _, cert := range k.bkeCerts {

		exit, err := k.lookup(cert)
		if err != nil {
			return err
		}
		if exit {
			continue
		}

		k.log.Infof("generate cert %q, and save to secret %s/%s ", cert.Name, k.certNamespace, NewCertSecretName(k.certClusterName, cert.Name))
		needCreateSecret = true
		if cert.CAName != "" {
			if err := k.generateCertAndKeyWithCA(cert, cert.IsCA); err != nil {
				return err
			}
			continue
		}
		// 要确保生成CA证书是第一步，原本写死所以第一个循环一定在这执行
		if err := k.generateCACertAndKey(cert); err != nil {
			return err
		}
	}

	// 生成sa证书
	saCert := pkiutil.BKECertServiceAccount()
	exit, err := k.lookup(saCert)
	if err != nil {
		return err
	}
	if !exit {
		needCreateSecret = true
		if err := k.generateSAKeyAndPublicKey(pkiutil.BKECertServiceAccount()); err != nil {
			return err
		}
	}

	// 创建secret
	if needCreateSecret {
		return k.createCertificateSecrets()
	}
	return nil
}

func (k *BKEKubernetesCertGenerator) NeedGenerate() (bool, error) {
	bkeCerts := pkiutil.GetDefaultCertList()
	bkeCerts = append(bkeCerts, pkiutil.BKEAdminKubeConfig())
	for _, cert := range bkeCerts {
		exit, err := k.lookup(cert)
		if err != nil {
			return false, err
		}
		if !exit {
			return true, nil
		}
	}
	return false, nil
}

// prepareBkeCerts appends alternative names and IPs to the API server and etcd server certificates.
func (k *BKEKubernetesCertGenerator) prepareBkeCerts(isVerify bool) error {

	if k.isUserCustomCA {
		// 在pkiutil定义新的生成证书的函数
		k.bkeCerts = pkiutil.GetDefaultCertList()

	} else {
		// Get the list of certificates without the CA certificate if isVerify is true,
		// otherwise get the default certificate list.
		if isVerify {
			k.bkeCerts = pkiutil.GetCertsWithoutCA()
		} else {
			k.bkeCerts = pkiutil.GetDefaultCertList()
		}
	}

	// Append the BKE admin kubeconfig certificate if needed.
	if k.needCreateKubeConfig {
		k.bkeCerts = append(k.bkeCerts, pkiutil.BKEAdminKubeConfig())
	}

	// If there is no BKE cluster, return early.
	if k.bkeCluster == nil {
		return nil
	}

	bkeConfig := k.bkeCluster.Spec.ClusterConfig
	extraAltNames := k.getExtraAltNames()
	var err error
	for _, cert := range k.bkeCerts {
		switch cert.BaseName {
		case pkiutil.APIServerCertAndKeyBaseName:
			altNames, err := pkiutil.GetAPIServerCertAltNamesFromBkeConfig(bkeConfig)
			if err != nil {
				return errors.Wrapf(err, "failed to get alt names from bke config")
			}
			cert.Config.AltNames.DNSNames = append(cert.Config.AltNames.DNSNames, altNames.DNSNames...)
			cert.Config.AltNames.IPs = append(cert.Config.AltNames.IPs, altNames.IPs...)
			err = pkiutil.AppendSANsToAltNames(&cert.Config.AltNames, extraAltNames, cert.BaseName)
		case pkiutil.EtcdServerCertAndKeyBaseName:
			altnames, err := pkiutil.GetEtcdCertAltNamesFromBkeConfig(bkeConfig, true)
			if err != nil {
				return errors.Wrapf(err, "failed to get alt names from bke config")
			}
			cert.Config.AltNames.DNSNames = append(cert.Config.AltNames.DNSNames, altnames.DNSNames...)
			cert.Config.AltNames.IPs = append(cert.Config.AltNames.IPs, altnames.IPs...)
			err = pkiutil.AppendSANsToAltNames(&cert.Config.AltNames, extraAltNames, cert.BaseName)
		case pkiutil.EtcdPeerCertAndKeyBaseName:
			altnames, err := pkiutil.GetEtcdCertAltNamesFromBkeConfig(bkeConfig, false)
			if err != nil {
				return errors.Wrapf(err, "failed to get alt names from bke config")
			}
			cert.Config.AltNames.DNSNames = append(cert.Config.AltNames.DNSNames, altnames.DNSNames...)
			cert.Config.AltNames.IPs = append(cert.Config.AltNames.IPs, altnames.IPs...)
			err = pkiutil.AppendSANsToAltNames(&cert.Config.AltNames, extraAltNames, cert.BaseName)
		}
		if err != nil {
			return errors.Wrapf(err, "failed to append alt names to %q", cert.BaseName)
		}
	}
	return nil
}

func (k *BKEKubernetesCertGenerator) getExtraAltNames() []string {
	var extraAltNames []string
	if k.bkeCluster.Spec.ControlPlaneEndpoint.IsValid() {
		extraAltNames = append(extraAltNames, k.bkeCluster.Spec.ControlPlaneEndpoint.Host)
	}
	return extraAltNames
}

// fillInCertificateContent fills in the certificate content
func (k *BKEKubernetesCertGenerator) fillInCertificateContent(crtBytes, keyBytes []byte, certName string, isCA bool) {
	data := map[string][]byte{
		TLSCrtDataName: crtBytes,
		TLSKeyDataName: keyBytes,
	}
	if isCA {
		if k.caCertificatesContent == nil {
			k.caCertificatesContent = make(map[string]map[string][]byte)
		}
		k.caCertificatesContent[certName] = data
		return
	}

	if k.certificatesContent == nil {
		k.certificatesContent = make(map[string]map[string][]byte)
	}
	k.certificatesContent[certName] = data
}

func (k *BKEKubernetesCertGenerator) lookup(cert *pkiutil.BKECert) (bool, error) {
	secretName := NewCertSecretName(k.certClusterName, cert.Name)
	secret := &corev1.Secret{}
	err := k.client.Get(k.ctx, types.NamespacedName{Namespace: k.certNamespace, Name: secretName}, secret)
	if err != nil {
		if apierrors.IsNotFound(err) {
			return false, nil
		}
		return false, err
	}
	if cert.Name == pkiutil.BKEAdminKubeConfig().Name && IsHACluster(k.bkeCluster) {
		if secret.Data["ha"] == nil {
			return false, nil
		}
	}
	return true, nil
}

func (k *BKEKubernetesCertGenerator) loadCaCertContent() error {
	bkeCaCerts := pkiutil.Certificates{
		pkiutil.BKECertRootCA(),
		pkiutil.BKECertEtcdCA(),
		pkiutil.BKECertFrontProxyCA(),
	}
	for _, cert := range bkeCaCerts {
		secretName := NewCertSecretName(k.certClusterName, cert.Name)
		secret := &corev1.Secret{}
		if err := k.client.Get(k.ctx, types.NamespacedName{Namespace: k.certNamespace, Name: secretName}, secret); err != nil {
			if apierrors.IsNotFound(err) {
				k.log.Debugf("secret %s/%s not found", k.certNamespace, secretName)
				continue
			}
			return err

		}
		k.fillInCertificateContent(secret.Data[TLSCrtDataName], secret.Data[TLSKeyDataName], cert.Name, true)
	}
	return nil
}

// createCertificateSecrets creates the certificate secrets
func (k *BKEKubernetesCertGenerator) createCertificateSecrets() error {
	// 将ca证书信息转移到certificatesContent中，方便后续统一创建
	for certName, data := range k.caCertificatesContent {
		k.fillInCertificateContent(data[TLSCrtDataName], data[TLSKeyDataName], certName, false)
	}

	for certName, data := range k.certificatesContent {
		secretName := NewCertSecretName(k.certClusterName, certName)
		secret := &corev1.Secret{
			ObjectMeta: metav1.ObjectMeta{
				Name:      secretName,
				Namespace: k.certNamespace,
			},
			Data: data,
			Type: agentutils.BKESecretType,
		}
		controllerRef := metav1.NewControllerRef(k.bkeCluster, k.bkeCluster.GroupVersionKind())
		secret.SetOwnerReferences([]metav1.OwnerReference{*controllerRef})

		if err := k.client.Create(k.ctx, secret); err != nil {
			if apierrors.IsAlreadyExists(err) {
				if err := k.client.Delete(k.ctx, secret); err != nil {
					return errors.Errorf("failed to delete secret %q: %v", utils.ClientObjNS(secret), err)
				}
				if err := k.client.Create(k.ctx, secret); err != nil {
					return errors.Errorf("failed to create secret %q: %v", utils.ClientObjNS(secret), err)
				}
			}
			k.log.Errorf("failed to create secret %q: %v", utils.ClientObjNS(secret), err)
		}
	}

	//最后创建kubeconfig
	if k.needCreateKubeConfig {
		if err := k.GenerateKubeConfig(k.kubeConfigEndpoint); err != nil {
			return errors.Errorf("failed to create kubeconfig secret: %v", err)
		}
	}

	return nil
}

// generateCACertAndKey generates a CA certificate and key.
func (k *BKEKubernetesCertGenerator) generateCACertAndKey(caCert *pkiutil.BKECert) error {
	if caCert.Name == pkiutil.BKEAdminKubeConfig().Name {
		return nil
	}
	crt, key, err := pkiutil.NewCertificateAuthority(caCert)
	if err != nil {
		return errors.Errorf("failed to generate CA cert and key: %v", err)
	}
	k.fillInCertificateContent(pkiutil.EncodeCertToPEM(crt), pkiutil.EncodeKeyToPEM(key), caCert.Name, true)
	return nil
}

// generateSAKeyAndPublicKey generates a service account key and public key.
func (k *BKEKubernetesCertGenerator) generateSAKeyAndPublicKey(saCert *pkiutil.BKECert) error {
	pub, key, err := pkiutil.NewRSACertAndKey(saCert)
	if err != nil {
		return errors.Errorf("failed to generate private key: %v", err)
	}
	pubBytes, err := pkiutil.EncodePublicKeyToPEM(pub)
	if err != nil {
		return errors.Errorf("failed to encode public key: %v", err)
	}
	k.fillInCertificateContent(pubBytes, pkiutil.EncodeKeyToPEM(key), saCert.Name, false)
	return nil
}

// generateCertAndKeyWithCA generates a certificate and key signed by the given CA.
func (k *BKEKubernetesCertGenerator) generateCertAndKeyWithCA(cert *pkiutil.BKECert, isCA bool) error {
	if k.caCertificatesContent == nil || len(k.caCertificatesContent) == 0 {
		if err := k.loadCaCertContent(); err != nil {
			return err
		}
	}
	caCertContent := make(map[string][]byte)
	for caName, data := range k.caCertificatesContent {
		if caName == cert.CAName {
			caCertContent = data
			break
		}

		tCaName := strings.TrimSuffix(cert.CAName, "-ca")
		if strings.Contains(tCaName, caName) {
			caCertContent = data
			break
		}
	}

	if len(caCertContent) == 0 {
		return errors.Errorf("failed to find CA certificate %q", cert.CAName)
	}

	caCrt, err := pkiutil.ParseCertsPEM(caCertContent[TLSCrtDataName])
	if err != nil {
		return errors.Errorf("failed to parse CA certificate %q: %v", cert.CAName, err)
	}
	if !caCrt[0].IsCA {
		return errors.Errorf("certificate %q is not a CA", cert.CAName)
	}

	caKey, err := pkiutil.ParsePrivateKeyPEM(caCertContent[TLSKeyDataName])
	if err != nil {
		return errors.Errorf("failed to parse CA private key %q: %v", cert.CAName, err)
	}

	crt, key, err := pkiutil.NewCertAndKey(cert, caCrt[0], caKey)
	if err != nil {
		return errors.Errorf("failed to generate cert and key: %v", err)
	}
	if HasServerAuth(crt) {
		log.Debugf("%q serving cert is signed for DNS names %v and IPs %v", cert.BaseName, crt.DNSNames, crt.IPAddresses)

	}

	k.fillInCertificateContent(pkiutil.EncodeCertToPEM(crt), pkiutil.EncodeKeyToPEM(key), cert.Name, isCA)
	return nil
}

// VerifyExpirationTime verifies the expiration time of the certificate
// If the certificate will expire in 30 days, an error will be returned
func (k *BKEKubernetesCertGenerator) VerifyExpirationTime() error {
	k.bkeCerts = pkiutil.Certificates{
		pkiutil.BKECertRootCA(),
		pkiutil.BKECertEtcdCA(),
		pkiutil.BKECertFrontProxyCA(),
	}
	for _, cert := range k.bkeCerts {
		secretName := NewCertSecretName(k.certClusterName, cert.Name)
		secret := &corev1.Secret{}
		if err := k.client.Get(k.ctx, types.NamespacedName{Name: secretName, Namespace: k.certNamespace}, secret); err != nil {
			return errors.Errorf("failed to get secret %q: %v", utils.ClientObjNS(secret), err)
		}
		crtBytes, ok := secret.Data[TLSCrtDataName]
		if !ok {
			return errors.Errorf("failed to find certificate data %q in secret %q", TLSCrtDataName, utils.ClientObjNS(secret))
		}
		crt, err := pkiutil.ParseCertsPEM(crtBytes)
		if err != nil {
			return errors.Errorf("failed to parse certificate data %q in secret %q: %v", TLSCrtDataName, utils.ClientObjNS(secret), err)
		}
		if crt[0].NotAfter.Before(time.Now().AddDate(0, 0, 30)) {
			return errors.Errorf("certificate %q will expire in less than 30 days", cert.Name)
		}
	}
	return nil
}

// VerifyCertificateSans verifies the SANs of the certificate.
func (k *BKEKubernetesCertGenerator) VerifyCertificateSans() error {
	if err := k.prepareBkeCerts(true); err != nil {
		return err
	}

	for _, cert := range k.bkeCerts {
		if cert.Name == "kubeconfig" {
			continue
		}
		secretName := NewCertSecretName(k.certClusterName, cert.Name)
		secret := &corev1.Secret{}
		if err := k.client.Get(k.ctx, types.NamespacedName{Name: secretName, Namespace: k.certNamespace}, secret); err != nil {
			return errors.Errorf("failed to get secret %q: %v", utils.ClientObjNS(secret), err)
		}
		crtBytes, ok := secret.Data[TLSCrtDataName]
		if !ok {
			return errors.Errorf("failed to find certificate data %q in secret %q", TLSCrtDataName, utils.ClientObjNS(secret))
		}
		crt, err := pkiutil.ParseCertsPEM(crtBytes)
		if err != nil {
			return errors.Errorf("failed to parse certificate data %q in secret %q: %v", TLSCrtDataName, utils.ClientObjNS(secret), err)
		}
		if !reflect.DeepEqual(cert.Config.AltNames.DNSNames, crt[0].DNSNames) {
			return errors.Errorf("failed to verify certificate %q: SANs are not equal", cert.Name)
		}

		var certAltIps, crtAltIps []string
		for _, ip := range cert.Config.AltNames.IPs {
			certAltIps = append(certAltIps, ip.String())
		}
		for _, ip := range crt[0].IPAddresses {
			crtAltIps = append(crtAltIps, ip.String())
		}

		if !reflect.DeepEqual(certAltIps, crtAltIps) {
			return errors.Errorf("failed to verify certificate %q: SANs are not equal", cert.Name)
		}
	}
	return nil
}

// GenerateKubeConfig generates the kubeconfig for the cluster, and stores it in the secret.
func (k *BKEKubernetesCertGenerator) GenerateKubeConfig(endpoint string) error {
	err := kubeconfig.CreateSecretWithOwner(k.ctx, k.client, util.ObjectKey(k.bkeCluster), endpoint, metav1.OwnerReference{
		APIVersion: bkev1beta1.GroupVersion.String(),
		Kind:       "BKECluster",
		Name:       k.bkeCluster.Name,
		UID:        k.bkeCluster.UID,
	})
	if err != nil && !apierrors.IsAlreadyExists(err) {
		return errors.Errorf("failed to create kubeconfig secret: %v", err)
	}

	//是ha集群在设置一个以域名为主机名的kubeconfig，非域名的供程序使用，域名的给节点使用，同时需要环境初始化配置域名解析
	if IsHACluster(k.bkeCluster) {
		// 登一秒 太快了get不到
		time.Sleep(1 * time.Second)
		secret := &corev1.Secret{}
		if err := k.client.Get(k.ctx, types.NamespacedName{Name: NewCertSecretName(k.certClusterName, "kubeconfig"), Namespace: k.certNamespace}, secret); err != nil {
			return errors.Errorf("failed to get secret %q: %v", utils.ClientObjNS(secret), err)
		}
		kubeconfigBytes, ok := secret.Data["value"]
		if !ok {
			return errors.Errorf("failed to find kubeconfig data %q in secret %q", "value", utils.ClientObjNS(secret))
		}
		kubeconfig, err := clientcmd.Load(kubeconfigBytes)
		if err != nil {
			return errors.Errorf("failed to load kubeconfig: %v", err)
		}
		newEndpoint := fmt.Sprintf("https://%s:%d", constant.MasterHADomain, k.bkeCluster.Spec.ControlPlaneEndpoint.Port)
		kubeconfig.Clusters[k.certClusterName].Server = newEndpoint

		kubeconfigBytes, err = clientcmd.Write(*kubeconfig)
		if err != nil {
			return errors.Errorf("failed to write kubeconfig: %v", err)
		}
		secret.Data["ha"] = kubeconfigBytes
		if err := k.client.Update(k.ctx, secret); err != nil {
			return errors.Errorf("failed to update secret %q: %v", utils.ClientObjNS(secret), err)
		}
	}

	return nil
}

func NewCertSecretName(clusterName, certName string) string {
	return fmt.Sprintf("%s-%s", clusterName, certName)
}

func HasServerAuth(cert *x509.Certificate) bool {
	for i := range cert.ExtKeyUsage {
		if cert.ExtKeyUsage[i] == x509.ExtKeyUsageServerAuth {
			return true
		}
	}
	return false
}

func IsHACluster(bkeCluster *bkev1beta1.BKECluster) bool {
	if bkeCluster.Spec.ControlPlaneEndpoint.IsValid() {
		host := bkeCluster.Spec.ControlPlaneEndpoint.Host
		nodes := bkenode.Nodes(bkeCluster.Spec.ClusterConfig.Nodes)
		if nodes.Filter(bkenode.FilterOptions{"IP": host}).Length() == 0 {
			return true
		}
	}
	return false
}

//func (k *BKEKubernetesCertGenerator) LoadGlobalCA() (map[string][]byte, error) {
//
//	bootstrapConfig, err := clientcmd.BuildConfigFromFlags("", constant.BootstrapKubeConfigDir)
//	if err != nil {
//		k.log.Errorf("failed to load bootstrap kubeconfig: %v", err)
//		return nil, nil
//	}
//
//	bootstrapClient, err := kubernetes.NewForConfig(bootstrapConfig)
//	if err != nil {
//		return nil, errors.Errorf("failed to create bootstrap client: %v", err)
//	}
//
//	// 这里的namespace待确定
//	secret, err := bootstrapClient.CoreV1().Secrets(GlobalCANamespace).Get(k.ctx, GlobalCASecretName, metav1.GetOptions{})
//	if err != nil {
//		if apierrors.IsNotFound(err) {
//			return nil, errors.Errorf("global CA not found in bootstrap cluster (%s/%s), will use self-signed CA", k.certNamespace, GlobalCASecretName)
//		}
//		return nil, errors.Errorf("failed to get global CA from bootstrap cluster: %v", err)
//	}
//
//	k.log.Infof("found global CA in bootstrap cluster (%s/%s), syncing to management cluster", k.certNamespace, GlobalCASecretName)
//
//	newSecret := &corev1.Secret{
//		ObjectMeta: metav1.ObjectMeta{
//			Name:      GlobalCASecretName,
//			Namespace: k.certNamespace,
//		},
//		Type: corev1.SecretTypeTLS,
//		Data: secret.Data,
//	}
//
//	err = k.client.Create(k.ctx, newSecret)
//	if err != nil {
//		if apierrors.IsAlreadyExists(err) {
//			k.log.Infof("global CA secret already exists in management cluster, updating it")
//			err = k.client.Update(k.ctx, newSecret)
//			if err != nil {
//				return nil, errors.Errorf("failed to update global CA secret: %v", err)
//			}
//		} else {
//			return nil, errors.Errorf("failed to create global CA secret: %v", err)
//		}
//	}
//
//	k.isUserCustomCA = true
//	return secret.Data, nil
//}

func (k *BKEKubernetesCertGenerator) LoadGlobalCA() (map[string][]byte, error) {
	// 尝试从管理集群或引导节点的 Secret 中获取用户提供的全局 CA
	secret := &corev1.Secret{}
	err := k.client.Get(k.ctx, types.NamespacedName{Namespace: GlobalCANamespace, Name: GlobalCASecretName}, secret)

	if err != nil {
		if apierrors.IsNotFound(err) {
			k.log.Infof("global CA secret %s/%s not found, will use self-signed CA", GlobalCANamespace, GlobalCASecretName)
			return nil, nil
		}
		return nil, errors.Errorf("failed to get global CA secret %s/%s: %v", GlobalCANamespace, GlobalCASecretName, err)
	}

	// 验证 Secret 中是否包含必要的证书数据
	if secret.Data == nil {
		k.log.Warnf("global CA secret %s/%s has no data, will use self-signed CA", GlobalCANamespace, GlobalCASecretName)
		return nil, nil
	}

	crtBytes, hasCert := secret.Data[TLSCrtDataName]
	keyBytes, hasKey := secret.Data[TLSKeyDataName]

	if !hasCert || !hasKey {
		k.log.Warnf("global CA secret %s/%s missing certificate or key data, will use self-signed CA", GlobalCANamespace, GlobalCASecretName)
		return nil, nil
	}

	if len(crtBytes) == 0 || len(keyBytes) == 0 {
		k.log.Warnf("global CA secret %s/%s has empty certificate or key data, will use self-signed CA", GlobalCANamespace, GlobalCASecretName)
		return nil, nil
	}

	// 验证证书格式是否正确
	_, err = pkiutil.ParseCertsPEM(crtBytes)
	if err != nil {
		k.log.Warnf("global CA secret %s/%s has invalid certificate format: %v, will use self-signed CA", GlobalCANamespace, GlobalCASecretName, err)
		return nil, nil
	}

	_, err = pkiutil.ParsePrivateKeyPEM(keyBytes)
	if err != nil {
		k.log.Warnf("global CA secret %s/%s has invalid private key format: %v, will use self-signed CA", GlobalCANamespace, GlobalCASecretName, err)
		return nil, nil
	}

	k.log.Infof("found valid global CA in secret %s/%s, will use it to sign cluster certificates", GlobalCANamespace, GlobalCASecretName)
	k.isUserCustomCA = true

	return secret.Data, nil
}

func (k *BKEKubernetesCertGenerator) SetCertsCAName() {
	for i, cert := range k.bkeCerts {
		if cert.BaseName == pkiutil.CACertAndKeyBaseName || cert.BaseName == pkiutil.FrontProxyCACertAndKeyBaseName || cert.BaseName == pkiutil.EtcdCACertAndKeyBaseName {
			if k.isUserCustomCA {
				k.bkeCerts[i].CAName = "global-ca"
			}
		}
	}
}
