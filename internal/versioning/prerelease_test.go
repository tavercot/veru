package versioning

import (
	"context"
	"strings"
	"testing"

	"github.com/Masterminds/semver/v3"
)

func TestPrereleaseFromGitHistory(t *testing.T) {
	git := initTestRepository(t)
	assertPrerelease := func(suffix, want string) {
		t.Helper()
		getVersion := func(ctx context.Context) (*semver.Version, error) {
			return Prerelease(ctx, suffix)
		}
		assertVersion(t, "prerelease "+suffix, getVersion, want)
	}

	runTestCommit(git, "chore: initialize")
	git("tag", "v1.2.3")
	if _, err := Prerelease(t.Context(), ""); err == nil || !strings.Contains(err.Error(), "--prerelease") {
		t.Errorf("Prerelease with no series = %v, want a flag hint", err)
	}
	assertPrerelease("rc", "1.2.4-rc.0")
	assertPrerelease("rc.1", "1.2.4-rc.1")
	if _, err := Prerelease(t.Context(), "rc.01"); err == nil {
		t.Error("Prerelease accepted an invalid counter with a leading zero")
	}

	runTestCommit(git, "feat: add an option")
	assertPrerelease("rc", "1.3.0-rc.0")
	git("tag", "v1.3.0-rc.1+build.2")
	assertPrerelease("", "1.3.0-rc.2")
	assertPrerelease("rc", "1.3.0-rc.2")
	assertPrerelease("rc.5", "1.3.0-rc.5")
	assertPrerelease("preview", "1.3.0-preview.0")

	runTestCommit(git, "fix: correct the output")
	assertPrerelease("", "1.3.0-rc.2")
	runTestCommit(git, "feat: add another option")
	assertPrerelease("", "1.4.0-rc.0")
}
