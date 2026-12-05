// Package testgit provides isolated Git repositories for integration tests.
package testgit

import (
	"os"
	"os/exec"
	"testing"
)

func Init(t *testing.T) func(...string) {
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
	git("init", "--quiet", "--initial-branch=main")
	git("config", "user.name", "Veru Test")
	git("config", "user.email", "veru@example.invalid")
	return git
}
