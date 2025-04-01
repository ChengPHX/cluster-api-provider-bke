package kubelet

import (
	"context"
	_ "embed"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"
	"text/template"
	"time"

	"github.com/coreos/go-systemd/v22/dbus"
	"github.com/pkg/errors"
	"github.com/shirou/gopsutil/v3/host"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"gitee.com/openfuyao/bkeagent/pkg/executor/containerd"
	"gitee.com/openfuyao/bkeagent/pkg/executor/docker"
	"gitee.com/openfuyao/bkeagent/pkg/executor/exec"
	"gitee.com/openfuyao/bkeagent/pkg/job/builtin/plugin"
	"gitee.com/openfuyao/bkeagent/utils"
	"gitee.com/openfuyao/bkeagent/utils/download"
	"gitee.com/openfuyao/bkeagent/utils/httprepo"
	"gitee.com/openfuyao/bkeagent/utils/log"
	"gitee.com/openfuyao/bkeagent/utils/mfutil"
	"gitee.com/openfuyao/bkeagent/utils/pkiutil"
	"gitee.com/openfuyao/bkeagent/utils/runtime"
	"gitee.com/openfuyao/bkecommon/cluster/imagehelper"
	bkeinit "gitee.com/openfuyao/bkecommon/cluster/initialize"
)

var (
	//go:embed tmpl/kubelet.conf.tmpl
	kubeletConf string

	//go:embed tmpl/kubelet.service.tmpl
	kubeletService string

	Name = "RunKubelet"

	defaultContainerName = "kubelet"

	defaultImageRepo = utils.GetDefaultImageRepo()
)

const defaultSleepTime = 3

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
		"url": {
			Key:         "url",
			Value:       "",
			Required:    true,
			Default:     "",
			Description: "download url",
		},
		"chmod": {
			Key:         "perm",
			Value:       "",
			Required:    false,
			Default:     "0644",
			Description: "file permission",
		},
		"rename": {
			Key:         "rename",
			Value:       "",
			Required:    false,
			Default:     "",
			Description: "rename downloaded file",
		},
		"saveto": {
			Key:         "saveto",
			Value:       "",
			Required:    true,
			Default:     os.TempDir(),
			Description: "save to directory",
		},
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
			Description: "kubelet extra args,example key=value;key=value,splited by ';'",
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
	if err := kp.generateKubeletConfig(config); err != nil {
		return nil, err
	}

	// 对应 /etc/kubernetes/manifests，目前作用不大 待删除
	if !utils.Exists(config["manifestDir"]) {
		if err := os.MkdirAll(config["manifestDir"], utils.RwRR); err != nil {
			log.Errorf("failed to create dir %s: %v", config["manifestDir"], err)
		}
	}
	// 挂载卷，目前作用不大 待删除
	config["extraVolumes"] = kp.extraVolumes(config)
	// rm dataRootDir/cpu_manager_state
	if err := kp.exec.ExecuteCommand("/bin/sh", "-c", fmt.Sprintf("rm -f %s/cpu_manager_state",
		config["dataRootDir"])); err != nil {
		log.Warnf("failed to remove cpu_manager_state, err: %v", err)
	}
	_ = mountList()

	// 下载并安装 kubelet 二进制文件
	if err := kp.downloadAndInstallKubeletBinary(config); err != nil {
		return nil, err
	}

	// 渲染kubelet.service文件
	if err := kp.renderKubeletService(config); err != nil {
		return nil, err
	}

	if err := kp.ensureImages(config); err != nil {
		return nil, errors.Wrap(err, "failed to ensure images before kubelet start")
	}

	// 启动kubelet,设置为开机自启动并启动
	out, err := kp.exec.ExecuteCommandWithCombinedOutput("sh", "-c",
		"systemctl daemon-reload && systemctl enable kubelet")
	if err != nil {
		log.Warnf("enable kubelet failed, err: %v, out: %s", err, out)
	}

	// Start the kubelet
	out, err = kp.exec.ExecuteCommandWithCombinedOutput("sh", "-c", "systemctl restart kubelet")
	if err != nil {
		errorMsg := fmt.Sprintf("start kubelet failed, err: %v, out: %s", err, out)
		log.Errorf(errorMsg)
		return []string{errorMsg}, fmt.Errorf(errorMsg)
	}
	// waite for kubelet start
	_, err = isKubeletActive()
	if err != nil {
		return nil, err
	}
	log.Info("kubelet started successfully")
	return nil, nil
}

func (kp *kubeletPlugin) handlerKubeletServiceParam(config map[string]string) map[string]string {
	param := make(map[string]string)
	// 空格用于分割参数
	param["kubeletConfig"] = fmt.Sprintf("%s  ", utils.GetKubeletConfPath())
	param["hostIP"] = config["hostIP"]
	param["hostName"] = utils.HostName()
	// 后续从command中传递
	param["podInfraContainerImage"] = fmt.Sprintf("%s/kubernetes/pause:%s",
		strings.TrimRight(config["imageRepo"], "/"), bkeinit.DefaultPauseImageTag)

	extraArgs := strings.Split(config["extraArgs"], ";")
	extra := ""
	for _, arg := range extraArgs {
		extra += arg + " "
	}
	param["extraArgs"] = extra

	return param
}

func (kp *kubeletPlugin) renderKubeletService(config map[string]string) error {
	if config == nil {
		config = make(map[string]string)
	}

	param := kp.handlerKubeletServiceParam(config)
	switch runtime.DetectRuntime() {
	case runtime.ContainerRuntimeContainerd:
		param["runtimeEndpoint"] = "unix:///run/containerd/containerd.sock"
	case runtime.ContainerRuntimeDocker:
		param["runtimeEndpoint"] = "unix:///var/run/cri-dockerd.sock"
		if err := kp.generateKubeletConfigByHostOS(config); err != nil {
			return err
		}
	default:
		return errors.New("unknown container runtime type when render kubelet service")
	}

	// 渲染kubelet.service文件参数
	t, err := template.New("kubeletService").Parse(kubeletService)
	if err != nil {
		return err
	}
	if !utils.Exists(utils.SystemdDir) {
		if err := os.MkdirAll(utils.SystemdDir, utils.RwxRxRx); err != nil {
			return errors.Errorf("create %q directory failed: %v", utils.SystemdDir, err)
		}
	}
	writer, err := os.OpenFile(utils.GetKubeletServicePath(), os.O_WRONLY|os.O_CREATE|os.O_TRUNC, utils.RwxRxRx)
	defer writer.Close()
	if err != nil {
		return errors.Errorf("open kubelet service file failed: %v", err)
	}
	if err := t.Execute(writer, param); err != nil {
		return errors.Errorf("execute kubelet service template failed: %v", err)
	}

	return nil
}

func (kp *kubeletPlugin) generateKubeletConfigByHostOS(config map[string]string) error {
	if config == nil {
		config = make(map[string]string)
	}
	// 如果是麒麟需要重新生成kubelet config，cgroupDriver需要设置为cgroupfs
	hostOS, _, _, err := host.PlatformInformation()
	if err != nil {
		log.Errorf("get host platform info failed, err: %v", err)
		return errors.Errorf("get host platform info failed, err: %v", err)
	}
	if hostOS == "kylin" {
		if err := httprepo.RepoSearch("docker-ce"); err != nil {
			log.Warnf("[kylin] search docker-ce from repo failed, use docker-engine will set cgroupDriver"+
				" to cgroupfs, err: %v", err)
			config["cgroupDriver"] = "cgroupfs"
			if err = kp.generateKubeletConfig(config); err != nil {
				return err
			}
		}
	}
	return nil
}

func (kp *kubeletPlugin) downloadAndInstallKubeletBinary(commandMap map[string]string) error {
	url := commandMap["url"]
	rename := commandMap["rename"]
	saveto := commandMap["saveto"]
	chmod := commandMap["chmod"]

	// 防止提前安装kubelet，再次安装时导致不能正常下载kubelet
	out, err := kp.exec.ExecuteCommandWithCombinedOutput("sh", "-c", "systemctl stop kubelet")
	if err != nil {
		errorMsg := fmt.Sprintf("stop kubelet failed, err: %v, out: %s", err, out)
		log.Warnf(errorMsg)
	}
	cmd := fmt.Sprintf("rm -rf %s", filepath.Join(saveto, rename))
	out, err = kp.exec.ExecuteCommandWithCombinedOutput("sh", "-c", cmd)
	if err != nil {
		errorMsg := fmt.Sprintf("rm kubelet failed, err: %v, out: %s", err, out)
		log.Warnf(errorMsg)
	}

	return download.ExecDownload(url, saveto, rename, chmod)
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
	if !utils.Exists(utils.KubeletConfigPath) {
		if err := os.MkdirAll(utils.KubeletConfigPath, utils.RwxRxRx); err != nil {
			return errors.Errorf("create %q directory failed: %v", utils.KubeletConfigPath, err)
		}
	}

	t, err := template.New("kubeletConfig").Parse(kubeletConf)
	if err != nil {
		return err
	}
	kubeletConfPath := utils.GetKubeletConfPath()
	if err := os.MkdirAll(path.Dir(kubeletConfPath), utils.RwRR); err != nil {
		return err
	}
	writer, err := os.OpenFile(kubeletConfPath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, utils.RwRR)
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
		if err := os.MkdirAll(utils.KubeletConfigPath, utils.RwRR); err != nil {
			return err
		}
		configFile := filepath.Join(utils.KubeletConfigPath, utils.KubeletConfigFileName)
		if err := os.WriteFile(configFile, []byte(data), utils.RwRR); err != nil {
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
			if err := os.MkdirAll(dir, utils.RwxRxRx); err != nil {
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
	// 镜像路径中增加kubernetes前缀，因为kube-apiserver等 k8s components 静态pod yaml中也使用了kubernetes前缀
	repo = fmt.Sprintf("%s/kubernetes/", strings.TrimRight(repo, "/"))

	exporter := imagehelper.NewImageExporter(repo, clusterVersion)
	imageMap, err := exporter.ExportImageMapWithBootStrapPhase(config["phase"])
	if err != nil {
		return err
	}

	switch runtime.DetectRuntime() {
	case runtime.ContainerRuntimeContainerd:
		containerdClient, err := containerd.NewContainedClient()
		if err != nil {
			return errors.Wrap(err, "failed to create containerd client")
		}
		kp.containerd = containerdClient
	case runtime.ContainerRuntimeDocker:
		dockerClient, err := docker.NewDockerClient()
		if err != nil {
			return errors.Wrap(err, "failed to create docker client")
		}
		kp.docker = dockerClient
	default:
		return errors.New("unknown container runtime type")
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

func isKubeletActive() (bool, error) {
	time.Sleep(defaultSleepTime * time.Second)
	conn, err := dbus.NewSystemConnectionContext(context.Background())
	if err != nil {
		log.Warnf("failed to connect to systemd: %v", err)
		return false, fmt.Errorf("failed to connect to systemd: %v", err)
	}
	defer conn.Close()

	// 查询 kubelet 服务的状态
	prop, err := conn.GetUnitPropertyContext(context.Background(), utils.KubeletServiceUnitName, "ActiveState")
	if err != nil {
		log.Warnf("failed to get unit property: %v", err)
		return false, fmt.Errorf("failed to get unit property: %v", err)
	}
	log.Infof("get kubelet service ActiveState by dbus: %v", prop.Value.Value())

	// 检查是否为 "active"
	return prop.Value.Value() == "active", nil
}
