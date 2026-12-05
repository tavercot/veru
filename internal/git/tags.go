package git

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

func Tags(ctx context.Context) ([]string, error) {
	output, err := run(ctx, "tag", "--merged", "HEAD")
	if err != nil {
		// A quiet revision lookup exits with status 1 when HEAD is unresolved.
		// Git uses a different status for failures such as running outside a repository.
		_, headErr := run(ctx, "rev-parse", "--verify", "--quiet", "HEAD^{commit}")
		var exitErr *exec.ExitError
		if errors.As(headErr, &exitErr) && exitErr.ExitCode() == 1 {
			return nil, fmt.Errorf("repository has no commits: %w", headErr)
		}
		return nil, err
	}

	output = strings.TrimRight(output, "\r\n")
	if output == "" {
		return nil, nil
	}
	return strings.Split(strings.ReplaceAll(output, "\r\n", "\n"), "\n"), nil
}
