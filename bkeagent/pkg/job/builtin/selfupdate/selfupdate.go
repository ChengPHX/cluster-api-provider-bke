package selfupdate

import (
	"gitee.com/openfuyao/bkeagent/pkg/executor/exec"
	downloadplugin "gitee.com/openfuyao/bkeagent/pkg/job/builtin/downloader"
	"gitee.com/openfuyao/bkeagent/pkg/job/builtin/plugin"
	"gitee.com/openfuyao/bkeagent/utils"
	"gitee.com/openfuyao/bkeagent/utils/log"
	"gitee.com/openfuyao/bkeagent/version"
	_ "embed"
	"fmt"
	"os"
	"path"
	goruntime "runtime"
	"strings"
)

const (
	Name            = "SelfUpdate"
	DefaultAgentUrl = "http://http.bocloud.k8s:40080/files/bkeagent-latest-linux-{.arch}"
)

var restartScript = path.Join(utils.AgentScripts, "update.sh")

//go:embed update.sh
var updateScript string

type UpdatePlugin struct {
	exec exec.Executor
}

func New(exec exec.Executor) plugin.Plugin {
	return &UpdatePlugin{
		exec: exec,
	}
}

func (u UpdatePlugin) Name() string {
	return Name
}

func (u UpdatePlugin) Param() map[string]plugin.PluginParam {
	return map[string]plugin.PluginParam{
		"agentUrl": {
			Key:         "agentUrl",
			Value:       DefaultAgentUrl,
			Required:    false,
			Default:     DefaultAgentUrl,
			Description: "Agent download url used to replace existing BKEAgent binary",
		},
	}
}

func (u UpdatePlugin) Execute(commands []string) ([]string, error) {
	commandsMap, err := plugin.ParseCommands(u, commands)
	if err != nil {
		return nil, err
	}

	// 获取agentUrl
	agentUrl := commandsMap["agentUrl"]
	// 替换{.arch}
	agentUrl = strings.ReplaceAll(agentUrl, "{.arch}", goruntime.GOARCH)
	// agentName
	agentName := path.Base(agentUrl)
	// 获取存储位置
	binPath := path.Join(utils.AgentBin, agentName)

	// 调用download插件下载
	downloader := downloadplugin.New()
	downloadCommands := []string{
		downloader.Name(),
		fmt.Sprintf("url=%s", agentUrl),
		fmt.Sprintf("rename=%s", agentName),
		"chmod=755",
		fmt.Sprintf("saveto=%s", utils.AgentBin),
	}

	if _, err = downloader.Execute(downloadCommands); err != nil {
		log.Errorf("Failed to download agent from %s, err:", agentUrl, err)
		return nil, err
	}

	if !u.NeedUpdate(binPath) {
		log.Infof("The agent is up to date, skip!")
		return nil, nil
	}

	if !utils.Exists("/etc/bkeagent/scripts") {
		if err := os.MkdirAll("/etc/bkeagent/scripts", 0755); err != nil {
			log.Errorf("Failed to create dir /etc/bkeagent/scripts, err:", err)
			return nil, err
		}
	}

	if !utils.Exists(restartScript) {
		if err := os.WriteFile(restartScript, []byte(updateScript), 0755); err != nil {
			log.Errorf("Failed to create file %s, err:", restartScript, err)
			return nil, err
		}
	}

	// 执行update.sh
	if err := u.exec.ExecuteCommand("/bin/sh", "-c", fmt.Sprintf("nohup %s %s >/dev/null 2>&1 &", restartScript, binPath)); err != nil {
		return nil, err
	}

	return nil, nil
}

func (u UpdatePlugin) NeedUpdate(binPath string) bool {
	// 获取当前编译版本
	gitCommitID := version.GitCommitID
	downloadGitCommitID := ""
	if utils.Exists(binPath) {
		out, err := u.exec.ExecuteCommandWithCombinedOutput("/bin/sh", "-c", fmt.Sprintf("chmod +x %s && %s -v", binPath, binPath))
		if err == nil && out != "" {
			// 获取out第一行
			downloadGitCommitID = strings.Split(out, "\n")[0]
		}
	}

	return gitCommitID != downloadGitCommitID
}
