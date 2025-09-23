package phaseutil

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/pkg/errors"
	"gopkg.in/yaml.v3"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/client-go/dynamic"
	"k8s.io/client-go/kubernetes"
	cmdutil "k8s.io/kubectl/pkg/cmd/util"
	kubedrain "k8s.io/kubectl/pkg/drain"

	bkev1beta1 "gopkg.openfuyao.cn/cluster-api-provider-bke/api/v1beta1"
	"gopkg.openfuyao.cn/cluster-api-provider-bke/utils"
	"gopkg.openfuyao.cn/cluster-api-provider-bke/utils/constant"
)

type UpgradeStrategy string

const (
	UpgradePolicyRolling UpgradeStrategy = "rolling"
	UpgradePolicyDrain   UpgradeStrategy = "proportion"
)

// writer implements io.Writer interface as a pass-through for klog.
type writer struct {
	logFunc func(reason, msg string, args ...interface{})
}

// Write passes string(p) into writer's logFunc and always returns len(p).
func (w writer) Write(p []byte) (n int, err error) {
	msg := string(p)
	msg = strings.TrimSuffix(msg, "\n")
	w.logFunc(constant.DrainNodeReason, msg)
	return len(p), nil
}

func NewDrainer(ctx context.Context, cs kubernetes.Interface, dynamicClient dynamic.Interface, dryRun bool, log *bkev1beta1.BKELogger) *kubedrain.Helper {
	var dryRunStrategy cmdutil.DryRunStrategy
	if dryRun {
		dryRunStrategy = cmdutil.DryRunServer
	}
	return &kubedrain.Helper{
		Client:              cs,
		Ctx:                 ctx,
		Force:               true,
		IgnoreAllDaemonSets: true,
		DeleteEmptyDirData:  true,
		GracePeriodSeconds:  -1,
		DryRunStrategy:      dryRunStrategy,
		// If a pod is not evicted in 20 seconds, retry the eviction next time the
		// machine gets reconciled again (to allow other machines to be reconciled).
		Timeout: 20 * time.Second,
		OnPodDeletedOrEvicted: func(pod *corev1.Pod, usingEviction bool) {
			verbStr := "Deleted"
			if usingEviction {
				verbStr = "Evicted"
			}
			log.Info(constant.DrainNodeReason, fmt.Sprintf("%s pod %q from Node", verbStr, utils.ClientObjNS(pod)))
		},
		Out:    writer{log.Info},
		ErrOut: writer{log.Error},
	}
}

type ImageUpdate struct {
	ImageName string // 镜像名称（不带tag）
	PodPrefix string // Pod名称前缀
	NameSpace string // Pod归属命名空间
	NewTag    string // 新的镜像tag
}

type PatchConfig struct {
	Registry          Registry       `json:"registry" yaml:"registry"`
	OpenFuyaoVersion  string         `json:"openfuyaoVersion" yaml:"openfuyaoVersion"`
	ContainerdVersion string         `json:"containerdVersion" yaml:"containerdVersion"`
	KubernetesVersion string         `json:"kubernetesVersion" yaml:"kubernetesVersion"`
	Repos             []Repo         `json:"repos" yaml:"repos"`
	Files             []FileDownload `json:"files" yaml:"files"`
}

type Registry struct {
	ImageAddress string   `json:"imageAddress" yaml:"imageAddress"`
	Architecture []string `json:"architecture" yaml:"architecture"`
}

type Repo struct {
	Architecture []string   `json:"architecture" yaml:"architecture"`
	IsKubernetes bool       `json:"isKubernetes" yaml:"isKubernetes"`
	SubImages    []SubImage `json:"subImages" yaml:"subImages"`
}

type SubImage struct {
	SourceRepo string  `json:"sourceRepo" yaml:"sourceRepo"`
	TargetRepo string  `json:"targetRepo" yaml:"targetRepo"`
	Images     []Image `json:"images" yaml:"images"`
}

type Image struct {
	Name        string    `json:"name" yaml:"name"`
	UsedPodInfo []PodInfo `json:"usedPodInfo" yaml:"usedPodInfo"`
	Tag         []string  `json:"tag" yaml:"tag"`
}

type PodInfo struct {
	PodPrefix string `json:"podPrefix" yaml:"podPrefix"`
	NameSpace string `json:"namespace" yaml:"namespace"`
}

type FileDownload struct {
	Address string   `json:"address" yaml:"address"`
	Files   []string `json:"files" yaml:"files"`
}

func GetPatchConfig(fileName string) (*PatchConfig, error) {
	cfg := &PatchConfig{}
	yamlFile, err := os.ReadFile(fileName)
	if err != nil {
		return nil, errors.Errorf("failed to read %s, err %s", fileName, err)
	}
	if err = yaml.Unmarshal(yamlFile, cfg); err != nil {
		return nil, errors.Errorf("Unable to serialize file %s, err %s", fileName, err)
	}
	return cfg, nil
}
