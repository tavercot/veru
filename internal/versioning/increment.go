package versioning

import (
	"context"

	"github.com/Masterminds/semver/v3"
)

func Major(ctx context.Context) (*semver.Version, error) {
	version, err := Current(ctx)
	if err != nil {
		return nil, err
	}

	next := version.IncMajor()
	return &next, nil
}

func Minor(ctx context.Context) (*semver.Version, error) {
	version, err := Current(ctx)
	if err != nil {
		return nil, err
	}

	next := version.IncMinor()
	return &next, nil
}

func Patch(ctx context.Context) (*semver.Version, error) {
	version, err := Current(ctx)
	if err != nil {
		return nil, err
	}

	next := version.IncPatch()
	return &next, nil
}
