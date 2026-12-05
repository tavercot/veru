package git

import (
	"context"
	"errors"
	"os/exec"
)

func run(ctx context.Context, args ...string) (string, error) {
	args = append([]string{"-c", "log.showSignature=false"}, args...)

	// #nosec G204 -- Git arguments are controlled internally.
	cmd := exec.CommandContext(ctx, "git", args...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return "", errors.New(string(output))
	}

	return string(output), nil
}
