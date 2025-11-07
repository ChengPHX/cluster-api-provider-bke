package certs

import (
	"context"
	"crypto/x509"
	"net"
	"strings"
	"testing"

	"gopkg.openfuyao.cn/bkeagent/utils/pkiutil"
	confv1beta1 "gopkg.openfuyao.cn/bkecommon/cluster/api/v1beta1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	certutil "k8s.io/client-go/util/cert"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	bkev1beta1 "gopkg.openfuyao.cn/cluster-api-provider-bke/api/v1beta1"
)

var bkeCluster = &bkev1beta1.BKECluster{
	TypeMeta: metav1.TypeMeta{
		Kind:       "BKECluster",
		APIVersion: "bke.bocloud.com/v1beta1",
	},
	ObjectMeta: metav1.ObjectMeta{
		Name:      "test",
		Namespace: "default",
		UID:       "test",
	},
	Spec: confv1beta1.BKEClusterSpec{
		ControlPlaneEndpoint: confv1beta1.APIEndpoint{
			Host: "192.168.1.1",
			Port: 6443,
		},
		ClusterConfig: &confv1beta1.BKEConfig{
			Cluster: confv1beta1.Cluster{
				ControlPlane: confv1beta1.ControlPlane{
					Etcd: &confv1beta1.Etcd{
						ServerCertSANs: []string{"1.1.1.1", "abc.com"},
					},
					APIServer: &confv1beta1.APIServer{
						CertSANs: []string{"2.2.2.2", "def.com"},
					},
				},
			},
		},
	},
}

//func TestGenerateCert(t *testing.T) {
//	// create a client
//	c, err := client.New(ctrl.GetConfigOrDie(), client.Options{})
//	if err != nil {
//		t.Fatal(err)
//	}
//	cfg := bkeinit.BkeConfig(*bkeCluster.Spec.ClusterConfig)
//	bkeinit.SetDefaultBKEConfig(&cfg)
//
//	generator := NewKubernetesCertGenerator(context.TODO(), c, bkeCluster)
//	if err := generator.LookUpOrGenerate(); err != nil {
//		t.Fatal(err)
//	}
//	if err := generator.VerifyCertificateSans(); err != nil {
//		t.Fatal(err)
//	}
//	if err := generator.VerifyExpirationTime(); err != nil {
//		t.Fatal(err)
//	}
//}

//func TestGenerateKubeconfig(t *testing.T) {
//	c, err := client.New(ctrl.GetConfigOrDie(), client.Options{})
//	if err != nil {
//		t.Fatal(err)
//	}
//	cfg := bkeinit.BkeConfig(*bkeCluster.Spec.ClusterConfig)
//	bkeinit.SetDefaultBKEConfig(&cfg)
//
//	generator := NewKubernetesCertGenerator(context.TODO(), c, bkeCluster)
//	generator.ConfigKubeConfig(net.JoinHostPort("3.3.3.3", "6443"))
//	if err := generator.LookUpOrGenerate(); err != nil {
//		t.Fatal(err)
//	}
//}

const (
	testCertName = "test-cert"
	testCAName   = "test-ca"
)

// createTestGenerator creates a test BKEKubernetesCertGenerator instance with a fake client
func createTestGenerator() *BKEKubernetesCertGenerator {
	scheme := runtime.NewScheme()
	_ = bkev1beta1.AddToScheme(scheme)
	fakeClient := fake.NewClientBuilder().WithScheme(scheme).Build()
	return NewKubernetesCertGenerator(context.TODO(), fakeClient, bkeCluster)
}

// TestPrepareBKEKubeConfigs tests that prepareBKEKubeConfigs appends kubeconfigs and renames them correctly
func TestPrepareBKEKubeConfigs(t *testing.T) {
	generator := createTestGenerator()
	initialCount := len(generator.bkeCerts)

	generator.prepareBKEKubeConfigs()

	if len(generator.bkeCerts) <= initialCount {
		t.Error("prepareBKEKubeConfigs() should append kubeconfigs")
	}

	for _, cert := range generator.bkeCerts {
		if cert.Name == "kubeconfig" {
			t.Error("prepareBKEKubeConfigs() should rename kubeconfig to admin")
		}
		if cert.CAName == "" {
			t.Error("prepareBKEKubeConfigs() should set CAName")
		}
	}
}

// TestHasAnyConfig tests the hasAnyConfig function with various configuration states
func TestHasAnyConfig(t *testing.T) {
	generator := createTestGenerator()

	tests := []struct {
		name string
		cfg  *CertConfigData
		want bool
	}{
		{
			name: "nil config",
			cfg:  nil,
			want: false,
		},
		{
			name: "config with available keys",
			cfg: &CertConfigData{
				AvailableKeys: map[string]bool{
					"key1": true,
				},
			},
			want: true,
		},
		{
			name: "config with no available keys",
			cfg: &CertConfigData{
				AvailableKeys: map[string]bool{
					"key1": false,
				},
			},
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := generator.hasAnyConfig(tt.cfg)
			if got != tt.want {
				t.Errorf("hasAnyConfig() = %v, want %v", got, tt.want)
			}
		})
	}
}

// TestCanApplyConfig tests the canApplyConfig function with various states
func TestCanApplyConfig(t *testing.T) {
	scheme := runtime.NewScheme()
	_ = bkev1beta1.AddToScheme(scheme)
	fakeClient := fake.NewClientBuilder().WithScheme(scheme).Build()

	tests := []struct {
		name     string
		bkeCerts pkiutil.Certificates
		cfg      *CertConfigData
		want     bool
	}{
		{
			name:     "bkeCerts is nil",
			bkeCerts: nil,
			cfg:      &CertConfigData{AvailableKeys: make(map[string]bool)},
			want:     false,
		},
		{
			name:     "cfg is nil",
			bkeCerts: pkiutil.Certificates{pkiutil.BKECertRootCA()},
			cfg:      nil,
			want:     false,
		},
		{
			name:     "both bkeCerts and cfg are nil",
			bkeCerts: nil,
			cfg:      nil,
			want:     false,
		},
		{
			name:     "both bkeCerts and cfg are valid",
			bkeCerts: pkiutil.Certificates{pkiutil.BKECertRootCA()},
			cfg:      &CertConfigData{AvailableKeys: make(map[string]bool)},
			want:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			generator := NewKubernetesCertGenerator(context.TODO(), fakeClient, bkeCluster)
			generator.bkeCerts = tt.bkeCerts
			got := generator.canApplyConfig(tt.cfg)
			if got != tt.want {
				t.Errorf("canApplyConfig() = %v, want %v", got, tt.want)
			}
		})
	}
}

// TestNewCertSecretName tests the NewCertSecretName function
func TestNewCertSecretName(t *testing.T) {
	tests := []struct {
		name        string
		clusterName string
		certName    string
		want        string
	}{
		{
			name:        "normal case",
			clusterName: "test-cluster",
			certName:    "ca",
			want:        "test-cluster-ca",
		},
		{
			name:        "empty cluster name",
			clusterName: "",
			certName:    "ca",
			want:        "-ca",
		},
		{
			name:        "empty cert name",
			clusterName: "test-cluster",
			certName:    "",
			want:        "test-cluster-",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := NewCertSecretName(tt.clusterName, tt.certName)
			if got != tt.want {
				t.Errorf("NewCertSecretName() = %v, want %v", got, tt.want)
			}
		})
	}
}

// TestHasServerAuth tests the HasServerAuth function
func TestHasServerAuth(t *testing.T) {
	serverAuthCert := createTestCertWithServerAuth()
	clientAuthCert := createTestCertWithClientAuth()
	noAuthCert := createTestCertWithoutAuth()

	tests := []struct {
		name string
		cert *x509.Certificate
		want bool
	}{
		{
			name: "cert with server auth",
			cert: serverAuthCert,
			want: true,
		},
		{
			name: "cert with client auth only",
			cert: clientAuthCert,
			want: false,
		},
		{
			name: "cert without auth",
			cert: noAuthCert,
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := HasServerAuth(tt.cert)
			if got != tt.want {
				t.Errorf("HasServerAuth() = %v, want %v", got, tt.want)
			}
		})
	}
}

// TestGetExtraAltNames tests the getExtraAltNames function
func TestGetExtraAltNames(t *testing.T) {
	scheme := runtime.NewScheme()
	_ = bkev1beta1.AddToScheme(scheme)
	fakeClient := fake.NewClientBuilder().WithScheme(scheme).Build()

	clusterWithEndpoint := &bkev1beta1.BKECluster{
		Spec: confv1beta1.BKEClusterSpec{
			ControlPlaneEndpoint: confv1beta1.APIEndpoint{
				Host: "192.168.1.100",
				Port: 6443,
			},
		},
	}

	clusterWithoutEndpoint := &bkev1beta1.BKECluster{
		Spec: confv1beta1.BKEClusterSpec{},
	}

	tests := []struct {
		name       string
		bkeCluster *bkev1beta1.BKECluster
		want       []string
	}{
		{
			name:       "cluster with valid endpoint",
			bkeCluster: clusterWithEndpoint,
			want:       []string{"192.168.1.100"},
		},
		{
			name:       "cluster without endpoint",
			bkeCluster: clusterWithoutEndpoint,
			want:       []string{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			generator := NewKubernetesCertGenerator(context.TODO(), fakeClient, tt.bkeCluster)
			got := generator.getExtraAltNames()
			if !equalStringSlices(got, tt.want) {
				t.Errorf("getExtraAltNames() = %v, want %v", got, tt.want)
			}
		})
	}
}

// TestFillInCertificateContent tests the fillInCertificateContent function
func TestFillInCertificateContent(t *testing.T) {
	scheme := runtime.NewScheme()
	_ = bkev1beta1.AddToScheme(scheme)
	fakeClient := fake.NewClientBuilder().WithScheme(scheme).Build()

	testCertBytes := []byte("test-cert")
	testKeyBytes := []byte("test-key")
	certName := "test-cert"

	tests := []struct {
		name    string
		isCA    bool
		checkCA bool
	}{
		{
			name:    "CA certificate",
			isCA:    true,
			checkCA: true,
		},
		{
			name:    "non-CA certificate",
			isCA:    false,
			checkCA: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			generator := NewKubernetesCertGenerator(context.TODO(), fakeClient, bkeCluster)
			generator.fillInCertificateContent(testCertBytes, testKeyBytes, certName, tt.isCA)

			if tt.checkCA {
				if generator.caCertificatesContent == nil {
					t.Error("caCertificatesContent should not be nil")
				}
				if data, ok := generator.caCertificatesContent[certName]; !ok {
					t.Error("CA certificate should be in caCertificatesContent")
				} else {
					if string(data[TLSCrtDataName]) != string(testCertBytes) {
						t.Errorf("certificate data mismatch")
					}
				}
			} else {
				if generator.certificatesContent == nil {
					t.Error("certificatesContent should not be nil")
				}
				if data, ok := generator.certificatesContent[certName]; !ok {
					t.Error("certificate should be in certificatesContent")
				} else {
					if string(data[TLSCrtDataName]) != string(testCertBytes) {
						t.Errorf("certificate data mismatch")
					}
				}
			}
		})
	}
}

// TestValidateGlobalCASecret tests the validateGlobalCASecret function
func TestValidateGlobalCASecret(t *testing.T) {
	scheme := runtime.NewScheme()
	_ = bkev1beta1.AddToScheme(scheme)
	fakeClient := fake.NewClientBuilder().WithScheme(scheme).Build()
	generator := NewKubernetesCertGenerator(context.TODO(), fakeClient, bkeCluster)

	validCertBytes, validKeyBytes := createValidTestCertAndKey()
	invalidCertBytes := []byte("invalid-cert")

	tests := []struct {
		name    string
		secret  *corev1.Secret
		wantErr bool
	}{
		{
			name:    "valid secret",
			secret:  createSecretWithData(validCertBytes, validKeyBytes),
			wantErr: false,
		},
		{
			name:    "secret with nil data",
			secret:  &corev1.Secret{Data: nil},
			wantErr: true,
		},
		{
			name:    "secret missing cert",
			secret:  createSecretWithData(nil, validKeyBytes),
			wantErr: true,
		},
		{
			name:    "secret missing key",
			secret:  createSecretWithData(validCertBytes, nil),
			wantErr: true,
		},
		{
			name:    "secret with empty cert",
			secret:  createSecretWithData([]byte{}, validKeyBytes),
			wantErr: true,
		},
		{
			name:    "secret with invalid cert",
			secret:  createSecretWithData(invalidCertBytes, validKeyBytes),
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := generator.validateGlobalCASecret(tt.secret)
			if (err != nil) != tt.wantErr {
				t.Errorf("validateGlobalCASecret() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

// TestApplyAltNamesToCert tests the applyAltNamesToCert function
func TestApplyAltNamesToCert(t *testing.T) {
	scheme := runtime.NewScheme()
	_ = bkev1beta1.AddToScheme(scheme)
	fakeClient := fake.NewClientBuilder().WithScheme(scheme).Build()
	generator := NewKubernetesCertGenerator(context.TODO(), fakeClient, bkeCluster)

	cert := pkiutil.BKECertAPIServer()
	altNames := &certutil.AltNames{
		DNSNames: []string{"test.example.com"},
		IPs:      []net.IP{net.ParseIP("192.168.1.1")},
	}
	extraAltNames := []string{"extra.example.com"}

	err := generator.applyAltNamesToCert(cert, altNames, extraAltNames)
	if err != nil {
		t.Errorf("applyAltNamesToCert() error = %v", err)
	}

	if len(cert.Config.AltNames.DNSNames) == 0 {
		t.Error("DNSNames should not be empty")
	}
	if len(cert.Config.AltNames.IPs) == 0 {
		t.Error("IPs should not be empty")
	}
}

// createTestCertWithServerAuth creates a test certificate with server auth
func createTestCertWithServerAuth() *x509.Certificate {
	return &x509.Certificate{
		ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
}

// createTestCertWithClientAuth creates a test certificate with client auth only
func createTestCertWithClientAuth() *x509.Certificate {
	return &x509.Certificate{
		ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth},
	}
}

// createTestCertWithoutAuth creates a test certificate without auth
func createTestCertWithoutAuth() *x509.Certificate {
	return &x509.Certificate{
		ExtKeyUsage: []x509.ExtKeyUsage{},
	}
}

// createValidTestCertAndKey creates valid test certificate and key bytes
func createValidTestCertAndKey() ([]byte, []byte) {
	cert := pkiutil.BKECertRootCA()
	caCert, caKey, _ := pkiutil.NewCertificateAuthority(cert)
	return pkiutil.EncodeCertToPEM(caCert), pkiutil.EncodeKeyToPEM(caKey)
}

// createSecretWithData creates a secret with certificate and key data
func createSecretWithData(certBytes, keyBytes []byte) *corev1.Secret {
	data := make(map[string][]byte)
	if certBytes != nil {
		data[TLSCrtDataName] = certBytes
	}
	if keyBytes != nil {
		data[TLSKeyDataName] = keyBytes
	}
	return &corev1.Secret{Data: data}
}

// equalStringSlices checks if two string slices are equal
func equalStringSlices(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// TestConfigKubeConfig tests the ConfigKubeConfig function
func TestConfigKubeConfig(t *testing.T) {
	scheme := runtime.NewScheme()
	_ = bkev1beta1.AddToScheme(scheme)
	fakeClient := fake.NewClientBuilder().WithScheme(scheme).Build()

	tests := []struct {
		name           string
		endpoint       string
		expectedResult string
	}{
		{
			name:           "empty endpoint uses default",
			endpoint:       "",
			expectedResult: bkeCluster.Spec.ControlPlaneEndpoint.String(),
		},
		{
			name:           "non-empty endpoint",
			endpoint:       "192.168.1.1:6443",
			expectedResult: "192.168.1.1:6443",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			generator := NewKubernetesCertGenerator(context.TODO(), fakeClient, bkeCluster)
			generator.ConfigKubeConfig(tt.endpoint)
			if generator.kubeConfigEndpoint != tt.expectedResult {
				t.Errorf("kubeConfigEndpoint = %v, want %v", generator.kubeConfigEndpoint, tt.expectedResult)
			}
			if !generator.needCreateKubeConfig {
				t.Error("needCreateKubeConfig should be true")
			}
		})
	}
}

// TestSetCertsCAName tests the SetCertsCAName function
func TestSetCertsCAName(t *testing.T) {
	scheme := runtime.NewScheme()
	_ = bkev1beta1.AddToScheme(scheme)
	fakeClient := fake.NewClientBuilder().WithScheme(scheme).Build()

	tests := []struct {
		name           string
		isUserCustomCA bool
		bkeCerts       pkiutil.Certificates
		expectCAName   string
	}{
		{
			name:           "isUserCustomCA true with CA cert",
			isUserCustomCA: true,
			bkeCerts:       pkiutil.Certificates{pkiutil.BKECertRootCA()},
			expectCAName:   "global-ca",
		},
		{
			name:           "isUserCustomCA false with CA cert",
			isUserCustomCA: false,
			bkeCerts:       pkiutil.Certificates{pkiutil.BKECertRootCA()},
			expectCAName:   "",
		},
		{
			name:           "isUserCustomCA true with FrontProxyCA",
			isUserCustomCA: true,
			bkeCerts:       pkiutil.Certificates{pkiutil.BKECertFrontProxyCA()},
			expectCAName:   "global-ca",
		},
		{
			name:           "isUserCustomCA true with EtcdCA",
			isUserCustomCA: true,
			bkeCerts:       pkiutil.Certificates{pkiutil.BKECertEtcdCA()},
			expectCAName:   "global-ca",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			generator := NewKubernetesCertGenerator(context.TODO(), fakeClient, bkeCluster)
			generator.bkeCerts = tt.bkeCerts
			generator.isUserCustomCA = tt.isUserCustomCA
			generator.SetCertsCAName()

			if len(generator.bkeCerts) > 0 {
				cert := generator.bkeCerts[0]
				if cert.CAName != tt.expectCAName {
					t.Errorf("CAName = %v, want %v", cert.CAName, tt.expectCAName)
				}
			}
		})
	}
}

// TestIsHACluster tests the IsHACluster function
func TestIsHACluster(t *testing.T) {
	clusterWithHAEndpoint := &bkev1beta1.BKECluster{
		Spec: confv1beta1.BKEClusterSpec{
			ControlPlaneEndpoint: confv1beta1.APIEndpoint{
				Host: "ha.example.com",
				Port: 6443,
			},
			ClusterConfig: &confv1beta1.BKEConfig{
				Nodes: []confv1beta1.Node{
					{IP: "192.168.1.1"},
				},
			},
		},
	}

	clusterWithNodeIP := &bkev1beta1.BKECluster{
		Spec: confv1beta1.BKEClusterSpec{
			ControlPlaneEndpoint: confv1beta1.APIEndpoint{
				Host: "192.168.1.1",
				Port: 6443,
			},
			ClusterConfig: &confv1beta1.BKEConfig{
				Nodes: []confv1beta1.Node{
					{IP: "192.168.1.1"},
				},
			},
		},
	}

	clusterWithoutEndpoint := &bkev1beta1.BKECluster{
		Spec: confv1beta1.BKEClusterSpec{},
	}

	tests := []struct {
		name       string
		bkeCluster *bkev1beta1.BKECluster
		want       bool
	}{
		{
			name:       "HA cluster with domain endpoint",
			bkeCluster: clusterWithHAEndpoint,
			want:       true,
		},
		{
			name:       "non-HA cluster with node IP",
			bkeCluster: clusterWithNodeIP,
			want:       false,
		},
		{
			name:       "cluster without endpoint",
			bkeCluster: clusterWithoutEndpoint,
			want:       false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := IsHACluster(tt.bkeCluster)
			if got != tt.want {
				t.Errorf("IsHACluster() = %v, want %v", got, tt.want)
			}
		})
	}
}

// TestTryLoadGlobalCAFromSecret tests the tryLoadGlobalCAFromSecret function
func TestTryLoadGlobalCAFromSecret(t *testing.T) {
	scheme := runtime.NewScheme()
	_ = bkev1beta1.AddToScheme(scheme)
	_ = corev1.AddToScheme(scheme)
	fakeClient := fake.NewClientBuilder().WithScheme(scheme).Build()
	generator := NewKubernetesCertGenerator(context.TODO(), fakeClient, bkeCluster)

	validCertBytes, validKeyBytes := createValidTestCertAndKey()
	validSecret := createSecretWithData(validCertBytes, validKeyBytes)
	validSecret.Namespace = GlobalCANamespace
	validSecret.Name = GlobalCASecretName

	tests := []struct {
		name        string
		clientSetup func() client.Client
		expectFound bool
		expectError bool
	}{
		{
			name:        "secret not found",
			clientSetup: func() client.Client { return fake.NewClientBuilder().WithScheme(scheme).Build() },
			expectFound: false,
			expectError: false,
		},
		{
			name: "valid secret found",
			clientSetup: func() client.Client {
				return fake.NewClientBuilder().WithScheme(scheme).WithObjects(validSecret).Build()
			},
			expectFound: true,
			expectError: false,
		},
		{
			name: "invalid secret data",
			clientSetup: func() client.Client {
				invalidSecret := &corev1.Secret{
					ObjectMeta: metav1.ObjectMeta{
						Namespace: GlobalCANamespace,
						Name:      GlobalCASecretName,
					},
					Data: nil,
				}
				return fake.NewClientBuilder().WithScheme(scheme).WithObjects(invalidSecret).Build()
			},
			expectFound: false,
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			generator.client = tt.clientSetup()
			data, found, err := generator.tryLoadGlobalCAFromSecret()

			if tt.expectError && err == nil {
				t.Errorf("tryLoadGlobalCAFromSecret() expected error but got nil")
			}
			if !tt.expectError && err != nil {
				t.Errorf("tryLoadGlobalCAFromSecret() unexpected error = %v", err)
			}
			if found != tt.expectFound {
				t.Errorf("tryLoadGlobalCAFromSecret() found = %v, want %v", found, tt.expectFound)
			}
			if tt.expectFound && data == nil {
				t.Error("tryLoadGlobalCAFromSecret() should return data when found")
			}
		})
	}
}

// TestCreateGlobalCASecret tests the createGlobalCASecret function
func TestCreateGlobalCASecret(t *testing.T) {
	scheme := createSchemeWithCoreV1()
	testData := createTestGlobalCAData()

	tests := []struct {
		name          string
		bkeCluster    *bkev1beta1.BKECluster
		clientSetup   func() client.Client
		expectError   bool
		expectErrType string
	}{
		{
			name:       "successful create with bkeCluster",
			bkeCluster: bkeCluster,
			clientSetup: func() client.Client {
				return fake.NewClientBuilder().WithScheme(scheme).Build()
			},
			expectError: false,
		},
		{
			name:       "already exists error",
			bkeCluster: bkeCluster,
			clientSetup: func() client.Client {
				return &alreadyExistsClient{Client: fake.NewClientBuilder().WithScheme(scheme).Build()}
			},
			expectError:   true,
			expectErrType: "already exists",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fakeClient := tt.clientSetup()
			generator := NewKubernetesCertGenerator(context.TODO(), fakeClient, tt.bkeCluster)
			err := generator.createGlobalCASecret(testData)
			verifyCreateGlobalCASecretError(t, err, tt.expectError, tt.expectErrType)
		})
	}
}

// TestLoadCaCertContent tests the loadCaCertContent function
func TestLoadCaCertContent(t *testing.T) {
	scheme := runtime.NewScheme()
	_ = bkev1beta1.AddToScheme(scheme)
	_ = corev1.AddToScheme(scheme)

	validCertBytes, validKeyBytes := createValidTestCertAndKey()
	caSecret := createSecretWithData(validCertBytes, validKeyBytes)
	caSecret.Namespace = "default"
	caSecret.Name = "test-ca"

	tests := []struct {
		name        string
		clientSetup func() client.Client
		expectError bool
	}{
		{
			name: "secrets not found",
			clientSetup: func() client.Client {
				return fake.NewClientBuilder().WithScheme(scheme).Build()
			},
			expectError: false,
		},
		{
			name: "secret found and loaded",
			clientSetup: func() client.Client {
				return fake.NewClientBuilder().WithScheme(scheme).WithObjects(caSecret).Build()
			},
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			generator := NewKubernetesCertGenerator(context.TODO(), tt.clientSetup(), bkeCluster)
			generator.certClusterName = "test"
			err := generator.loadCaCertContent()
			if (err != nil) != tt.expectError {
				t.Errorf("loadCaCertContent() error = %v, wantErr %v", err, tt.expectError)
			}
		})
	}
}

// createSchemeWithCoreV1 creates a scheme with CoreV1 and BKE types
func createSchemeWithCoreV1() *runtime.Scheme {
	scheme := runtime.NewScheme()
	_ = bkev1beta1.AddToScheme(scheme)
	_ = corev1.AddToScheme(scheme)
	return scheme
}

// createTestGlobalCAData creates test data for global CA
func createTestGlobalCAData() map[string][]byte {
	return map[string][]byte{
		TLSCrtDataName: []byte("test-cert"),
		TLSKeyDataName: []byte("test-key"),
	}
}

// verifyCreateGlobalCASecretError verifies the error from createGlobalCASecret
func verifyCreateGlobalCASecretError(t *testing.T, err error, expectError bool, expectErrType string) {
	if expectError {
		if err == nil {
			t.Errorf("createGlobalCASecret() expected error but got nil")
		} else if expectErrType != "" {
			if !strings.Contains(err.Error(), expectErrType) {
				t.Errorf("createGlobalCASecret() error = %v, want error containing %v", err, expectErrType)
			}
		}
	} else {
		if err != nil {
			t.Errorf("createGlobalCASecret() unexpected error = %v", err)
		}
	}
}

// alreadyExistsClient is a test client that returns AlreadyExists error on Create
type alreadyExistsClient struct {
	client.Client
}

// Create returns AlreadyExists error for testing
func (c *alreadyExistsClient) Create(ctx context.Context, obj client.Object, opts ...client.CreateOption) error {
	return apierrors.NewAlreadyExists(corev1.Resource("secret"), obj.GetName())
}
