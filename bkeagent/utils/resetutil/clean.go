package resetutil

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/pkg/errors"

	"gopkg.openfuyao.cn/bkeagent/utils/log"
)

// CleanDir removes everything in a directory, but not the directory itself
func CleanDir(filePath string) error {
	// If the directory doesn't even exist there's nothing to do, and we do
	// not consider this an error
	if s, err := os.Stat(filePath); os.IsNotExist(err) {
		return errors.Errorf("dir path %s does not exist", filePath)
	} else if !s.IsDir() {
		return errors.Errorf("path %s is not a directory", filePath)
	}

	d, err := os.Open(filePath)
	if err != nil {
		return err
	}
	defer d.Close()
	names, err := d.Readdirnames(-1)
	if err != nil {
		return err
	}
	for _, name := range names {
		if err = os.RemoveAll(filepath.Join(filePath, name)); err != nil {
			return err
		}
	}
	return nil
}

func CleanFile(filePath string) error {
	if s, err := os.Stat(filePath); os.IsNotExist(err) {
		return errors.Errorf("file path %s does not exist", filePath)
	} else if s.IsDir() {
		return errors.Errorf("path %s is a directory", filePath)
	}
	return os.Remove(filePath)
}

// UnmountKubeletDirectory unmounts all paths that contain KubeletRunDirectory
func UnmountKubeletDirectory(absoluteKubeletRunDirectory string) error {
	raw, err := os.ReadFile("/proc/mounts")
	if err != nil {
		return err
	}

	if !strings.HasSuffix(absoluteKubeletRunDirectory, "/") {
		// trailing "/" is needed to ensure that possibly mounted /var/lib/kubelet is skipped
		absoluteKubeletRunDirectory += "/"
	}

	mounts := strings.Split(string(raw), "\n")
	for _, mount := range mounts {
		//转义空格
		mount = strings.ReplaceAll(mount, `\040`, " ")
		m := strings.Split(mount, " ")

		if len(m) < 2 || !strings.HasPrefix(m[1], absoluteKubeletRunDirectory) {
			continue
		}

		// 排除absoluteKubeletRunDirectory本身
		if m[1] == absoluteKubeletRunDirectory || m[1] == absoluteKubeletRunDirectory[:len(absoluteKubeletRunDirectory)-1] {
			continue
		}

		if err := syscall.Unmount(m[1], 0); err != nil {
			log.Warnf("Failed to unmount mounted directory in %s: %s, err: %v", absoluteKubeletRunDirectory, m[1], err)
		}
	}
	return nil
}
