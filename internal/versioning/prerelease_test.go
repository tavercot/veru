package versioning

import (
	"context"
	"strings"
	"testing"

	"github.com/Masterminds/semver/v3"
	"github.com/tavercot/veru/internal/testgit"
)

func TestPrereleaseFromGitHistory(t *testing.T) {
	git := testgit.Init(t)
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
	assertPrerelease("trial", "1.3.0-trial.0")
	for _, suffix := range []string{"preview", "rc.0"} {
		if _, err := Prerelease(t.Context(), suffix); err == nil || !strings.Contains(err.Error(), "sorts below") {
			t.Errorf("Prerelease(%q) = %v, want a precedence error", suffix, err)
		}
	}

	runTestCommit(git, "fix: correct the output")
	assertPrerelease("", "1.3.0-rc.2")
	runTestCommit(git, "feat: add another option")
	assertPrerelease("", "1.4.0-rc.0")
}

func TestPrereleaseAdvancesCounterBeyondUint64(t *testing.T) {
	git := testgit.Init(t)
	runTestCommit(git, "chore: initialize")
	git("tag", "v4.0.0-rc.99999999999999999999")

	next, err := Prerelease(t.Context(), "")
	if err != nil {
		t.Fatal(err)
	}
	const want = "4.0.0-rc.100000000000000000000"
	if next.String() != want {
		t.Fatalf("Prerelease = %s, want %s", next, want)
	}

	git("tag", "v"+want)
	assertVersion(t, "with both large RC tags", Current, want)
}
