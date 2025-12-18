/*
 * Copyright (c) 2025 Huawei Technologies Co., Ltd.
 * openFuyao is licensed under Mulan PSL v2.
 * You can use this software according to the terms and conditions of the Mulan PSL v2.
 * You may obtain a copy of Mulan PSL v2 at:
 *          http://license.coscl.org.cn/MulanPSL2
 * THIS SOFTWARE IS PROVIDED ON AN "AS IS" BASIS, WITHOUT WARRANTIES OF ANY KIND,
 * EITHER EXPRESS OR IMPLIED, INCLUDING BUT NOT LIMITED TO NON-INFRINGEMENT,
 * MERCHANTABILITY OR FIT FOR A PARTICULAR PURPOSE.
 * See the Mulan PSL v2 for more details.
 */

package phaseutil

import (
	"fmt"
	"strings"
	"testing"

	"github.com/coreos/go-semver/semver"
	"sigs.k8s.io/cluster-api/util/version"
)

func compareVersions(oldVersion, newVersion string) (int, error) {
	oldv, err := version.ParseMajorMinorPatch(oldVersion)
	if err != nil {
		fmt.Printf("parse %v err %v\n", oldVersion, err)
		return 0, err
	}
	newv, err := version.ParseMajorMinorPatch(newVersion)
	if err != nil {
		fmt.Printf("parse %v err %v\n", newVersion, err)
		return 0, err
	}

	// step 2 compare cluster version upgrade
	return version.Compare(newv, oldv), nil
}

func TestVersionCompare(t *testing.T) {
	tests := []struct {
		name        string
		oldVersion  string
		newVersion  string
		expected    int
		shouldError bool
	}{
		{
			name:       "same versions",
			oldVersion: "v25.9.0",
			newVersion: "v25.9.0",
			expected:   0,
		},
		{
			name:       "old less than new - patch",
			oldVersion: "v25.9.0",
			newVersion: "v25.9.1",
			expected:   1,
		},
		{
			name:       "old greater than new - patch",
			oldVersion: "v25.9.1",
			newVersion: "v25.9.0",
			expected:   -1,
		},
		{
			name:        "version is illegal",
			oldVersion:  "v25.09",
			newVersion:  "v25.9",
			expected:    1,
			shouldError: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := compareVersions(tt.oldVersion, tt.newVersion)
			if err != nil {
				if !tt.shouldError {
					t.Errorf("compareVersions() error = %v, wantErr %v", err, tt.shouldError)
				}
			} else {
				if result != tt.expected {
					t.Errorf("compareVersions(%s, %s) = %d, expected %d",
						tt.oldVersion, tt.newVersion, result, tt.expected)
				}
			}
		})
	}
}

func isPatchVersion(version string) bool {
	cleanVersion := strings.TrimPrefix(version, "v")

	v, err := semver.NewVersion(cleanVersion)
	if err != nil {
		return false
	}

	return v.Patch > 0 && v.PreRelease == ""
}

func TestPatchVersion(t *testing.T) {
	tests := []struct {
		name    string
		version string
		isPatch bool
	}{
		{
			name:    "not patch case 1",
			version: "v25.09.0",
			isPatch: false,
		},
		{
			name:    "not patch case 2",
			version: "v25.9",
			isPatch: false,
		},
		{
			name:    "not patch case 3",
			version: "v25.09.1.rc",
			isPatch: false,
		},
		{
			name:    "patch case 1",
			version: "v25.09.1",
			isPatch: true,
		},
		{
			name:    "patch case 2",
			version: "v25.9.2",
			isPatch: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			isPatch := isPatchVersion(tt.version)
			if isPatch != tt.isPatch {
				t.Errorf("version %v should %v but %v", tt.version, tt.isPatch, isPatch)
			}
		})
	}
}

func TestNeedUpgrade(t *testing.T) {
	tests := []struct {
		name     string
		oldV     string
		newV     string
		expected bool
	}{
		// --- Case 1: from v25.09 ---
		{"v25.09 to v25.10-rc.2", "v25.09", "v25.10-rc.2", true},
		{"v25.09 to v25.10", "v25.09", "v25.10", true},
		{"v25.09 to v25.12", "v25.09", "v25.12", true},
		{"v25.09 to v25.12-rc.1", "v25.09", "v25.12-rc.1", true},

		// --- Case 2: from v25.10 ---
		{"v25.10 to v25.10.2", "v25.10", "v25.10.2", true},
		{"v25.10 to v25.12", "v25.10", "v25.12", true},
		{"v25.10 to v25.12-rc.1", "v25.10", "v25.12-rc.1", true},

		// --- Case 3: from v25.10-rc.2 ---
		{"v25.10-rc.2 to v25.10", "v25.10-rc.2", "v25.10", true},
		{"v25.10-rc.2 to v25.12", "v25.10-rc.2", "v25.12", true},
		{"v25.10-rc.2 to v25.12-rc.1", "v25.10-rc.2", "v25.12-rc.1", true},
		{"v25.10-rc.2 to v25.10-rc.3", "v25.10-rc.2", "v25.10-rc.3", true},
		{"v25.10-rc.2 to v25.10.1", "v25.10-rc.2", "v25.10.1", true},

		// --- Case 4: from v25.10.1 ---
		{"v25.10.1 to v25.10.2", "v25.10.1", "v25.10.2", true},
		{"v25.10.1 to v25.12-rc.1", "v25.10.1", "v25.12-rc.1", true},
		{"v25.10.1 to v25.12", "v25.10.1", "v25.12", true},
		{"v25.10.1 to v25.12.1", "v25.10.1", "v25.12.1", true},

		// --- Edge: no upgrade needed ---
		{"same version", "v25.10", "v25.10", false},
		{"downgrade", "v25.10", "v25.09", false},
		{"rc to earlier rc", "v25.10-rc.2", "v25.10-rc.1", false},
		{"patch to lower patch", "v25.10.2", "v25.10.1", false},

		// --- Pre-release ordering ---
		{"rc to final", "v25.10-rc.2", "v25.10", true},
		{"final to rc (should be false)", "v25.10", "v25.10-rc.3", false}, // rc < final

		// --- Invalid versions ---
		{"invalid old", "invalid", "v25.10", false},
		{"invalid new", "v25.10", "not-a-version", false},
		{"both invalid", "foo", "bar", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := NeedUpgrade(tt.oldV, tt.newV)
			if got != tt.expected {
				t.Errorf("NeedUpgrade(%q, %q) = %v, want %v", tt.oldV, tt.newV, got, tt.expected)
			}
		})
	}
}

func TestNeedUpgradeWithOF(t *testing.T) {
	tests := []struct {
		old  string
		new  string
		want bool
	}{
		{"v1.2.1-of.1", "v1.2.1-of.2", true}, // of 编号不同
		{"v1.2-of.1", "v1.2.1-of.1", true},   // 修订号不同
		{"v1.2.1-of.2", "v1.2.2-of.1", true}, // 修订号更大

		{"v1.2.0", "v1.2.1-of.1", true},        // 没有 of 后缀
		{"v1.2.1-of.2", "v1.2.1-of.1", false},  // of 编号更小
		{"v2.0.0-of.1", "v1.9.9-of.99", false}, // 主版本更小
		{"v1.2.1-of.1", "v1.2.1-of.1", false},  // 完全相同
		{"v1.2-of.2", "v1.2.0-of.1", false},    // 修订号相等，of 更大但整体更小
	}

	for _, tt := range tests {
		got := NeedUpgrade(tt.old, tt.new)
		if got != tt.want {
			t.Errorf("NeedUpgrade(%q, %q) = %v, want %v", tt.old, tt.new, got, tt.want)
		}
	}
}
