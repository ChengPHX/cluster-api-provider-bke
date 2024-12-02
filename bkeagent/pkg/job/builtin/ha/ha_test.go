package ha

import (
	"gitee.com/openfuyao/bkeagent/pkg/job/builtin/plugin"
	"gitee.com/openfuyao/bkeagent/utils/mfutil"
	"testing"
)

var (
	commands = []string{
		"HA",
		"controlPlaneEndpointPort=36443",
		"controlPlaneEndpointVIP=172.28.100.30",
		"imageRepo=registry.cn-hangzhou.aliyuncs.com/bocloud",
		"haNodes=master-2:172.28.8.188,oldcc02:172.28.8.102",
		"keepAlivedConfigDir=./tmp",
		"haproxyConfigDir=./tmp",
	}
)

func TestHA(t *testing.T) {
	t.Run("TestRenderHAProxy", TestRenderHAProxy)
}

func TestRenderHAProxy(t *testing.T) {

	h := HA{}
	parseCommands, err := plugin.ParseCommands(&h, commands)
	if err != nil {
		t.Error(err)
		return
	}

	cfg, err := h.prepareRendCfg(parseCommands)
	if err != nil {
		t.Errorf("prepareRendCfg failed: %v", err)
	}
	cps := mfutil.GetIngressHaComponentList()
	cps.SetMfPath("./tmp")

	err = mfutil.GenerateHAManifestYaml(cps, cfg)
	if err != nil {
		t.Error(err)
	}
}

func TestRenderApiServerHA(t *testing.T) {
	commands = []string{
		"HA",
		"controlPlaneEndpointPort=36443",
		"controlPlaneEndpointVIP=172.28.100.249",
		"imageRepo=deploy.bocloud.k8s:40443/kubernetes/",
		"haNodes=worker-1:172.28.100.206",
		"virtualRouterId=15",
		"reset=true",
	}

	h := HA{}
	parseCommands, err := plugin.ParseCommands(&h, commands)
	if err != nil {
		t.Error(err)
		return
	}

	cfg, err := h.prepareRendCfg(parseCommands)
	if err != nil {
		t.Errorf("prepareRendCfg failed: %v", err)
		return
	}
	cps := mfutil.GetHAComponentList()
	//cps.SetMfPath("./tmp")

	err = mfutil.GenerateHAManifestYaml(cps, cfg)
	if err != nil {
		t.Error(err)
	}
}

func TestRenderIngressHA(t *testing.T) {
	commands = []string{
		"HA",
		"ingressVIP=172.28.100.248",
		"imageRepo=deploy.bocloud.k8s:40443/kubernetes/",
		"haNodes=worker-1:172.28.100.206",
		"virtualRouterId=17",
	}

	h := HA{}
	parseCommands, err := plugin.ParseCommands(&h, commands)
	if err != nil {
		t.Error(err)
		return
	}

	cfg, err := h.prepareRendCfg(parseCommands)
	if err != nil {
		t.Errorf("prepareRendCfg failed: %v", err)
		return
	}
	cps := mfutil.GetIngressHaComponentList()
	//cps.SetMfPath("./tmp")

	err = mfutil.GenerateHAManifestYaml(cps, cfg)
	if err != nil {
		t.Error(err)
	}
}
