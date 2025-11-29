package phaseutil

import (
	"context"
	"crypto/rsa"
	"crypto/x509"
	"os"
	"time"

	"github.com/pkg/errors"
	"github.com/wsva/lib_go/crypto"
	"gopkg.openfuyao.cn/bkeagent/utils/pkiutil"
	corev1 "k8s.io/api/core/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/tools/clientcmd"
	"k8s.io/client-go/tools/clientcmd/api"
	certutil "k8s.io/client-go/util/cert"
	"sigs.k8s.io/controller-runtime/pkg/client"

	bkev1beta1 "gopkg.openfuyao.cn/cluster-api-provider-bke/api/v1beta1"
	"gopkg.openfuyao.cn/cluster-api-provider-bke/utils/constant"
)

// managementClusterCA contains the parsed CA certificate, private key, and certificate bytes
type managementClusterCA struct {
	cert      *x509.Certificate
	key       *rsa.PrivateKey
	certBytes []byte
}

func GetLocalKubeConfig(ctx context.Context, c client.Client) ([]byte, error) {
	// get kubeconfig
	localKubeConfigSecret := &corev1.Secret{}
	if err := c.Get(ctx, constant.GetLocalKubeConfigObjectKey(), localKubeConfigSecret); err != nil {
		return nil, err
	}
	localKubeConfig := localKubeConfigSecret.Data["config"]
	return localKubeConfig, nil
}

// GenerateLowPrivilegeKubeConfig generates a low-privilege kubeconfig for bkeagent
func GenerateLowPrivilegeKubeConfig(ctx context.Context, c client.Client, bkeCluster *bkev1beta1.BKECluster) ([]byte, error) {

	serverURL, err := extractServerURLFromLocalKubeConfig(ctx, c)
	if err != nil {
		return nil, errors.Wrap(err, "failed to extract server URL")
	}

	ca, err := parseManagementClusterCA()
	if err != nil {
		return nil, errors.Wrap(err, "failed to parse management cluster CA")
	}

	kubeconfig, err := generateKubeConfigWithCert(serverURL, ca)
	if err != nil {
		return nil, errors.Wrap(err, "failed to generate kubeconfig")
	}

	if err := createBKEAgentRBAC(ctx, c, bkeCluster); err != nil {
		return nil, errors.Wrap(err, "failed to create RBAC resources")
	}

	return kubeconfig, nil
}

// extractServerURLFromLocalKubeConfig extracts the server URL from local kubeconfig
func extractServerURLFromLocalKubeConfig(ctx context.Context, c client.Client) (string, error) {
	localKubeConfig, err := GetLocalKubeConfig(ctx, c)
	if err != nil {
		return "", errors.Wrap(err, "failed to get local kubeconfig")
	}

	config, err := clientcmd.Load(localKubeConfig)
	if err != nil {
		return "", errors.Wrap(err, "failed to parse local kubeconfig")
	}

	for _, cluster := range config.Clusters {
		if cluster.Server != "" {
			return cluster.Server, nil
		}
	}

	return "", errors.New("failed to extract server URL from local kubeconfig")
}

// parseManagementClusterCA parses the management cluster CA certificate and key
func parseManagementClusterCA() (*managementClusterCA, error) {
	caCertBytes, caKeyBytes, err := getManagementClusterCA()
	if err != nil {
		return nil, errors.Wrap(err, "failed to get management cluster CA")
	}

	caCerts, err := crypto.ParseCertsPEM(caCertBytes)
	if err != nil {
		return nil, errors.Wrap(err, "failed to parse CA certificate")
	}
	if len(caCerts) == 0 {
		return nil, errors.New("CA certificate is empty")
	}

	caKey, err := crypto.ParsePrivateKeyPEM(caKeyBytes)
	if err != nil {
		return nil, errors.Wrap(err, "failed to parse CA private key")
	}

	rsaKey, ok := caKey.(*rsa.PrivateKey)
	if !ok {
		return nil, errors.New("CA private key is not RSA private key")
	}

	return &managementClusterCA{
		cert:      caCerts[0],
		key:       rsaKey,
		certBytes: caCertBytes,
	}, nil
}

// generateKubeConfigWithCert generates kubeconfig with client certificate
func generateKubeConfigWithCert(serverURL string, ca *managementClusterCA) ([]byte, error) {
	clientCert, clientKey, err := generateBKEAgentClientCert(ca.cert, ca.key)
	if err != nil {
		return nil, errors.Wrap(err, "failed to generate client certificate")
	}

	kubeconfig, err := createKubeConfigWithClientCert(serverURL, clientCert, clientKey, ca.certBytes)
	if err != nil {
		return nil, errors.Wrap(err, "failed to create kubeconfig")
	}

	return kubeconfig, nil
}

// getManagementClusterCA retrieves the management cluster CA certificate and key
// from local files /etc/kubernetes/ca.crt and /etc/kubernetes/ca.key
func getManagementClusterCA() ([]byte, []byte, error) {
	caCertPath := "/etc/kubernetes/ca.crt"
	caKeyPath := "/etc/kubernetes/ca.key"

	certBytes, err := os.ReadFile(caCertPath)
	if err != nil {
		return nil, nil, errors.Wrapf(err, "failed to read CA certificate from %s", caCertPath)
	}
	if len(certBytes) == 0 {
		return nil, nil, errors.Errorf("CA certificate file %s is empty", caCertPath)
	}

	keyBytes, err := os.ReadFile(caKeyPath)
	if err != nil {
		return nil, nil, errors.Wrapf(err, "failed to read CA private key from %s", caKeyPath)
	}
	if len(keyBytes) == 0 {
		return nil, nil, errors.Errorf("CA private key file %s is empty", caKeyPath)
	}

	return certBytes, keyBytes, nil
}

// generateBKEAgentClientCert generates a client certificate for bkeagent
func generateBKEAgentClientCert(caCert *x509.Certificate, caKey *rsa.PrivateKey) (*x509.Certificate, *rsa.PrivateKey, error) {
	certConfig := &pkiutil.BKECert{
		BaseName: "bkeagent-client",
		Name:     "bkeagent-client",
		Config: pkiutil.CertConfig{
			Config: certutil.Config{
				CommonName:   "bkeagent-cert-user",
				Organization: []string{"system:masters"},
				Usages:       []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth},
			},
			Validity: 100 * 365 * 24 * time.Hour, // 100 years
		},
	}

	cert, key, err := pkiutil.NewCertAndKey(certConfig, caCert, caKey)
	if err != nil {
		return nil, nil, errors.Wrap(err, "failed to generate certificate and key")
	}

	return cert, key, nil
}

// createKubeConfigWithClientCert creates a kubeconfig with client certificate authentication
func createKubeConfigWithClientCert(serverURL string, clientCert *x509.Certificate, clientKey *rsa.PrivateKey, caCertBytes []byte) ([]byte, error) {
	clientCertPEM := pkiutil.EncodeCertToPEM(clientCert)
	clientKeyPEM := pkiutil.EncodeKeyToPEM(clientKey)

	config := api.NewConfig()

	clusterName := "management-cluster"
	config.Clusters[clusterName] = &api.Cluster{
		Server:                   serverURL,
		CertificateAuthorityData: caCertBytes,
	}

	contextName := "bkeagent-context"
	config.Contexts[contextName] = &api.Context{
		Cluster:  clusterName,
		AuthInfo: "bkeagent-cert-user",
	}

	config.AuthInfos["bkeagent-cert-user"] = &api.AuthInfo{
		ClientCertificateData: clientCertPEM,
		ClientKeyData:         clientKeyPEM,
	}

	config.CurrentContext = contextName

	kubeconfigBytes, err := clientcmd.Write(*config)
	if err != nil {
		return nil, errors.Wrap(err, "failed to write kubeconfig")
	}

	return kubeconfigBytes, nil
}

// createBKEAgentRBAC creates all necessary RBAC resources for bkeagent including ClusterRoles, RoleBindings, and ClusterRoleBinding
func createBKEAgentRBAC(ctx context.Context, c client.Client, bkeCluster *bkev1beta1.BKECluster) error {
	if err := createBKEAgentClusterRoles(ctx, c); err != nil {
		return errors.Wrap(err, "failed to create ClusterRoles")
	}

	if err := createRoleBindingForNamespace(ctx, c, "kube-system", "bkeagent-readonly"); err != nil {
		return errors.Wrap(err, "failed to create RoleBinding for kube-system")
	}
	if err := createRoleBindingForNamespace(ctx, c, "bke-system", "bkeagent-readonly"); err != nil {
		return errors.Wrap(err, "failed to create RoleBinding for bke-system")
	}

	if bkeCluster != nil {
		clusterNamespace := bkeCluster.Namespace
		if clusterNamespace != "" {
			if err := createRoleBindingForNamespace(ctx, c, clusterNamespace, "bkeagent-readwrite"); err != nil {
				return errors.Wrapf(err, "failed to create RoleBinding for namespace %s", clusterNamespace)
			}
		}
	}

	if err := createBKEAgentClusterRoleBinding(ctx, c); err != nil {
		return errors.Wrap(err, "failed to create ClusterRoleBinding")
	}

	return nil
}

// createBKEAgentClusterRoles creates the three ClusterRoles needed for bkeagent
func createBKEAgentClusterRoles(ctx context.Context, c client.Client) error {
	if err := createReadonlyClusterRole(ctx, c); err != nil {
		return errors.Wrap(err, "failed to create readonly ClusterRole")
	}

	if err := createReadwriteClusterRole(ctx, c); err != nil {
		return errors.Wrap(err, "failed to create readwrite ClusterRole")
	}

	if err := createCRDClusterRole(ctx, c); err != nil {
		return errors.Wrap(err, "failed to create CRD ClusterRole")
	}

	return nil
}

// createReadonlyClusterRole creates the bkeagent-readonly ClusterRole
func createReadonlyClusterRole(ctx context.Context, c client.Client) error {
	role := &rbacv1.ClusterRole{
		ObjectMeta: metav1.ObjectMeta{
			Name: "bkeagent-readonly",
		},
		Rules: []rbacv1.PolicyRule{
			{
				APIGroups: []string{""},
				Resources: []string{"secrets"},
				Verbs:     []string{"get"},
			},
			{
				APIGroups: []string{""},
				Resources: []string{"configmaps"},
				Verbs:     []string{"get"},
			},
			{
				APIGroups: []string{""},
				Resources: []string{"pods"},
				Verbs:     []string{"get", "list"},
			},
		},
	}

	return createOrUpdateClusterRole(ctx, c, role)
}

// createReadwriteClusterRole creates the bkeagent-readwrite ClusterRole
func createReadwriteClusterRole(ctx context.Context, c client.Client) error {
	role := &rbacv1.ClusterRole{
		ObjectMeta: metav1.ObjectMeta{
			Name: "bkeagent-readwrite",
		},
		Rules: []rbacv1.PolicyRule{
			{
				APIGroups: []string{""},
				Resources: []string{"secrets"},
				Verbs:     []string{"get", "create", "update"},
			},
			{
				APIGroups: []string{""},
				Resources: []string{"configmaps"},
				Verbs:     []string{"get", "create", "update"},
			},
			{
				APIGroups: []string{""},
				Resources: []string{"pods"},
				Verbs:     []string{"get", "list"},
			},
		},
	}

	return createOrUpdateClusterRole(ctx, c, role)
}

// createCRDClusterRole creates the bkeagent-crd ClusterRole
func createCRDClusterRole(ctx context.Context, c client.Client) error {
	role := &rbacv1.ClusterRole{
		ObjectMeta: metav1.ObjectMeta{
			Name: "bkeagent-crd",
		},
		Rules: []rbacv1.PolicyRule{
			{
				APIGroups: []string{"bke.bocloud.com"},
				Resources: []string{"bkeclusters"},
				Verbs:     []string{"get"},
			},
			{
				APIGroups: []string{"bke.bocloud.com"},
				Resources: []string{"containerdconfigs"},
				Verbs:     []string{"get"},
			},
			{
				APIGroups: []string{"bke.bocloud.com"},
				Resources: []string{"kubeletconfigs"},
				Verbs:     []string{"get"},
			},
			{
				APIGroups: []string{"bkeagent.bocloud.com"},
				Resources: []string{"commands"},
				Verbs:     []string{"get", "list", "watch", "update", "patch", "delete"},
			},
			{
				APIGroups: []string{"bkeagent.bocloud.com"},
				Resources: []string{"commands/finalizers"},
				Verbs:     []string{"update"},
			},
			{
				APIGroups: []string{"bkeagent.bocloud.com"},
				Resources: []string{"commands/status"},
				Verbs:     []string{"get", "patch", "update"},
			},
		},
	}

	return createOrUpdateClusterRole(ctx, c, role)
}

// createOrUpdateClusterRole creates or updates a ClusterRole
func createOrUpdateClusterRole(ctx context.Context, c client.Client, role *rbacv1.ClusterRole) error {
	existing := &rbacv1.ClusterRole{}
	err := c.Get(ctx, client.ObjectKey{Name: role.Name}, existing)
	if err != nil {
		if apierrors.IsNotFound(err) {
			return c.Create(ctx, role)
		}
		return err
	}

	existing.Rules = role.Rules
	return c.Update(ctx, existing)
}

// createRoleBindingForNamespace creates a RoleBinding in the specified namespace
func createRoleBindingForNamespace(ctx context.Context, c client.Client, namespace, roleName string) error {
	roleBinding := &rbacv1.RoleBinding{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "bkeagent",
			Namespace: namespace,
		},
		Subjects: []rbacv1.Subject{
			{
				Kind:     "User",
				Name:     "bkeagent-cert-user",
				APIGroup: "rbac.authorization.k8s.io",
			},
		},
		RoleRef: rbacv1.RoleRef{
			Kind:     "ClusterRole",
			Name:     roleName,
			APIGroup: "rbac.authorization.k8s.io",
		},
	}

	existing := &rbacv1.RoleBinding{}
	err := c.Get(ctx, client.ObjectKey{Name: "bkeagent", Namespace: namespace}, existing)
	if err != nil {
		if apierrors.IsNotFound(err) {
			return c.Create(ctx, roleBinding)
		}
		return err
	}

	existing.Subjects = roleBinding.Subjects
	existing.RoleRef = roleBinding.RoleRef
	return c.Update(ctx, existing)
}

// createBKEAgentClusterRoleBinding creates the ClusterRoleBinding for CRD resources
func createBKEAgentClusterRoleBinding(ctx context.Context, c client.Client) error {
	clusterRoleBinding := &rbacv1.ClusterRoleBinding{
		ObjectMeta: metav1.ObjectMeta{
			Name: "bkeagent-crd",
		},
		Subjects: []rbacv1.Subject{
			{
				Kind:     "User",
				Name:     "bkeagent-cert-user",
				APIGroup: "rbac.authorization.k8s.io",
			},
		},
		RoleRef: rbacv1.RoleRef{
			Kind:     "ClusterRole",
			Name:     "bkeagent-crd",
			APIGroup: "rbac.authorization.k8s.io",
		},
	}

	existing := &rbacv1.ClusterRoleBinding{}
	err := c.Get(ctx, client.ObjectKey{Name: "bkeagent-crd"}, existing)
	if err != nil {
		if apierrors.IsNotFound(err) {
			return c.Create(ctx, clusterRoleBinding)
		}
		return err
	}

	existing.Subjects = clusterRoleBinding.Subjects
	existing.RoleRef = clusterRoleBinding.RoleRef
	return c.Update(ctx, existing)
}
