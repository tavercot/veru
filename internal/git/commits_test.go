package git

import (
	"slices"
	"strings"
	"testing"

	"github.com/tavercot/veru/internal/testgit"
)

func TestCommitsUsesTagWhenBranchHasSameName(t *testing.T) {
	git := testgit.Init(t)
	git("commit", "--allow-empty", "-m", "chore: initialize")
	git("tag", "v1.2.3")
	git("commit", "--allow-empty", "-m", "feat: add an option")
	git("branch", "v1.2.3")
	git("commit", "--allow-empty", "-m", "fix: correct the output")

	got, err := Commits(t.Context(), "v1.2.3")
	if err != nil {
		t.Fatal(err)
	}
	for i := range got {
		got[i] = strings.TrimSpace(got[i])
	}
	want := []string{"fix: correct the output", "feat: add an option"}
	if !slices.Equal(got, want) {
		t.Errorf("Commits(v1.2.3) = %q, want %q", got, want)
	}
}
