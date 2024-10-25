package downloader

import "testing"

func TestDownloaderPlugin_Execute(t *testing.T) {
	d := New()

	commands := []string{
		Name,
		"url=http://127.0.0.1:40080/files/calicoctl-v3.25.0-linux-{.arch}",
		"rename=kubectl-test",
		"saveto=/tmp/kub",
		"chmod=0755",
	}

	_, err := d.Execute(commands)
	if err != nil {
		t.Error(err)
		return
	}
}
