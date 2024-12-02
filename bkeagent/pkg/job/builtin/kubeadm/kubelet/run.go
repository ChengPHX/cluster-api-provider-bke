package kubelet

import (
	"gitee.com/openfuyao/bkeagent/pkg/executor/containerd"
	"gitee.com/openfuyao/bkeagent/pkg/executor/docker"
	"gitee.com/openfuyao/bkeagent/pkg/executor/exec"
	"gitee.com/openfuyao/bkeagent/pkg/job/builtin/plugin"
	"gitee.com/openfuyao/bkeagent/utils"
	"gitee.com/openfuyao/bkeagent/utils/log"
	"gitee.com/openfuyao/bkeagent/utils/mfutil"
	"gitee.com/openfuyao/bkeagent/utils/pkiutil"
	"gitee.com/openfuyao/bkeagent/utils/runtime"
	"gitee.com/openfuyao/bkecommon/cluster/imagehelper"
	bkeinit "gitee.com/openfuyao/bkecommon/cluster/initialize"
	"context"
	_ "embed"
	"fmt"
	"github.com/pkg/errors"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"os"
	"path"
	"path/filepath"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"strings"
	"text/template"
)

const (
	k8sMinSupportVersion = "1.21.1"
)

var (
	//go:embed tmpl/kubelet.conf.tmpl
	kubeletConf string

	Name = "RunKubelet"

	defaultContainerName = "kubelet"

	defaultImageRepo = utils.GetDefaultImageRepo()
)

type kubeletPlugin struct {
	docker     docker.DockerClient
	containerd containerd.ContainerdClient

	exec      exec.Executor
	k8sClient client.Client
	//bkeConfig *bkev1beta1.BKEConfig
}

func New(c client.Client, exec exec.Executor) plugin.Plugin {
	return &kubeletPlugin{
		exec:      exec,
		k8sClient: c,
	}
}

func (kp *kubeletPlugin) Name() string {
	return Name
}

func (kp *kubeletPlugin) Param() map[string]plugin.PluginParam {
	return map[string]plugin.PluginParam{
		"containerName": {
			Key:         "containerName",
			Value:       "",
			Required:    false,
			Default:     defaultContainerName,
			Description: "kubelet container name",
		},
		"phase": {
			Key:         "phase",
			Value:       "",
			Required:    false,
			Default:     utils.InitControlPlane,
			Description: "run kubelet in which phase",
		},
		"kubeletConfigMap": {
			Key:         "kubeletConfigMap",
			Value:       "",
			Required:    false,
			Default:     "",
			Description: "kubelet configmap ns/name from manager cluster",
		},
		"certificatesDir": {
			Key:         "certificatesDir",
			Value:       "",
			Required:    true,
			Default:     pkiutil.GetDefaultPkiPath(),
			Description: "certificates dir",
		},
		"manifestDir": {
			Key:         "manifestDir",
			Value:       "",
			Required:    false,
			Default:     mfutil.GetDefaultManifestsPath(),
			Description: "manifest dir",
		},
		"imageRepo": {
			Key:         "imageRepo",
			Value:       "",
			Required:    false,
			Default:     defaultImageRepo,
			Description: "image repo",
		},
		"kubernetesVersion": {
			Key:         "kubernetesVersion",
			Value:       "",
			Required:    false,
			Default:     "v1.21.1",
			Description: "kubernetes version",
		},
		"clusterDNSDomain": {
			Key:         "clusterDNSDomain",
			Value:       "",
			Required:    false,
			Default:     bkeinit.DefaultServiceDNSDomain,
			Description: "cluster dns domain",
		},
		"clusterDNSIP": {
			Key:         "clusterDNSIP",
			Value:       "",
			Required:    false,
			Default:     bkeinit.DefaultClusterDNSIP,
			Description: "cluster dns ip",
		},
		"hostIP": {
			Key:         "externalHost",
			Value:       "",
			Required:    false,
			Default:     "",
			Description: "host ip",
		},
		"hostName": {
			Key:         "hostName",
			Value:       "",
			Required:    false,
			Default:     utils.HostName(),
			Description: "host name",
		},
		"extraArgs": {
			Key:         "extraArgs",
			Value:       "",
			Required:    false,
			Default:     "",
			Description: "kubelet extra args,example key=value,key=value,splited by ','",
		},
		"extraVolumes": {
			Key:         "extraVolumes",
			Value:       "",
			Required:    false,
			Default:     "",
			Description: "kubelet extra volumes,example hostpath:mountpath;hostpath:mountpath;splited by ';' ",
		},
		"generateKubeletConfig": {
			Key:         "generateKubeletConfig",
			Value:       "true",
			Required:    false,
			Default:     "false",
			Description: "generate kubelet config file",
		},
		"kubeconfigPath": {
			Key:         "kubeconfigPath",
			Value:       "",
			Required:    false,
			Default:     pkiutil.GetDefaultKubeConfigPath(),
			Description: "kubeconfig file path",
		},
		"providerID": {
			Key:         "providerID",
			Value:       "",
			Required:    true,
			Default:     "",
			Description: "set providerID to compatible cluster-api",
		},
		"dataRootDir": {
			Key:         "dataRootDir",
			Value:       "",
			Required:    false,
			Default:     bkeinit.DefaultKubeletRootDir,
			Description: "kubelet data root dir",
		},
		"cgroupDriver": {
			Key:         "cgroupDriver",
			Value:       "",
			Required:    false,
			Default:     bkeinit.DefaultCgroupDriver,
			Description: "kubelet cgroup driver",
		},
	}
}

// Execute implements the plugin.Plugin interface.
// example:
// ["RunKubelet", "containerName=kubelet"]
func (kp *kubeletPlugin) Execute(commands []string) ([]string, error) {
	config, err := plugin.ParseCommands(kp, commands)
	if err != nil {
		return nil, err
	}

	switch config["phase"] {
	case utils.InitControlPlane:
	case utils.JoinControlPlane:
		if err := kp.joinControlPlanePrepare(config); err != nil {
			return nil, err
		}
	case utils.JoinWorker:
		if err := kp.joinWorkerPrepare(config); err != nil {
			return nil, err
		}
	case utils.UpgradeWorker:
		//删除kubelet.sh
		if utils.Exists(utils.GetKubeletScriptPath()) {
			log.Infof("remove %s", utils.GetKubeletScriptPath())
			if err := os.Remove(utils.GetKubeletScriptPath()); err != nil {
				return nil, err
			}
		}
	case utils.UpgradeControlPlane:
		//删除kubelet.sh
		if utils.Exists(utils.GetKubeletScriptPath()) {
			log.Infof("remove %s", utils.GetKubeletScriptPath())
			if err := os.Remove(utils.GetKubeletScriptPath()); err != nil {
				return nil, err
			}
		}
	default:
		return nil, errors.Errorf("phase %s is not supported", config["phase"])
	}

	if config["generateKubeletConfig"] == "true" {
		if err := kp.generateKubeletConfig(config); err != nil {
			return nil, err
		}
	}

	if !utils.Exists(config["manifestDir"]) {
		if err := os.MkdirAll(config["manifestDir"], 0644); err != nil {
			log.Errorf("failed to create dir %s: %v", config["manifestDir"], err)
		}
	}

	config["extraVolumes"] = kp.extraVolumes(config)

	switch runtime.DetectRuntime() {
	case runtime.ContainerRuntimeContainerd:
		containerdClient, err := containerd.NewContainedClient()
		if err != nil {
			return nil, errors.Wrap(err, "failed to create containerd client")
		}
		kp.containerd = containerdClient
		if err := kp.runWithContainerd(config); err != nil {
			return nil, err
		}
	case runtime.ContainerRuntimeDocker:
		dockerClient, err := docker.NewDockerClient()
		if err != nil {
			return nil, errors.Wrap(err, "failed to create docker client")
		}
		kp.docker = dockerClient
		if err := kp.runWithDocker(config); err != nil {
			return nil, err
		}
	default:
		return nil, errors.New("unknown container runtime type")
	}
	return nil, nil
}

func (kp *kubeletPlugin) joinControlPlanePrepare(config map[string]string) error {
	return kp.joinWorkerPrepare(config)
}

// joinWorkerPrepare get kubelet config from manager cluster
func (kp *kubeletPlugin) joinWorkerPrepare(config map[string]string) error {
	if config["generateKubeletConfig"] == "true" {
		return nil
	}

	if kp.k8sClient == nil {
		return errors.New("no manager kubernetes cluster client")
	}
	namespace, name, err := utils.SplitNameSpaceName(config["kubeletConfigMap"])
	if err != nil {
		return err
	}
	kubeletConfigMap := &corev1.ConfigMap{}
	if err := kp.k8sClient.Get(context.Background(), client.ObjectKey{Namespace: namespace, Name: name}, kubeletConfigMap); err != nil {
		if apierrors.IsNotFound(err) {
			if err := kp.generateKubeletConfig(config); err != nil {
				return err
			}
			return nil
		}
		return errors.Wrapf(err, "failed to get kubelet configmap from manager cluster, and generate kubelet config is not enabled")
	}

	return storeKubeletConfig(kubeletConfigMap)
}

func (kp *kubeletPlugin) generateKubeletConfig(config map[string]string) error {
	t, err := template.New("kubeletConfig").Parse(kubeletConf)
	if err != nil {
		return err
	}
	kubeletConfPath := utils.GetKubeletConfPath()
	if err := os.MkdirAll(path.Dir(kubeletConfPath), 0644); err != nil {
		return err
	}
	writer, err := os.OpenFile(kubeletConfPath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0644)
	defer writer.Close()
	if err != nil {
		return err
	}
	if err := t.Execute(writer, config); err != nil {
		return err
	}
	log.Infof("generate kubelet config file in %s", kubeletConfPath)
	return nil
}

func storeKubeletConfig(configMap *corev1.ConfigMap) error {
	if data, ok := configMap.Data["kubelet"]; ok {
		if err := os.MkdirAll(utils.KubeletConfigPath, 0644); err != nil {
			return err
		}
		configFile := filepath.Join(utils.KubeletConfigPath, utils.KubeletConfigFileName)
		if err := os.WriteFile(configFile, []byte(data), 0644); err != nil {
			return err
		}
		return nil
	}
	return errors.Errorf("kubelet config data not found at configmap %s/%s", configMap.Namespace, configMap.Name)
}

func mountList() [][]string {
	mountList := [][]string{
		{"/etc/kubernetes", "/etc/kubernetes", ""},
		{"/etc/kubernetes/manifests", "/etc/kubernetes/manifests", ""},
		{"/etc/localtime", "/etc/localtime", ""},
		{"/etc/ssl/certs", "/etc/ssl/certs", ""},
		{"/etc/sysconfig/network-scripts", "/etc/sysconfig/network-scripts", ""},
		{"/etc/resolv.conf", "/etc/resolv.conf", ""},
		{"/etc/cni", "/etc/cni", ""},

		{"/var/lib/kubelet", "/var/lib/kubelet", ""},
		{"/var/lib/etcd", "/var/lib/etcd", ""},
		{"/var/lib/cni", "/var/lib/cni", ""},
		{"/var/lib/docker", "/var/lib/docker", "rw,rslave"},
		{"/var/lib/calico", "/var/lib/calico", ""},
		{"/var/lib/lxc", "/var/lib/lxc", ""},
		{"/var/lib/kubelet", "/var/lib/kubelet", "shared"},
		{"/var/log/pods", "/var/log/pods", ""},
		{"/var/log/containers", "/var/log/containers", ""},
		{"/var/run", "/var/run", ""},

		{"/opt/cni", "/opt/cni", ""},
		{"/opt/fabric", "/opt/fabric", ""},

		{"/usr/libexec/kubernetes", "/usr/libexec/kubernetes", ""},
		{"/run", "/run", ""},
		{"/sys", "/sys", ""},
		{"/proc", "/proc", ""},
		{"/dev", "/dev", ""},
		{"/lib/modules", "/lib/modules", ""},
	}
	for _, dir := range utils.RunKubeletPreCreateDirs {
		exit := utils.Exists(dir)
		if !exit {
			log.Infof("%s not exist, create it", dir)
			if err := os.MkdirAll(dir, 0755); err != nil {
				return nil
			}
		}
	}

	return mountList
}

// ensureImages ensure images for kubelet and k8s components
func (kp *kubeletPlugin) ensureImages(config map[string]string) error {
	repo := config["imageRepo"]
	clusterVersion := config["kubernetesVersion"]

	exporter := imagehelper.NewImageExporter(repo, clusterVersion)
	imageMap, err := exporter.ExportImageMapWithBootStrapPhase(config["phase"])
	if err != nil {
		return err
	}

	for _, image := range imageMap {
		if kp.containerd != nil {
			if err := kp.containerd.EnsureImageExists(containerd.ImageRef{Image: image}); err != nil {
				return errors.Wrapf(err, "failed to ensure image %q exists", image)
			}
		}
		if kp.docker != nil {
			if err := kp.docker.EnsureImageExists(docker.ImageRef{Image: image}); err != nil {
				return errors.Wrapf(err, "failed to ensure image %q exists", image)
			}
		}
	}
	config["pauseImage"] = imageMap[bkeinit.DefaultPauseImageName]
	config["kubeletImage"] = imageMap[bkeinit.DefaultKubeletImageName]

	return nil
}

// extraVolumes 为 kubelet 添加额外的挂载，证书目录、资源目录
// master 节点需要挂载 静态 pod 资源目录，worker 节点只需要挂载证书目录
func (kp *kubeletPlugin) extraVolumes(config map[string]string) string {
	// extra volumes
	extraVolumes := config["extraVolumes"]
	volumes := strings.Split(extraVolumes, ";")

	if strings.Contains(config["phase"], "ControlPlane") {
		volume := fmt.Sprintf("%s:%s", config["manifestDir"], mfutil.GetDefaultManifestsPath())
		volumes = append(volumes, volume)
	}
	volume := fmt.Sprintf("%s:%s", config["certificatesDir"], pkiutil.GetDefaultPkiPath())
	volumes = append(volumes, volume)

	volumes = utils.UniqueStringSlice(volumes)

	return strings.Join(volumes, ";")
}

func newKubeletScript(config map[string]string) error {
	return NewRunKubeletCommand().
		SetContainerRuntime("containerd").
		SetKubeletImage(config["kubeletImage"]).
		SetPauseImage(config["pauseImage"]).
		SetKubeConfigPath(config["kubeconfigPath"]).
		SetExtraVolumes(strings.Split(config["extraVolumes"], ";")).
		SetExtraKubeletArgs(strings.Split(config["extraArgs"], ";")).
		SetK8sVersion(config["kubernetesVersion"]).
		SetHostIP(config["hostIP"]).
		SetRootDirPath(config["dataRootDir"]).
		ExportKubeletScript(config["phase"] == utils.UpgradeControlPlane || config["phase"] == utils.UpgradeWorker)
}
