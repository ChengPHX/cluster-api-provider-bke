package env

import "github.com/pkg/errors"

// initNetworkManager init network manager automatically overwrite resolv.conf file function
func (ep *EnvPlugin) initNetworkManager() error {
	if err := ep.bakFile(InitNetWorkManagerPath); err != nil {
		return err
	}
	src := "[main]"
	dst := "[main]\ndns=none"
	key := "dns=none"
	if ok, _ := catAndSearch(InitNetWorkManagerPath, key, ""); ok {
		return nil
	}
	if err := catAndReplace(InitNetWorkManagerPath, src, dst, ""); err != nil {
		return err
	}
	output, err := ep.exec.ExecuteCommandWithOutput("/bin/sh", "-c", "systemctl restart NetworkManager")
	if err != nil {
		return errors.Wrapf(err, "restart network manager failed, err: %s, output: %s", err, output)
	}
	return nil
}

func (ep *EnvPlugin) checkNetworkManager() error {
	key := "dns=none"
	_, err := catAndSearch(CheckNetWorkManagerPath, key, "")
	return err
}
