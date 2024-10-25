package remote

import (
	"fmt"
	"strings"
)

type Commands []string

type File struct {
	Src string `json:"src,omitempty"`
	Dst string `json:"dst,omitempty"`
}

type Command struct {
	Cmds   Commands `json:"cmds,omitempty"`
	FileUp []File   `json:"fileUp,omitempty"`
}

func (c *Command) String() string {
	return strings.Join(c.Cmds, " && ")
}

func (c *Command) List() []string {
	return c.Cmds
}

func (c *Command) Sudo(user string) {
	if user != "root" {
		for i, cmd := range c.Cmds {
			if strings.HasPrefix(cmd, "sudo") {
				continue
			}
			c.Cmds[i] = fmt.Sprintf("sudo %s", cmd)
		}
	}
}
