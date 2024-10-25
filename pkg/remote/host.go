package remote

import (
	"fmt"
	"net"
)

type Host struct {
	User               string
	Password           string
	Address            string
	Port               string
	SSHKey             interface{}
	Extra              map[string]string
	ExtraCustomCmdFunc func(host *Host) Command
}

type Hosts []Host

func (h *Host) Validate() (*Host, error) {
	if h.User == "" {
		return nil, fmt.Errorf("Host's user field is required ")

	}
	if h.Password == "" && h.SSHKey == "" {
		return nil, fmt.Errorf("At least one of the host's password and ssh key is provided ")
	}
	if h.Address == "" {
		return nil, fmt.Errorf("Host address is required ")
	}
	if a := net.ParseIP(h.Address); a == nil {
		return nil, fmt.Errorf("Host's address not a valid IP address ")
	}
	if h.Port == "" {
		return nil, fmt.Errorf("Host's port must be greater than zero ")
	}
	return h, nil
}

func (h Host) Fields() (string, string, string, string, interface{}) {
	return h.User, h.Password, h.Address, h.Port, h.SSHKey
}

func (h *Hosts) Remove(ip string) {
	for i, host := range *h {
		if host.Address == ip {
			(*h)[i] = (*h)[len(*h)-1]
			(*h) = (*h)[:len(*h)-1]
		}
	}
}
