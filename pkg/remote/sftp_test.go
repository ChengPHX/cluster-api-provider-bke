package remote

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSftp(t *testing.T) {
	t.Run("NewSftpClient", func(t *testing.T) {
		sshClient := &Ssh{}
		sftpClient := &Sftp{}
		var err error

		if sshClient, err = NewSSHClient(&initHost); err != nil {
			t.Log(err)
		}
		initSshServer.Shutdown()
		initsftpServer.Shutdown()
		if sftpClient, err = NewSFTPClient(sshClient.sshClient); err != nil {
			t.Log(err)
		}

		startServer()
		if sshClient, err = NewSSHClient(&initHost); err != nil {
			t.Log(err)
		}
		if sftpClient, err = NewSFTPClient(sshClient.sshClient); err != nil {
			t.Log(err)
		}
		spath := filepath.Join(os.TempDir(), "abcd")
		if _, err := os.Stat(spath); os.IsNotExist(err) {
			if err := os.WriteFile(spath, []byte(""), os.ModePerm); err != nil {
				t.Log(err)
			}
		}
		if err := sftpClient.UploadFile(spath, os.TempDir()); err != nil {
			t.Log(err)
		}
		if err := sftpClient.UploadFile(filepath.Join(os.TempDir(), "abcddddd"), os.TempDir()); err != nil {
			t.Log(err)
		}
		if err := sftpClient.Close(); err != nil {
			t.Log(err)
		}

		sftpClient.sftpClient = nil
		if err := sftpClient.Close(); err != nil {
			t.Log(err)
		}
		if err := sftpClient.UploadFile(spath, os.TempDir()); err != nil {
			t.Log(err)
		}
	})

}
