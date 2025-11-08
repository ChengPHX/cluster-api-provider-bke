package pkiutil

import (
	"crypto/rsa"
	"crypto/x509"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"k8s.io/client-go/tools/clientcmd"
)

const (
	// 测试常量
	testClusterName  = "test-cluster"
	testFileName     = "kubeconfig"
	testServerPort   = "6443"
	testHostIPOctet1 = 127
	testHostIPOctet2 = 0
	testHostIPOctet3 = 0
	testHostIPOctet4 = 1
)

// testHostIP 生成测试用的主机IP地址
func testHostIP() string {
	return formatIPv4(testHostIPOctet1, testHostIPOctet2, testHostIPOctet3, testHostIPOctet4)
}

// formatIPv4 格式化IPv4地址
func formatIPv4(a, b, c, d byte) string {
	return fmt.Sprintf("%d.%d.%d.%d", a, b, c, d)
}

// testTempDir 创建临时测试目录
func testTempDir(t *testing.T) string {
	t.Helper()
	dir, err := os.MkdirTemp("", "kubeconfig-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	return dir
}

// testKubeConfigGenerater 创建测试用的 KubeConfigGenerater
func testKubeConfigGenerater(t *testing.T, pkiPath string) *KubeConfigGenerater {
	t.Helper()
	return NewKubeConfigGenerater(pkiPath, testClusterName, testFileName, testServerPort, testHostIP())
}

// testCACertAndKey 创建测试用的CA证书和密钥
func testCACertAndKey(t *testing.T, pkiPath string) (*x509.Certificate, *rsa.PrivateKey) {
	t.Helper()
	caCertSpec := BKECertRootCA()
	caCertSpec.PkiPath = pkiPath

	caKey, err := newPrivateKey()
	if err != nil {
		t.Fatalf("Failed to generate CA key: %v", err)
	}

	caCert, err := newSelfSignedCACert(caCertSpec, caKey)
	if err != nil {
		t.Fatalf("Failed to generate CA cert: %v", err)
	}

	// 写入文件以便后续测试使用
	if err := WriteCertAndKey(caCertSpec, caCert, caKey); err != nil {
		t.Fatalf("Failed to write CA cert and key: %v", err)
	}

	return caCert, caKey
}

// validateKubeConfigFile 验证kubeconfig文件已创建且可以解析
func validateKubeConfigFile(t *testing.T, generater *KubeConfigGenerater) {
	t.Helper()
	kubeConfigPath := pathForKubeConfig(generater.BKECertSpec)
	if _, err := os.Stat(kubeConfigPath); os.IsNotExist(err) {
		t.Errorf("Expected kubeconfig file to exist at %s", kubeConfigPath)
		return
	}

	_, err := clientcmd.LoadFromFile(kubeConfigPath)
	if err != nil {
		t.Errorf("Failed to load kubeconfig: %v", err)
	}
}

// createClientCertAndKey 创建测试用的客户端证书和密钥
func createClientCertAndKey(t *testing.T, pkiPath string, caCert *x509.Certificate, caKey *rsa.PrivateKey) (*x509.Certificate, *rsa.PrivateKey) {
	t.Helper()
	clientKey, err := newPrivateKey()
	if err != nil {
		t.Fatalf("Failed to generate client key: %v", err)
	}

	clientCertSpec := BKEAdminKubeConfig()
	clientCert, err := newSignedCert(clientCertSpec, clientKey, caCert, caKey)
	if err != nil {
		t.Fatalf("Failed to generate client cert: %v", err)
	}

	return clientCert, clientKey
}

// kubeConfigTestEnv kubeconfig测试环境结构体
type kubeConfigTestEnv struct {
	pkiPath    string
	generater  *KubeConfigGenerater
	caCert     *x509.Certificate
	caKey      *rsa.PrivateKey
	clientCert *x509.Certificate
	clientKey  *rsa.PrivateKey
}

// setupKubeConfigTest 设置kubeconfig测试环境
func setupKubeConfigTest(t *testing.T) *kubeConfigTestEnv {
	t.Helper()
	pkiPath := testTempDir(t)
	generater := testKubeConfigGenerater(t, pkiPath)
	generater.userName = "test-user"
	caCert, caKey := testCACertAndKey(t, pkiPath)
	clientCert, clientKey := createClientCertAndKey(t, pkiPath, caCert, caKey)
	return &kubeConfigTestEnv{
		pkiPath:    pkiPath,
		generater:  generater,
		caCert:     caCert,
		caKey:      caKey,
		clientCert: clientCert,
		clientKey:  clientKey,
	}
}

// TestNewKubeConfigGenerater 测试构造函数
func TestNewKubeConfigGenerater(t *testing.T) {
	pkiPath := testTempDir(t)
	defer os.RemoveAll(pkiPath)

	generater := NewKubeConfigGenerater(pkiPath, testClusterName, testFileName, testServerPort, testHostIP())

	if generater == nil {
		t.Fatal("NewKubeConfigGenerater returned nil")
	}
	if generater.pkiPath != pkiPath {
		t.Errorf("Expected pkiPath %s, got %s", pkiPath, generater.pkiPath)
	}
	if generater.clusterName != testClusterName {
		t.Errorf("Expected clusterName %s, got %s", testClusterName, generater.clusterName)
	}
	if generater.fileName != testFileName {
		t.Errorf("Expected fileName %s, got %s", testFileName, generater.fileName)
	}
	if generater.serverPort != testServerPort {
		t.Errorf("Expected serverPort %s, got %s", testServerPort, generater.serverPort)
	}
	if generater.hostIP != testHostIP() {
		t.Errorf("Expected hostIP %s, got %s", testHostIP(), generater.hostIP)
	}
}

// TestKubeConfigGenerater_Server 测试server方法
func TestKubeConfigGenerater_Server(t *testing.T) {
	pkiPath := testTempDir(t)
	defer os.RemoveAll(pkiPath)

	generater := testKubeConfigGenerater(t, pkiPath)
	expectedServer := "https://" + testHostIP() + ":" + testServerPort
	actualServer := generater.server()

	if actualServer != expectedServer {
		t.Errorf("Expected server %s, got %s", expectedServer, actualServer)
	}
}

// TestKubeConfigGenerater_ContextName 测试contextName方法
func TestKubeConfigGenerater_ContextName(t *testing.T) {
	pkiPath := testTempDir(t)
	defer os.RemoveAll(pkiPath)

	generater := testKubeConfigGenerater(t, pkiPath)
	generater.userName = "test-user"
	expectedContextName := "test-user@" + testClusterName
	actualContextName := generater.contextName()

	if actualContextName != expectedContextName {
		t.Errorf("Expected contextName %s, got %s", expectedContextName, actualContextName)
	}
}

// TestKubeConfigGenerater_NewKubeConfigCfg 测试newKubeConfigCfg方法
func TestKubeConfigGenerater_NewKubeConfigCfg(t *testing.T) {
	env := setupKubeConfigTest(t)
	defer os.RemoveAll(env.pkiPath)

	cfg := env.generater.newKubeConfigCfg(env.caCert, env.clientCert, env.clientKey)

	if cfg.CurrentContext != env.generater.contextName() {
		t.Errorf("Expected CurrentContext %s, got %s", env.generater.contextName(), cfg.CurrentContext)
	}
	if cfg.Clusters[testClusterName] == nil {
		t.Error("Expected cluster to be set")
	}
	if cfg.Contexts[env.generater.contextName()] == nil {
		t.Error("Expected context to be set")
	}
	if cfg.AuthInfos[env.generater.userName] == nil {
		t.Error("Expected authInfo to be set")
	}
}

// TestPathForKubeConfig 测试pathForKubeConfig函数
func TestPathForKubeConfig(t *testing.T) {
	pkiPath := testTempDir(t)
	defer os.RemoveAll(pkiPath)

	certSpec := BKEAdminKubeConfig()
	certSpec.PkiPath = pkiPath
	expectedPath := filepath.Join(pkiPath, certSpec.BaseName+".conf")
	actualPath := pathForKubeConfig(certSpec)

	if actualPath != expectedPath {
		t.Errorf("Expected path %s, got %s", expectedPath, actualPath)
	}
}

// TestPathForKubeConfig_EmptyPkiPath 测试空PkiPath的情况
func TestPathForKubeConfig_EmptyPkiPath(t *testing.T) {
	certSpec := BKEAdminKubeConfig()
	certSpec.PkiPath = ""
	actualPath := pathForKubeConfig(certSpec)

	if actualPath == "" {
		t.Error("Expected path to be non-empty")
	}
	if certSpec.PkiPath == "" {
		t.Error("Expected PkiPath to be set to default")
	}
}

// TestKubeConfigGenerater_LoadOrGenerateClientCertAndKey_Generate 测试生成证书和密钥
func TestKubeConfigGenerater_LoadOrGenerateClientCertAndKey_Generate(t *testing.T) {
	pkiPath := testTempDir(t)
	defer os.RemoveAll(pkiPath)

	generater := testKubeConfigGenerater(t, pkiPath)
	generater.BKECertSpec = BKEAdminKubeConfig()
	generater.BKECertSpec.PkiPath = pkiPath

	caCert, caKey := testCACertAndKey(t, pkiPath)

	result, err := generater.loadOrGenerateClientCertAndKey(caCert, caKey)
	if err != nil {
		t.Fatalf("loadOrGenerateClientCertAndKey failed: %v", err)
	}

	if result == nil {
		t.Fatal("Expected result to be non-nil")
	}
	if result.Cert == nil {
		t.Error("Expected Cert to be non-nil")
	}
	if result.Key == nil {
		t.Error("Expected Key to be non-nil")
	}
	if result.LoadedFromLocal {
		t.Error("Expected LoadedFromLocal to be false")
	}
}

// TestKubeConfigGenerater_LoadOrGenerateClientCertAndKey_Load 测试加载已存在的证书和密钥
// 验证当证书和密钥文件已存在时，函数能够正确加载并返回，且LoadedFromLocal标志为true
func TestKubeConfigGenerater_LoadOrGenerateClientCertAndKey_Load(t *testing.T) {
	pkiPath := testTempDir(t)
	defer os.RemoveAll(pkiPath)

	generater := testKubeConfigGenerater(t, pkiPath)
	generater.BKECertSpec = BKEAdminKubeConfig()
	generater.BKECertSpec.PkiPath = pkiPath
	caCert, caKey := testCACertAndKey(t, pkiPath)

	// 生成并写入证书和密钥文件，模拟文件已存在的情况
	expectedKey, err := newPrivateKey()
	if err != nil {
		t.Fatalf("Failed to generate client key: %v", err)
	}
	expectedCert, err := newSignedCert(generater.BKECertSpec, expectedKey, caCert, caKey)
	if err != nil {
		t.Fatalf("Failed to generate client cert: %v", err)
	}
	if err := WriteCertAndKey(generater.BKECertSpec, expectedCert, expectedKey); err != nil {
		t.Fatalf("Failed to write cert and key: %v", err)
	}

	// 测试加载已存在的文件
	result, err := generater.loadOrGenerateClientCertAndKey(caCert, caKey)
	if err != nil {
		t.Fatalf("loadOrGenerateClientCertAndKey failed: %v", err)
	}

	// 验证返回结果和加载的数据正确性
	if result == nil || !result.LoadedFromLocal || result.Cert == nil || result.Key == nil {
		t.Error("Expected valid result with LoadedFromLocal=true when files exist")
	}
	if result.Cert.SerialNumber.Cmp(expectedCert.SerialNumber) != 0 {
		t.Error("Loaded cert serial number does not match expected")
	}
	if result.Key.N.Cmp(expectedKey.N) != 0 {
		t.Error("Loaded key modulus does not match expected")
	}
}

// TestKubeConfigGenerater_Generate_InvalidFileName 测试无效文件名
func TestKubeConfigGenerater_Generate_InvalidFileName(t *testing.T) {
	pkiPath := testTempDir(t)
	defer os.RemoveAll(pkiPath)

	generater := NewKubeConfigGenerater(pkiPath, testClusterName, "invalid-name", testServerPort, testHostIP())

	err := generater.Generate()
	if err == nil {
		t.Error("Expected error for invalid fileName")
	}
}

// TestKubeConfigGenerater_Generate_MissingCA 测试缺少CA证书的情况
func TestKubeConfigGenerater_Generate_MissingCA(t *testing.T) {
	pkiPath := testTempDir(t)
	defer os.RemoveAll(pkiPath)

	generater := testKubeConfigGenerater(t, pkiPath)

	err := generater.Generate()
	if err == nil {
		t.Error("Expected error when CA cert is missing")
	}
}

// TestKubeConfigGenerater_NewKubeConfigCfg_Structure 测试kubeconfig结构完整性
func TestKubeConfigGenerater_NewKubeConfigCfg_Structure(t *testing.T) {
	env := setupKubeConfigTest(t)
	defer os.RemoveAll(env.pkiPath)

	cfg := env.generater.newKubeConfigCfg(env.caCert, env.clientCert, env.clientKey)

	// 验证集群配置
	cluster := cfg.Clusters[testClusterName]
	if cluster == nil {
		t.Fatal("Expected cluster to exist")
	}
	if cluster.Server != env.generater.server() {
		t.Errorf("Expected server %s, got %s", env.generater.server(), cluster.Server)
	}
	if len(cluster.CertificateAuthorityData) == 0 {
		t.Error("Expected CertificateAuthorityData to be set")
	}

	// 验证上下文配置
	contextName := env.generater.contextName()
	context := cfg.Contexts[contextName]
	if context == nil {
		t.Fatal("Expected context to exist")
	}
	if context.Cluster != testClusterName {
		t.Errorf("Expected cluster %s, got %s", testClusterName, context.Cluster)
	}
	if context.AuthInfo != env.generater.userName {
		t.Errorf("Expected authInfo %s, got %s", env.generater.userName, context.AuthInfo)
	}

	// 验证认证信息
	authInfo := cfg.AuthInfos[env.generater.userName]
	if authInfo == nil {
		t.Fatal("Expected authInfo to exist")
	}
	if len(authInfo.ClientCertificateData) == 0 {
		t.Error("Expected ClientCertificateData to be set")
	}
	if len(authInfo.ClientKeyData) == 0 {
		t.Error("Expected ClientKeyData to be set")
	}
}

// TestKubeConfigGenerater_NewKubeConfigCfg_CurrentContext 测试当前上下文设置
func TestKubeConfigGenerater_NewKubeConfigCfg_CurrentContext(t *testing.T) {
	env := setupKubeConfigTest(t)
	defer os.RemoveAll(env.pkiPath)

	cfg := env.generater.newKubeConfigCfg(env.caCert, env.clientCert, env.clientKey)
	expectedContextName := env.generater.contextName()

	if cfg.CurrentContext != expectedContextName {
		t.Errorf("Expected CurrentContext %s, got %s", expectedContextName, cfg.CurrentContext)
	}
}

// TestGenerateKubeConfig 测试生成kubeconfig的完整流程（兼容旧测试）
func TestGenerateKubeConfig(t *testing.T) {
	pkiPath := testTempDir(t)
	defer os.RemoveAll(pkiPath)

	clusterName := "upgrade-test"
	fileName := "kubeconfig"
	serverPort := testServerPort

	generater := NewKubeConfigGenerater(pkiPath, clusterName, fileName, serverPort, testHostIP())

	// 创建CA证书和密钥
	testCACertAndKey(t, pkiPath)

	err := generater.Generate()
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}

	validateKubeConfigFile(t, generater)
}
