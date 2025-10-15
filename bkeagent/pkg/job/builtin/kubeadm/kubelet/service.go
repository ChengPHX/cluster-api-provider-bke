package kubelet

import (
	"bytes"
	_ "embed"
	"fmt"
	"gopkg.openfuyao.cn/bkeagent/utils"
	confv1beta1 "gopkg.openfuyao.cn/bkecommon/cluster/api/v1beta1"
	"os"
	"path/filepath"
	"text/template"
)

const (
	ServiceDir      = "/etc/systemd/system"
	KubeletFileName = "kubelet.service"
)

var (
	//go:embed kubelet-service.tmpl
	kubeletservice string
)

type ServiceData struct {
	KubeletService *confv1beta1.KubeletService
}

type ServiceGenerator struct {
	ConfigPath string
}

func NewServiceData(configPath string) *ServiceGenerator {
	if configPath == "" {
		configPath = ServiceDir
	}
	return &ServiceGenerator{
		ConfigPath: configPath,
	}
}

func (s *ServiceGenerator) GenerateService(config *confv1beta1.KubeletService) error {
	if config == nil {
		return fmt.Errorf("service config is nil")
	}

	if err := os.MkdirAll(s.ConfigPath, utils.RwxRxRx); err != nil {
		return fmt.Errorf("failed to create drop-in directory: %w", err)
	}

	configContent, err := s.generateServiceContent(config)
	if err != nil {
		return fmt.Errorf("failed to generate content: %w", err)
	}

	ServicePath := filepath.Join(s.ConfigPath, KubeletFileName)
	if err = os.WriteFile(ServicePath, []byte(configContent), utils.RwRR); err != nil {
		return fmt.Errorf("failed to write drop-in file: %w", err)
	}

	return nil
}

func (s *ServiceGenerator) generateServiceContent(config *confv1beta1.KubeletService) (string, error) {
	tmplData := &ServiceData{
		KubeletService: config,
	}

	tpl, err := template.New("kubelet-service").Parse(kubeletservice)
	if err != nil {
		return "", fmt.Errorf("failed to parse template: %w", err)
	}

	var buf bytes.Buffer
	if err = tpl.Execute(&buf, tmplData); err != nil {
		return "", fmt.Errorf("failed to execute template: %w", err)
	}

	return buf.String(), nil
}
