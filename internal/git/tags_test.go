package git

import (
	"slices"
	"strings"
	"testing"

	"github.com/tavercot/veru/internal/testgit"
)

func TestTagsWhenRepositoryHasNoCommits(t *testing.T) {
	testgit.Init(t)
	tags, err := Tags(t.Context())
	if len(tags) != 0 || err == nil || !strings.Contains(err.Error(), "repository has no commits") {
		t.Errorf("Tags() = %q, %v, want a no-commits error", tags, err)
	}
}

func TestTagsListsOnlyTagsReachableFromHead(t *testing.T) {
	git := testgit.Init(t)
	git("commit", "--allow-empty", "-m", "chore: initialize")
	untagged, err := Tags(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(untagged) != 0 {
		t.Errorf("Tags() before tagging = %q, want no tags", untagged)
	}

	git("tag", "v1.0.0")
	git("tag", "-a", "v1.0.1", "-m", "version 1.0.1")
	git("checkout", "-b", "unmerged")
	git("commit", "--allow-empty", "-m", "feat: add an option")
	git("tag", "v2.0.0")
	git("checkout", "main")

	got, err := Tags(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(got)
	want := []string{"v1.0.0", "v1.0.1"}
	if !slices.Equal(got, want) {
		t.Errorf("Tags() on main = %q, want %q", got, want)
	}
}
