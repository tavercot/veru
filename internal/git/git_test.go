package git

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestRun(t *testing.T) {
	initTestRepository(t)

	t.Run("returns stdout", func(t *testing.T) {
		got, err := run(t.Context(), "rev-parse", "--is-inside-work-tree")
		if err != nil {
			t.Fatal(err)
		}
		if strings.TrimSpace(got) != "true" {
			t.Errorf("run output = %q, want true", got)
		}
	})

	t.Run("returns Git diagnostics on failure", func(t *testing.T) {
		const missingRef = "refs/tags/missing-tag"
		got, err := run(t.Context(), "show", missingRef, "--")
		if got != "" || err == nil || !strings.Contains(err.Error(), missingRef) {
			t.Errorf("run = %q, %v, want an error mentioning %s", got, err, missingRef)
		}
	})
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
		if _, err := run(t.Context(), args...); err != nil {
			t.Fatalf("git %v: %v", args, err)
		}
	}
	git("init", "--quiet", "--initial-branch=main")
	git("config", "user.name", "Veru Test")
	git("config", "user.email", "veru@example.invalid")
	return git
}
