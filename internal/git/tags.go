package git

import (
	"context"
	"strings"
)

func Tags(ctx context.Context) ([]string, error) {
	output, err := run(ctx, "tag", "--merged", "HEAD")
	if err != nil {
		return nil, err
	}

	return strings.Fields(output), nil
}
