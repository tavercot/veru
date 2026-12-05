package git

import (
	"context"
	"strings"
)

func Commits(ctx context.Context, tag string) ([]string, error) {
	revision := "HEAD"

	if tag != "" {
		revision = "refs/tags/" + tag + "..HEAD"
	}

	output, err := run(ctx, "log", "--format=%B", "-z", revision, "--")
	if err != nil {
		return nil, err
	}

	return strings.Split(strings.TrimRight(output, "\x00"), "\x00"), nil
}
