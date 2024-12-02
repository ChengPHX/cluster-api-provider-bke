package etcd

import (
	"gitee.com/openfuyao/bkeagent/utils/clientutil"
	"gitee.com/openfuyao/bkeagent/utils/pkiutil"
	"path/filepath"
	"testing"
)

func TestBackup(t *testing.T) {
	client, err := clientutil.ClientSet("bke-ccc", "kubeconfig")
	if err != nil {
		t.Fatal(err)
		return
	}
	c, err := NewFromCluster(client, pkiutil.GetDefaultPkiPath())
	if err != nil {
		t.Fatal(err)
		return
	}
	member, err := c.ListMembers()
	if err != nil {
		t.Fatal(err)
		return
	}
	t.Log(member)
}

func TestListMember(t *testing.T) {
	endpoints := []string{"https://172.28.100.206:2379"}

	etcdClient, err := New(
		endpoints,
		filepath.Join(pkiutil.GetDefaultPkiPath(), pkiutil.EtcdCACertName),
		filepath.Join(pkiutil.GetDefaultPkiPath(), pkiutil.EtcdHealthcheckClientCertName),
		filepath.Join(pkiutil.GetDefaultPkiPath(), pkiutil.EtcdHealthcheckClientKeyName),
	)
	if err != nil {
		t.Fatal(err)
		return
	}
	member, err := etcdClient.ListMembers()
	if err != nil {
		t.Fatal(err)
		return
	}
	t.Log(member)
}
