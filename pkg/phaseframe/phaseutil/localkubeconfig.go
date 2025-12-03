package phaseutil

import (
	"context"
	"crypto/rsa"
	"crypto/x509"
	"fmt"
	"time"

	"github.com/pkg/errors"
	"github.com/wsva/lib_go/crypto"
	"gopkg.openfuyao.cn/bkeagent/utils/pkiutil"
	corev1 "k8s.io/api/core/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/clientcmd"
	"k8s.io/client-go/tools/clientcmd/api"
	certutil "k8s.io/client-go/util/cert"
	"k8s.io/klog/v2"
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

// GetLeastPrivilegeKubeConfig gets the least privilege kubeconfig from secret
func GetLeastPrivilegeKubeConfig(ctx context.Context, c client.Client) ([]byte, error) {
	// get least privilege kubeconfig from secret
	leastPrivilegeKubeConfigSecret := &corev1.Secret{}
	secretKey := client.ObjectKey{
		Namespace: metav1.NamespaceSystem,
		Name:      constant.LeastPrivilegeKubeConfigName,
	}
	if err := c.Get(ctx, secretKey, leastPrivilegeKubeConfigSecret); err != nil {
		return nil, err
	}
	leastPrivilegeKubeConfig := leastPrivilegeKubeConfigSecret.Data["config"]
	return leastPrivilegeKubeConfig, nil
}

// GetRemoteLocalKubeConfig gets the localkubeconfig from remote cluster (target cluster)
// This function extracts the localkubeconfig secret from the remote cluster's kube-system namespace
func GetRemoteLocalKubeConfig(ctx context.Context, remoteClient *kubernetes.Clientset) ([]byte, error) {
	secret, err := remoteClient.CoreV1().Secrets("kube-system").Get(ctx, constant.LocalKubeConfigName, metav1.GetOptions{})
	if err != nil {
		return nil, errors.Wrapf(err, "failed to get localkubeconfig from remote cluster")
	}

	localKubeConfig := secret.Data["config"]
	if len(localKubeConfig) == 0 {
		return nil, errors.New("localkubeconfig from remote cluster is empty")
	}

	return localKubeConfig, nil
}

// NewClientFromKubeConfig creates a controller-runtime client from kubeconfig bytes
// It creates a scheme with corev1 API group added
func NewClientFromKubeConfig(kubeConfig []byte) (client.Client, error) {
	// Create rest.Config from kubeconfig
	restConfig, err := clientcmd.RESTConfigFromKubeConfig(kubeConfig)
	if err != nil {
		return nil, errors.Wrap(err, "failed to create rest config from kubeconfig")
	}

	// Create scheme and add core API group
	scheme := runtime.NewScheme()
	if err := corev1.AddToScheme(scheme); err != nil {
		return nil, errors.Wrap(err, "failed to add core API to scheme")
	}

	// Create client from rest.Config
	kubeClient, err := client.New(restConfig, client.Options{Scheme: scheme})
	if err != nil {
		return nil, errors.Wrap(err, "failed to create client from kubeconfig")
	}

	return kubeClient, nil
}

// GenerateLowPrivilegeKubeConfig generates a low-privilege kubeconfig for bkeagent
// Note: RBAC resources should be created in ensureBKEAgent phase, not here
func GenerateLowPrivilegeKubeConfig(ctx context.Context, c client.Client, bkeCluster *bkev1beta1.BKECluster, remoteLocalKubeConfig []byte) ([]byte, error) {
	serverURL, err := extractServerURLFromKubeConfig(remoteLocalKubeConfig)
	if err != nil {
		return nil, errors.Wrap(err, "failed to extract server URL")
	}

	ca, err := parseManagementClusterCA(ctx, c, bkeCluster)
	if err != nil {
		return nil, errors.Wrap(err, "failed to parse management cluster CA")
	}

	kubeconfig, err := generateKubeConfigWithCert(serverURL, ca)
	if err != nil {
		return nil, errors.Wrap(err, "failed to generate kubeconfig")
	}

	return kubeconfig, nil
}

// extractServerURLFromKubeConfig extracts the server URL from kubeconfig bytes
func extractServerURLFromKubeConfig(kubeConfig []byte) (string, error) {
	config, err := clientcmd.Load(kubeConfig)
	if err != nil {
		return "", errors.Wrap(err, "failed to parse kubeconfig")
	}

	for _, cluster := range config.Clusters {
		if cluster.Server != "" {
			return cluster.Server, nil
		}
	}

	return "", errors.New("failed to extract server URL from kubeconfig")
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
func parseManagementClusterCA(ctx context.Context, c client.Client, bkeCluster *bkev1beta1.BKECluster) (*managementClusterCA, error) {
	caCertBytes, caKeyBytes, err := getManagementClusterCA(ctx, c, bkeCluster)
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
// from a secret named bkeCluster.Name + "ca" in bkeCluster.Namespace
func getManagementClusterCA(ctx context.Context, c client.Client, bkeCluster *bkev1beta1.BKECluster) ([]byte, []byte, error) {
	secretName := fmt.Sprintf("%s-%s", bkeCluster.Name, "ca")
	secretNamespace := bkeCluster.Namespace

	secret := &corev1.Secret{}
	secretKey := client.ObjectKey{
		Name:      secretName,
		Namespace: secretNamespace,
	}

	if err := c.Get(ctx, secretKey, secret); err != nil {
		return nil, nil, errors.Wrapf(err, "failed to get CA secret %s/%s", secretNamespace, secretName)
	}

	certBytes, ok := secret.Data["tls.crt"]
	if !ok {
		return nil, nil, errors.Errorf("CA secret %s/%s does not contain ca.crt key", secretNamespace, secretName)
	}
	if len(certBytes) == 0 {
		return nil, nil, errors.Errorf("CA certificate in secret %s/%s is empty", secretNamespace, secretName)
	}

	keyBytes, ok := secret.Data["tls.key"]
	if !ok {
		return nil, nil, errors.Errorf("CA secret %s/%s does not contain ca.key key", secretNamespace, secretName)
	}
	if len(keyBytes) == 0 {
		return nil, nil, errors.Errorf("CA private key in secret %s/%s is empty", secretNamespace, secretName)
	}

	return certBytes, keyBytes, nil
}

// generateBKEAgentClientCert generates a client certificate for bkeagent
// The certificate does not include system:masters group to ensure RBAC controls permissions
func generateBKEAgentClientCert(caCert *x509.Certificate, caKey *rsa.PrivateKey) (*x509.Certificate, *rsa.PrivateKey, error) {
	certConfig := &pkiutil.BKECert{
		BaseName: "bkeagent-client",
		Name:     "bkeagent-client",
		Config: pkiutil.CertConfig{
			Config: certutil.Config{
				CommonName: "bkeagent-cert-user",
				//Organization: []string{"system:masters"}, // Use a custom organization instead of system:masters
				Usages: []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth},
			},
			Validity: 100 * 365 * 24 * time.Hour,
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

// CreateBKEAgentRBACWithLocalKubeConfig creates all necessary RBAC resources for bkeagent using the provided local kubeconfig
// It uses localkubeconfig from remote cluster to create a high-privilege client for creating RBAC resources
// bkeCluster can be nil if the target cluster doesn't exist yet
func CreateBKEAgentRBACWithLocalKubeConfig(ctx context.Context, localKubeConfig []byte, bkeCluster *bkev1beta1.BKECluster) error {

	restConfig, err := clientcmd.RESTConfigFromKubeConfig(localKubeConfig)
	if err != nil {

		return errors.Wrap(err, "failed to create rest config from kubeconfig")
	}

	scheme := runtime.NewScheme()
	if err := rbacv1.AddToScheme(scheme); err != nil {

		return errors.Wrap(err, "failed to add rbac API to scheme")
	}
	if err := corev1.AddToScheme(scheme); err != nil {

		return errors.Wrap(err, "failed to add core API to scheme")
	}

	highPrivilegeClient, err := client.New(restConfig, client.Options{Scheme: scheme})
	if err != nil {
		return errors.Wrap(err, "failed to create high-privilege client")
	}

	if err := createBKEAgentClusterRoles(ctx, highPrivilegeClient); err != nil {
		return errors.Wrap(err, "failed to create ClusterRoles")
	}

	if err := createRoleBindingForNamespace(ctx, highPrivilegeClient, "kube-system", "bkeagent-readonly"); err != nil {
		return errors.Wrap(err, "failed to create RoleBinding for kube-system")
	}

	if err := createRoleBindingForNamespace(ctx, highPrivilegeClient, "bke-system", "bkeagent-readonly"); err != nil {
		return errors.Wrap(err, "failed to create RoleBinding for bke-system")
	}

	if bkeCluster != nil {
		clusterNamespace := bkeCluster.Namespace
		if clusterNamespace != "" {
			if err := createRoleBindingForNamespace(ctx, highPrivilegeClient, clusterNamespace, "bkeagent-readwrite"); err != nil {
				return errors.Wrapf(err, "failed to create RoleBinding for namespace %s", clusterNamespace)
			}
		}
	}

	if err := createBKEAgentClusterRoleBinding(ctx, highPrivilegeClient); err != nil {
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
				Verbs:     []string{"get", "list", "watch", "create", "update"},
			},
			{
				APIGroups: []string{""},
				Resources: []string{"configmaps"},
				Verbs:     []string{"get", "list", "watch", "create", "update"},
			},
			{
				APIGroups: []string{""},
				Resources: []string{"pods"},
				Verbs:     []string{"get", "list", "watch"},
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
				Verbs:     []string{"get", "list", "watch"},
			},
			{
				APIGroups: []string{"bke.bocloud.com"},
				Resources: []string{"containerdconfigs"},
				Verbs:     []string{"get", "list", "watch"},
			},
			{
				APIGroups: []string{"bke.bocloud.com"},
				Resources: []string{"kubeletconfigs"},
				Verbs:     []string{"get", "list", "watch"},
			},
			{
				APIGroups: []string{"bkeagent.bocloud.com"},
				Resources: []string{"commands"},
				Verbs:     []string{"get", "list", "watch", "update", "patch", "delete"},
			},
			{
				APIGroups: []string{"bkeagent.bocloud.com"},
				Resources: []string{"commands/finalizers"},
				Verbs:     []string{"get", "list", "watch", "update"},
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
// It will create the namespace if it doesn't exist
func createRoleBindingForNamespace(ctx context.Context, c client.Client, namespace, roleName string) error {
	klog.Infof("Starting to create RoleBinding 'bkeagent' in namespace '%s' with ClusterRole '%s'", namespace, roleName)

	// Ensure namespace exists
	ns := &corev1.Namespace{}
	err := c.Get(ctx, client.ObjectKey{Name: namespace}, ns)
	if err != nil {
		if apierrors.IsNotFound(err) {
			klog.Infof("Namespace '%s' does not exist, creating it", namespace)
			// Create namespace if it doesn't exist
			ns = &corev1.Namespace{
				ObjectMeta: metav1.ObjectMeta{
					Name: namespace,
				},
			}
			if err := c.Create(ctx, ns); err != nil {
				klog.Errorf("Failed to create namespace '%s': %v", namespace, err)
				return errors.Wrapf(err, "failed to create namespace %s", namespace)
			}
			klog.Infof("Successfully created namespace '%s'", namespace)
		} else {
			klog.Errorf("Failed to get namespace '%s': %v", namespace, err)
			return errors.Wrapf(err, "failed to get namespace %s", namespace)
		}
	} else {
		klog.Infof("Namespace '%s' already exists", namespace)
	}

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

	klog.Infof("Checking if RoleBinding 'bkeagent' already exists in namespace '%s'", namespace)
	existing := &rbacv1.RoleBinding{}
	err = c.Get(ctx, client.ObjectKey{Name: "bkeagent", Namespace: namespace}, existing)
	if err != nil {
		if apierrors.IsNotFound(err) {
			klog.Infof("RoleBinding 'bkeagent' does not exist in namespace '%s', creating it", namespace)
			if err := c.Create(ctx, roleBinding); err != nil {
				klog.Errorf("Failed to create RoleBinding 'bkeagent' in namespace '%s': %v", namespace, err)
				return errors.Wrapf(err, "failed to create RoleBinding 'bkeagent' in namespace %s", namespace)
			}
			klog.Infof("Successfully created RoleBinding 'bkeagent' in namespace '%s'", namespace)
			return nil
		}
		klog.Errorf("Failed to get RoleBinding 'bkeagent' in namespace '%s': %v", namespace, err)
		return errors.Wrapf(err, "failed to get RoleBinding 'bkeagent' in namespace %s", namespace)
	}

	klog.Infof("RoleBinding 'bkeagent' already exists in namespace '%s', updating it", namespace)
	existing.Subjects = roleBinding.Subjects
	existing.RoleRef = roleBinding.RoleRef
	if err := c.Update(ctx, existing); err != nil {
		klog.Errorf("Failed to update RoleBinding 'bkeagent' in namespace '%s': %v", namespace, err)
		return errors.Wrapf(err, "failed to update RoleBinding 'bkeagent' in namespace %s", namespace)
	}
	klog.Infof("Successfully updated RoleBinding 'bkeagent' in namespace '%s'", namespace)
	return nil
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
