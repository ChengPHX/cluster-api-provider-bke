package phaseutil

import (
	"fmt"
	"testing"

	"sigs.k8s.io/cluster-api/util/version"
)

func TestVersionCompare(t *testing.T) {
	oldVersion := "v25.9.0"
	newVersion := "v25.9.1"
	oldv, err := version.ParseMajorMinorPatch(oldVersion)
	if err != nil {
		fmt.Printf("parse %v err %v\n", oldVersion, err)
	}
	newv, err := version.ParseMajorMinorPatch(newVersion)
	if err != nil {
		fmt.Printf("parse %v err %v\n", newVersion, err)
	}

	// step 2 compare cluster version upgrade
	com := version.Compare(newv, oldv)
	fmt.Printf("old version compard new version out %v\n", com)
}
