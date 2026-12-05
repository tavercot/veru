package versioning

import (
	"context"
	"os"
	"os/exec"
	"testing"

	"github.com/Masterminds/semver/v3"
)

func TestCurrentFromGitTags(t *testing.T) {
	git := initTestRepository(t)
	runTestCommit(git, "chore: initialize")
	assertVersion(t, "without a tag", Current, "0.0.0")

	git("tag", "v1.10.3")
	git("tag", "v1.9.9")
	git("tag", "v1.10.3-rc.1")
	git("tag", "release-note")
	assertVersion(t, "with competing tags", Current, "1.10.3")
}

func initTestRepository(t *testing.T) func(...string) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("Git is required")
	}
	t.Chdir(t.TempDir())
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")

	git := func(args ...string) {
		t.Helper()
		cmd := exec.CommandContext(t.Context(), "git", args...)
		if output, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, output)
		}
	}
	git("init", "--quiet")
	git("config", "user.name", "Veru Test")
	git("config", "user.email", "veru@example.invalid")
	return git
}

func runTestCommit(git func(...string), message string) {
	git("commit", "--allow-empty", "-m", message)
}

func assertVersion(t *testing.T, name string, getVersion func(context.Context) (*semver.Version, error), want string) {
	t.Helper()
	got, err := getVersion(t.Context())
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	if got.String() != want {
		t.Errorf("%s = %s, want %s", name, got, want)
	}
}
