package certs

import (
	"context"
	"net"
	"testing"

	"gopkg.openfuyao.cn/bkeagent/utils/pkiutil"
	confv1beta1 "gopkg.openfuyao.cn/bkecommon/cluster/api/v1beta1"
	bkeinit "gopkg.openfuyao.cn/bkecommon/cluster/initialize"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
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

func TestGenerateCert(t *testing.T) {
	// create a client
	c, err := client.New(ctrl.GetConfigOrDie(), client.Options{})
	if err != nil {
		t.Fatal(err)
	}
	cfg := bkeinit.BkeConfig(*bkeCluster.Spec.ClusterConfig)
	bkeinit.SetDefaultBKEConfig(&cfg)

	generator := NewKubernetesCertGenerator(context.TODO(), c, bkeCluster)
	if err := generator.LookUpOrGenerate(); err != nil {
		t.Fatal(err)
	}
	if err := generator.VerifyCertificateSans(); err != nil {
		t.Fatal(err)
	}
	if err := generator.VerifyExpirationTime(); err != nil {
		t.Fatal(err)
	}
}

func TestGenerateKubeconfig(t *testing.T) {
	c, err := client.New(ctrl.GetConfigOrDie(), client.Options{})
	if err != nil {
		t.Fatal(err)
	}
	cfg := bkeinit.BkeConfig(*bkeCluster.Spec.ClusterConfig)
	bkeinit.SetDefaultBKEConfig(&cfg)

	generator := NewKubernetesCertGenerator(context.TODO(), c, bkeCluster)
	generator.ConfigKubeConfig(net.JoinHostPort("3.3.3.3", "6443"))
	if err := generator.LookUpOrGenerate(); err != nil {
		t.Fatal(err)
	}
}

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
