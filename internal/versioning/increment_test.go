package versioning

import (
	"strings"
	"testing"

	"github.com/Masterminds/semver/v3"
	"github.com/tavercot/veru/internal/testgit"
)

func TestManualVersionBumps(t *testing.T) {
	git := testgit.Init(t)
	runTestCommit(git, "chore: initialize")
	git("tag", "v1.10.3")
	assertVersion(t, "Major", Major, "2.0.0")
	assertVersion(t, "Minor", Minor, "1.11.0")
	assertVersion(t, "Patch", Patch, "1.10.4")

	git("tag", "v2.0.0-rc.1")
	assertVersion(t, "Patch from prerelease", Patch, "2.0.0")
}

func TestBumpVersionAtComponentLimit(t *testing.T) {
	tests := []struct {
		version string
		bump    versionBump
		want    string
	}{
		{"18446744073709551615.0.0", majorBump, ""},
		{"1.18446744073709551615.0", minorBump, ""},
		{"1.2.18446744073709551615", patchBump, ""},
		{"1.2.18446744073709551615-rc.1", patchBump, "1.2.18446744073709551615"},
	}
	for _, tt := range tests {
		t.Run(tt.version, func(t *testing.T) {
			version, err := semver.StrictNewVersion(tt.version)
			if err != nil {
				t.Fatal(err)
			}
			got, err := bumpVersion(version, tt.bump)
			if tt.want == "" {
				if err == nil || !strings.Contains(err.Error(), "overflow") {
					t.Fatalf("bumpVersion(%s, %v) = %v, %v, want overflow error", version, tt.bump, got, err)
				}
				return
			}
			if err != nil || got.String() != tt.want {
				t.Fatalf("bumpVersion(%s, %v) = %v, %v, want %s", version, tt.bump, got, err, tt.want)
			}
		})
	}
}
