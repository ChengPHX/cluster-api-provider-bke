package containerd

import (
	"archive/tar"
	"compress/gzip"
	_ "embed"
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"text/template"

	econd "gitee.com/openfuyao/bkeagent/pkg/executor/containerd"
	"gitee.com/openfuyao/bkeagent/pkg/executor/exec"
	"gitee.com/openfuyao/bkeagent/pkg/job/builtin/plugin"
	"gitee.com/openfuyao/bkeagent/utils"
	"gitee.com/openfuyao/bkeagent/utils/log"
)

const Name = "InstallContainerd"

var (
	//go:embed config.toml
	configToml              string
	defaultRepo             = fmt.Sprintf("%s:%s", utils.DefaultImageRepo, utils.DefaultImageRepoPort)
	defaultSandbox          = fmt.Sprintf("%s/kubernetes/%s", defaultRepo, "pause:3.9")
	defaultRuntime          = "runc"
	defaultInstallDirectory = "/"
	defaultDataRoot         = "/var/lib/containerd"
)

type ContainerdPlugin struct {
	exec exec.Executor
}

func New(exec exec.Executor) plugin.Plugin {
	return &ContainerdPlugin{
		exec: exec,
	}
}

func (cp *ContainerdPlugin) Name() string {
	return Name
}

func (cp *ContainerdPlugin) Param() map[string]plugin.PluginParam {
	return map[string]plugin.PluginParam{
		"url": {
			Key:         "url",
			Value:       "",
			Required:    true,
			Default:     "",
			Description: "containerd.tar.gz download address",
		},
		"repo": {
			Key:         "repo",
			Value:       "",
			Required:    false,
			Default:     defaultRepo,
			Description: "Image repository address",
		},
		"sandbox": {
			Key:         "sandbox",
			Value:       "",
			Required:    false,
			Default:     defaultSandbox,
			Description: "Pod sandbox",
		},
		"runtime": {
			Key:         "runtime",
			Value:       "",
			Required:    false,
			Default:     defaultRuntime,
			Description: "Container runtime",
		},
		"dataRoot": {
			Key:         "dataRoot",
			Value:       "",
			Required:    false,
			Default:     defaultDataRoot,
			Description: "Specify the data directory",
		},
		"directory": {
			Key:         "directory",
			Value:       "",
			Required:    false,
			Default:     defaultInstallDirectory,
			Description: "Specify the unzip directory",
		},
		"insecureRegistries": {
			Key:         "insecureRegistries",
			Value:       "",
			Required:    false,
			Default:     "",
			Description: "Specify the insecure registries, split by ','",
		},
	}
}

// Execute Install and start Containerd
// example ["InstallContainerd", "url=http://deploy.bocloud.k8s:40080", "sandbox=deploy.bocloud.k8s:40443/kubernetes/pause:3.5.1"]
func (cp *ContainerdPlugin) Execute(commands []string) ([]string, error) {
	var result []string
	// Parse command
	runtimeParam, err := plugin.ParseCommands(cp, commands)
	if err != nil {
		return result, err
	}
	if !strings.HasSuffix(runtimeParam["directory"], "/") {
		runtimeParam["directory"] = runtimeParam["directory"] + "/"
	}

	// stop containerd before install
	//_ = cp.exec.ExecuteCommand("systemctl", "stop", "containerd")

	tarFile := path.Join(os.TempDir(), fmt.Sprintf("containerd-%s.tar.gz", econd.GenerateID()[:8]))
	defer os.Remove(tarFile)
	err = downloadTar(runtimeParam["url"], tarFile)
	if err != nil {
		return result, err
	}
	err = unTar(tarFile, runtimeParam["directory"])
	if err != nil {
		return result, err
	}
	if !utils.Exists(runtimeParam["dataRoot"]) {
		if err = os.MkdirAll(runtimeParam["dataRoot"], 0711); err != nil {
			return nil, err
		}
	}

	if runtimeParam["insecureRegistries"] != "" {
		registries := strings.Split(runtimeParam["insecureRegistries"], ",")
		for i, registry := range registries {
			if registry == runtimeParam["repo"] {
				registries = append(registries[:i], registries[i+1:]...)
				runtimeParam["insecureRegistries"] = strings.Join(registries, ",")
				runtimeParam["repoInsecure"] = "true"
				break
			}
		}
	}

	// Render configuration file
	if err = writeConfigToDisk(runtimeParam); err != nil {
		return nil, err
	}
	// enable and start containerd
	out, err := cp.exec.ExecuteCommandWithCombinedOutput("sh", "-c", "systemctl enable containerd")
	if err != nil {
		log.Warnf("enable containerd failed, err: %v, out: %s", err, out)
	}

	// Start the containerd
	out, err = cp.exec.ExecuteCommandWithCombinedOutput("sh", "-c", "systemctl restart containerd")
	if err != nil {
		errorMsg := fmt.Sprintf("start docker failed, err: %v, out: %s", err, out)
		log.Errorf(errorMsg)
		return []string{errorMsg}, fmt.Errorf(errorMsg)
	}

	if err = econd.WaitContainerdReady(); err != nil {
		return nil, err
	}
	return result, nil
}

func downloadTar(url, tar string) error {
	newFile, err := os.Create(tar)
	if err != nil {
		return err
	}
	defer newFile.Close()

	resp, err := http.Get(url)
	if err != nil {
		return err
	}
	if resp.StatusCode != 200 {
		return fmt.Errorf("http request failed, status code: %d", resp.StatusCode)
	}

	defer resp.Body.Close()

	numBytesWritten, err := io.Copy(newFile, resp.Body)
	if err != nil {
		return err
	}
	log.Infof("Downloaded %d byte file.\n", numBytesWritten)
	return nil
}

func unTar(src, dst string) (err error) {
	// 打开准备解压的 tar 包
	fr, err := os.Open(src)
	if err != nil {
		return
	}
	defer fr.Close()

	// 将打开的文件先解压
	gr, err := gzip.NewReader(fr)
	if err != nil {
		return
	}
	defer gr.Close()

	// 通过 gr 创建 tar.Reader
	tr := tar.NewReader(gr)
	// 现在已经获得了 tar.Reader 结构了，只需要循环里面的数据写入文件就可以了
	for {
		hdr, err := tr.Next()
		switch {
		case err == io.EOF:
			return nil
		case err != nil:
			return err
		case hdr == nil:
			continue
		}
		// 处理下保存路径，将要保存的目录加上 header 中的 Name
		// 这个变量保存的有可能是目录，有可能是文件，所以就叫 FileDir 了……
		dstFileDir := filepath.Join(dst, hdr.Name)
		// 根据 header 的 Typeflag 字段，判断文件的类型
		switch hdr.Typeflag {
		case tar.TypeDir: // 如果是目录时候，创建目录
			// 判断下目录是否存在，不存在就创建
			if b := utils.IsDir(dstFileDir); !b {
				// 使用 MkdirAll 不使用 Mkdir ，就类似 Linux 终端下的 mkdir -p，
				// 可以递归创建每一级目录
				if err := os.MkdirAll(dstFileDir, 0775); err != nil {
					return err
				}
			}
		case tar.TypeReg: // 如果是文件就写入到磁盘
			// 创建一个可以读写的文件，权限就使用 header 中记录的权限
			// 因为操作系统的 FileMode 是 int32 类型的，hdr 中的是 int64，所以转换下
			file, err := os.OpenFile(dstFileDir, os.O_CREATE|os.O_RDWR, os.FileMode(hdr.Mode))
			if err != nil {
				return err
			}
			n, err := io.Copy(file, tr)
			if err != nil {
				return err
			}
			// 将解压结果输出显示
			log.Infof("unpack: %s, number of characters %d \n", dstFileDir, n)
			// 不要忘记关闭打开的文件，因为它是在 for 循环中，不能使用 defer
			// 如果想使用 defer 就放在一个单独的函数中
			file.Close()
		}
	}
}

func ensureRunTime() bool {
	_, err := econd.NewContainedClient()
	if err != nil {
		return false
	}
	return true
}

func writeConfigToDisk(runtimeParam map[string]string) error {
	// Render configuration file
	f, err := os.OpenFile(fmt.Sprintf("%s%s", runtimeParam["directory"], "etc/containerd/config.toml"), os.O_WRONLY|os.O_CREATE, 0644)
	if err != nil {
		return err
	}
	defer f.Close()
	tpl, err := template.New("config.toml").Funcs(commonFuncMaps()).Parse(configToml)
	return tpl.Execute(f, runtimeParam)
}

func commonFuncMaps() template.FuncMap {
	return template.FuncMap{
		"split": func(s string, sep string) []string {
			return strings.Split(s, sep)
		},
	}
}
