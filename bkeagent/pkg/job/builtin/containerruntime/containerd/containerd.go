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

	econd "gopkg.openfuyao.cn/bkeagent/pkg/executor/containerd"
	"gopkg.openfuyao.cn/bkeagent/pkg/executor/exec"
	"gopkg.openfuyao.cn/bkeagent/pkg/job/builtin/plugin"
	"gopkg.openfuyao.cn/bkeagent/utils"
	"gopkg.openfuyao.cn/bkeagent/utils/log"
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

// ensureDirectory ensure directory exists or not.
func ensureDirectory(path string, mode os.FileMode) error {
	if utils.IsDir(path) {
		return nil
	}
	if err := os.MkdirAll(path, mode); err != nil {
		return fmt.Errorf("failed to create directory %s: %w", path, err)
	}
	return nil
}

// extractFile extract a regular file.
func extractFile(tr *tar.Reader, path string, mode os.FileMode) error {
	// Create the file
	file, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, mode)
	if err != nil {
		return fmt.Errorf("failed to create file %s: %w", path, err)
	}
	defer file.Close()

	// Copy file contents
	n, err := io.Copy(file, tr)
	if err != nil {
		return fmt.Errorf("failed to write file %s: %w", path, err)
	}

	log.Infof("extracted: %s, wrote %d bytes", path, n)
	return nil
}

func unTar(src, dst string) error {
	// Open the tar.gz file
	fr, err := os.Open(src)
	if err != nil {
		return fmt.Errorf("failed to open archive: %w", err)
	}
	defer fr.Close()

	// Create gzip reader
	gr, err := gzip.NewReader(fr)
	if err != nil {
		return fmt.Errorf("failed to create gzip reader: %w", err)
	}
	defer gr.Close()

	// Create tar reader
	tr := tar.NewReader(gr)

	// Process each file in the archive
	for {
		hdr, err := tr.Next()
		switch {
		case err == io.EOF:
			return nil // Finished successfully
		case err != nil:
			return fmt.Errorf("tar read error: %w", err)
		case hdr == nil:
			continue // Skip nil headers
		}

		// Construct full destination path
		targetPath := filepath.Join(dst, hdr.Name)

		// Handle based on file type
		switch hdr.Typeflag {
		case tar.TypeDir:
			if err := ensureDirectory(targetPath, utils.RwxRxRx); err != nil {
				return err
			}
		case tar.TypeReg:
			if err := extractFile(tr, targetPath, os.FileMode(hdr.Mode)); err != nil {
				return err
			}
		default:
			log.Warnf("unhandled file type %d for %s", hdr.Typeflag, hdr.Name)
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
