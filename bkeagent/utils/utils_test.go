package utils

import (
	"fmt"
	"net"
	"testing"
)

func TestFormatNTPServer(t *testing.T) {
	host, port, err := net.SplitHostPort("abc")
	if err != nil {
		t.Error(err)
	}
	fmt.Sprintf("%s:%s", host, port)
}

func TestUniqueStringSlice(t *testing.T) {
	s := []string{"a", "b", "c", "a"}
	t.Log(UniqueStringSlice(s))
}
