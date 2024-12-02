package builtin

import (
	"gitee.com/openfuyao/bkeagent/pkg/executor/exec"
	"gitee.com/openfuyao/bkeagent/pkg/job/builtin/backup"
	"gitee.com/openfuyao/bkeagent/pkg/job/builtin/collect"
	bcond "gitee.com/openfuyao/bkeagent/pkg/job/builtin/containerruntime/containerd"
	cridocker "gitee.com/openfuyao/bkeagent/pkg/job/builtin/containerruntime/cri_docker"
	"gitee.com/openfuyao/bkeagent/pkg/job/builtin/containerruntime/docker"
	"gitee.com/openfuyao/bkeagent/pkg/job/builtin/downloader"
	"gitee.com/openfuyao/bkeagent/pkg/job/builtin/ha"
	"gitee.com/openfuyao/bkeagent/pkg/job/builtin/kubeadm"
	"gitee.com/openfuyao/bkeagent/pkg/job/builtin/kubeadm/certs"
	"gitee.com/openfuyao/bkeagent/pkg/job/builtin/kubeadm/env"
	"gitee.com/openfuyao/bkeagent/pkg/job/builtin/kubeadm/kubelet"
	"gitee.com/openfuyao/bkeagent/pkg/job/builtin/kubeadm/manifests"
	"gitee.com/openfuyao/bkeagent/pkg/job/builtin/ping"
	"gitee.com/openfuyao/bkeagent/pkg/job/builtin/plugin"
	"gitee.com/openfuyao/bkeagent/pkg/job/builtin/reset"
	"gitee.com/openfuyao/bkeagent/pkg/job/builtin/selfupdate"
	"gitee.com/openfuyao/bkeagent/pkg/job/builtin/shutdown"
	"gitee.com/openfuyao/bkeagent/pkg/job/builtin/switchcluster"
	"gitee.com/openfuyao/bkeagent/utils/log"
	"github.com/pkg/errors"
	"runtime/debug"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"strings"
)

type BuiltIn interface {
	Execute(execCommands []string) ([]string, error)
}

type Task struct {
}

var pluginRegistry = map[string]plugin.Plugin{}

func New(exec exec.Executor, k8sClient client.Client) BuiltIn {
	t := Task{}
	c := bcond.New(exec)
	pluginRegistry[strings.ToLower(c.Name())] = c
	e := env.New(exec, nil)
	pluginRegistry[strings.ToLower(e.Name())] = e
	s := switchcluster.New(k8sClient)
	pluginRegistry[strings.ToLower(s.Name())] = s
	cert := certs.New(k8sClient, exec, nil)
	pluginRegistry[strings.ToLower(cert.Name())] = cert
	k := kubelet.New(nil, exec)
	pluginRegistry[strings.ToLower(k.Name())] = k
	ka := kubeadm.New(exec, k8sClient)
	pluginRegistry[strings.ToLower(ka.Name())] = ka
	h := ha.New(exec)
	pluginRegistry[strings.ToLower(h.Name())] = h
	d := downloader.New()
	pluginRegistry[strings.ToLower(d.Name())] = d
	r := reset.New()
	pluginRegistry[strings.ToLower(r.Name())] = r
	p := ping.New()
	pluginRegistry[strings.ToLower(p.Name())] = p
	b := backup.New(exec)
	pluginRegistry[strings.ToLower(b.Name())] = b
	dc := docker.New(exec)
	pluginRegistry[strings.ToLower(dc.Name())] = dc
	cc := collect.New(k8sClient, exec)
	pluginRegistry[strings.ToLower(cc.Name())] = cc
	mf := manifests.New(nil, exec)
	pluginRegistry[strings.ToLower(mf.Name())] = mf
	sd := shutdown.New()
	pluginRegistry[strings.ToLower(sd.Name())] = sd
	updatePlugin := selfupdate.New(exec)
	pluginRegistry[strings.ToLower(updatePlugin.Name())] = updatePlugin
	cdp := cridocker.New(exec)
	pluginRegistry[strings.ToLower(cdp.Name())] = cdp
	return &t
}

// Execute Execute built-in instructions
func (t *Task) Execute(execCommands []string) (res []string, err error) {
	defer func() {
		if e := recover(); e != nil {
			log.Error(string(debug.Stack()))
			if recoverErr, ok := e.(error); ok {
				log.Errorf("panic: %v", recoverErr)
				err = errors.Errorf("panic: %v", recoverErr)
			}
		}
	}()

	// Distribute execution instruction
	if len(execCommands) == 0 {
		return []string{}, errors.Errorf("Instructions cannot be null")
	}
	if v, ok := pluginRegistry[strings.ToLower(execCommands[0])]; ok {
		return v.Execute(execCommands)
	}
	return nil, errors.Errorf("Instruction not found")
}
