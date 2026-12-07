package git

import (
	"context"
	"errors"
	"os/exec"
	"strings"
	"testing"

	"github.com/tavercot/veru/internal/testgit"
)

func TestRun(t *testing.T) {
	testgit.Init(t)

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
		var exitErr *exec.ExitError
		if got != "" || !errors.As(err, &exitErr) || !strings.Contains(err.Error(), missingRef) {
			t.Errorf("run = %q, %v, want an error mentioning %s", got, err, missingRef)
		}
	})

	t.Run("preserves cancellation without Git output", func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		got, err := run(ctx, "status")
		if got != "" || !errors.Is(err, context.Canceled) {
			t.Errorf("run = %q, %v, want a wrapped cancellation error", got, err)
		}
	})
}

func TestRunWhenGitIsMissing(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("PATH", t.TempDir())

	got, err := run(t.Context(), "status")
	if got != "" || !errors.Is(err, exec.ErrNotFound) || !strings.Contains(err.Error(), "git") {
		t.Errorf("run = %q, %v, want a wrapped Git executable lookup error", got, err)
	}
}
