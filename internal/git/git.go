package git

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

func run(ctx context.Context, args ...string) (string, error) {
	args = append([]string{"-c", "log.showSignature=false"}, args...)

	// #nosec G204 -- Git arguments are controlled internally.
	cmd := exec.CommandContext(ctx, "git", args...)
	output, err := cmd.Output()
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			if diagnostic := strings.TrimSpace(string(exitErr.Stderr)); diagnostic != "" {
				return "", fmt.Errorf("git: %s: %w", diagnostic, err)
			}
		}
		return "", fmt.Errorf("git: %w", err)
	}

	return string(output), nil
}
