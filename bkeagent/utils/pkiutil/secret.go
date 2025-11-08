package pkiutil

import (
	"context"
	"crypto/rsa"
	"crypto/x509"
	"fmt"
	"os"
	"strings"

	"github.com/pkg/errors"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"gopkg.openfuyao.cn/bkeagent/utils"
	"gopkg.openfuyao.cn/bkeagent/utils/log"
)

func StoreClusterAPICert(secret *corev1.Secret, pkiPath string) error {
	bkeCert := convertSecretCertToBKECert(secret)
	if bkeCert == nil {
		return errors.Errorf("can't find bke cert for secret %q", secret.Name)
	}
	bkeCert.PkiPath = pkiPath
	switch {
	case bkeCert.BaseName == ServiceAccountKeyBaseName:
		log.Infof("store sa certification for cluster-api secret %q", secret.Name)
		var pubKey *rsa.PublicKey
		var certificateKey []*x509.Certificate
		isRSACertificate := true
		pubKey, err := ParsePublicKeyPEM(secret.Data[TLSCrtDataName])
		if err != nil {
			isRSACertificate = false
			certificateKey, err = ParseCertsPEM(secret.Data[TLSCrtDataName])
			if err != nil {
				return err
			}
		}

		priKey, err := ParsePrivateKeyPEM(secret.Data[TLSKeyDataName])
		if err != nil {
			return err
		}

		err = writePubAndKey(bkeCert, certificateKey, pubKey, priKey, isRSACertificate)
		if err != nil {
			return err
		}

	case bkeCert.BaseName == AdminKubeConfigFileName && bkeCert.Name == LocalKubeConfigFileName:

		log.Infof("store kubeconfig for cluster-api secret %q", secret.Name)
		if secret.Data["ha"] != nil {
			log.Infof("store kubeconfig ha data for secret %q", secret.Name)
			if err := writeKubeConfig(bkeCert, secret.Data["ha"]); err != nil {
				return err
			}
		} else {
			log.Infof("store kubeconfig value data for secret %q", secret.Name)
			if err := writeKubeConfig(bkeCert, secret.Data["value"]); err != nil {
				return err
			}
		}
	default:
		log.Infof("store certificate for cluster-api secret %q", secret.Name)
		certs, err := ParseCertsPEM(secret.Data[TLSCrtDataName])
		if err != nil {
			return err
		}

		key, err := ParsePrivateKeyPEM(secret.Data[TLSKeyDataName])
		if err != nil {
			return err
		}
		if err := WriteCertAndKey(bkeCert, certs[0], key); err != nil {
			return err
		}
	}
	log.Infof("store cluster api cert %q", bkeCert.Name)
	return nil
}

func convertSecretCertToBKECert(secret *corev1.Secret) *BKECert {
	bkeCertList := GetClusterAPICertList()
	kubeConfigs := GetKubeConfigs()
	for i, kubeConfig := range kubeConfigs {
		if kubeConfig.Name == "kubeconfig" {
			kubeConfigs[i].Name = "admin"
		}
	}
	bkeCertList = append(bkeCertList, kubeConfigs...)
	for _, bkeCert := range bkeCertList {
		if strings.HasSuffix(secret.GetName(), bkeCert.Name) {
			return bkeCert
		}
	}
	return nil
}

func UploadBocloudCertToClusterAPI(c client.Client, certSpec *BocloudCert, namespace, clusterName string) error {
	crtFile, err := os.ReadFile(pathForBocloudCert(certSpec))
	if err != nil {
		return errors.Wrapf(err, "failed to read certificate %q cert file %q", certSpec.Name, pathForBocloudCert(certSpec))
	}

	keyFile, err := os.ReadFile(pathForBocloudKey(certSpec))
	if err != nil {
		return errors.Wrapf(err, "failed to read certificate %q key file %q", certSpec.Name, pathForBocloudKey(certSpec))
	}

	secretName := fmt.Sprintf("%s-%s", clusterName, certSpec.Name)
	certSecret := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{
			Name:      secretName,
			Namespace: namespace,
		},
		TypeMeta: metav1.TypeMeta{
			Kind:       "Secret",
			APIVersion: "v1",
		},
		Data: map[string][]byte{
			TLSCrtDataName: crtFile,
			TLSKeyDataName: keyFile,
		},
		Type: utils.BKESecretType,
	}

	if err := c.Create(context.Background(), certSecret); err != nil {
		if apierrors.IsAlreadyExists(err) {
			log.Infof("cert secret %q already exists, skip", secretName)
			return nil
		}
		return errors.Wrapf(err, "failed to create cert secret %q", secretName)
	}
	log.Infof("upload cert %q to manager cluster, cert secret %q ", certSpec.Name, secretName)
	return nil
}

func UploadBKECertToClusterAPI(c client.Client, certSpec *BKECert, namespace, clusterName string) error {

	var crtFile []byte
	var err error
	if certSpec.BaseName == ServiceAccountKeyBaseName {
		crtFile, err = os.ReadFile(pathForPublicKey(certSpec))
		if err != nil {
			return errors.Wrapf(err, "failed to read certificate %q cert file %q", certSpec.Name, pathForCert(certSpec))
		}
	} else {
		crtFile, err = os.ReadFile(pathForCert(certSpec))
		if err != nil {
			return errors.Wrapf(err, "failed to read certificate %q cert file %q", certSpec.Name, pathForCert(certSpec))
		}
	}

	keyFile, err := os.ReadFile(pathForKey(certSpec))
	if err != nil {
		return errors.Wrapf(err, "failed to read certificate %q key file %q", certSpec.Name, pathForKey(certSpec))
	}

	secretName := fmt.Sprintf("%s-%s", clusterName, certSpec.Name)
	certSecret := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{
			Name:      secretName,
			Namespace: namespace,
		},
		TypeMeta: metav1.TypeMeta{
			Kind:       "Secret",
			APIVersion: "v1",
		},
		Data: map[string][]byte{
			TLSCrtDataName: crtFile,
			TLSKeyDataName: keyFile,
		},
		Type: utils.BKESecretType,
	}

	if err := c.Create(context.Background(), certSecret); err != nil {
		if apierrors.IsAlreadyExists(err) {
			log.Infof("cert secret %q already exists, skip", secretName)
			return nil
		}
		return errors.Wrapf(err, "failed to create cert secret %q", secretName)
	}
	log.Infof("upload cert %q to manager cluster, cert secret %q ", certSpec.Name, secretName)
	return nil
}

// SaveGlobalCAToSecret save local global ca to cluster secret
func SaveGlobalCAToSecret(c client.Client, certSpec *BKECert) error {

	crtFile, err := os.ReadFile(pathForCert(certSpec))
	if err != nil {
		return errors.Wrapf(err, "failed to read certificate %q cert file %q", certSpec.Name, pathForCert(certSpec))
	}
	keyFile, err := os.ReadFile(pathForKey(certSpec))
	if err != nil {
		return errors.Wrapf(err, "failed to read certificate %q key file %q", certSpec.Name, pathForKey(certSpec))
	}

	certSecret := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{
			Name:      utils.GlobalCASecretName,
			Namespace: utils.GlobalCANamespace,
		},
		TypeMeta: metav1.TypeMeta{
			Kind:       "Secret",
			APIVersion: "v1",
		},
		Data: map[string][]byte{
			TLSCrtDataName: crtFile,
			TLSKeyDataName: keyFile,
		},
		Type: corev1.SecretTypeOpaque,
	}

	if err := c.Create(context.Background(), certSecret); err != nil {
		if apierrors.IsAlreadyExists(err) {
			log.Infof("cert secret %q already exists, skip", utils.GlobalCASecretName)
			return nil
		}
		return errors.Wrapf(err, "failed to create cert secret %q", utils.GlobalCASecretName)
	}
	log.Infof("upload cert %q to manager cluster, cert secret %q ", utils.GlobalCANamespace, utils.GlobalCASecretName)
	return nil
}
