package downloader

import (
	"gitee.com/openfuyao/bkeagent/pkg/job/builtin/plugin"
	"gitee.com/openfuyao/bkeagent/utils"
	"gitee.com/openfuyao/bkeagent/utils/log"
	"github.com/pkg/errors"
	"io"
	"net/http"
	"os"
	"path"
	goruntime "runtime"
	"strconv"
	"strings"
)

const Name = "Downloader"

type DownloaderPlugin struct{}

func New() plugin.Plugin {
	return &DownloaderPlugin{}
}

func (d *DownloaderPlugin) Name() string {
	return Name
}

func (d *DownloaderPlugin) Param() map[string]plugin.PluginParam {
	return map[string]plugin.PluginParam{
		"url": {
			Key:         "url",
			Value:       "",
			Required:    true,
			Default:     "",
			Description: "download url",
		},
		"rename": {
			Key:         "rename",
			Value:       "",
			Required:    false,
			Default:     "",
			Description: "rename downloaded file",
		},
		"chmod": {
			Key:         "perm",
			Value:       "",
			Required:    false,
			Default:     "0644",
			Description: "file permission",
		},
		"saveto": {
			Key:         "saveto",
			Value:       "",
			Required:    true,
			Default:     os.TempDir(),
			Description: "save to directory",
		},
	}
}

func (d *DownloaderPlugin) Execute(commands []string) ([]string, error) {
	commandMap, err := plugin.ParseCommands(d, commands)
	if err != nil {
		return nil, err
	}
	url := commandMap["url"]
	rename := commandMap["rename"]
	saveto := commandMap["saveto"]
	chmod := commandMap["chmod"]

	if err := download(url, saveto, rename, chmod); err != nil {
		return nil, err
	}
	return nil, nil
}

func download(url, saveto, rename string, chmod string) error {
	if !utils.Exists(saveto) {
		if err := os.MkdirAll(saveto, 0755); err != nil {
			return errors.Wrapf(err, "create directory %q failed", saveto)
		}
	}

	// string to FileMode
	perm, err := strconv.ParseUint(chmod, 8, 32)
	if err != nil {
		log.Warnf("parse perm %q failed, use default 0644", chmod)
		perm = 0644
	}

	url = strings.ReplaceAll(url, "{.arch}", goruntime.GOARCH)

	resp, err := http.Get(url)
	if err != nil {
		return errors.Wrapf(err, "download %s failed", url)
	}
	if resp.StatusCode != http.StatusOK {
		return errors.Errorf("download %s failed, status code %d", url, resp.StatusCode)
	}
	defer resp.Body.Close()
	var savePath string
	if rename != "" {
		savePath = path.Join(saveto, rename)
	} else {
		savePath = path.Join(saveto, path.Base(url))
	}

	newFile, err := os.OpenFile(savePath, os.O_CREATE|os.O_WRONLY, os.FileMode(perm))
	if err != nil {
		return err
	}
	defer newFile.Close()
	size, err := io.Copy(newFile, resp.Body)
	if err != nil {
		return err
	}
	size = size / 1024 / 1024

	log.Infof("download %q to %q, size %dM, chmod %s %q", url, savePath, size, chmod, os.FileMode(perm).String())
	defer func() {
		if err := recover(); err != nil {
			log.Errorf("download file %q failed, err: %v", url, err)
			os.Remove(savePath)
		}
	}()
	return nil
}
