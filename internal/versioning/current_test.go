package versioning

import (
	"context"
	"testing"

	"github.com/Masterminds/semver/v3"
	"github.com/tavercot/veru/internal/testgit"
)

func TestCurrentFromGitTags(t *testing.T) {
	git := testgit.Init(t)
	runTestCommit(git, "chore: initialize")
	assertVersion(t, "without a tag", Current, "0.0.0")

	git("tag", "v1.10.3")
	git("tag", "v1.9.9")
	git("tag", "v1.10.3-rc.1")
	git("tag", "release-note")
	git("tag", "v9.0.0\u00a0notes")
	assertVersion(t, "with competing tags", Current, "1.10.3")
	assertVersion(t, "at the selected release tag", Next, "1.10.3")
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
