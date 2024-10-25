package utils

import "testing"

func TestGetLongestCommonPrefix(t *testing.T) {
	strs := []string{
		"aaaaxb",
		"aaaab",
		"aaan",
		"ccccc",
	}

	t.Log(CommonPrefix(strs))
}

func TestRemoveTimestamps(t *testing.T) {
	s := "bootstrap-172.28.100.206-1679918128"
	t.Log(RemoveTimestamps(s))
}
