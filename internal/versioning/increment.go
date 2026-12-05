package versioning

import (
	"context"
	"fmt"
	"math"

	"github.com/Masterminds/semver/v3"
)

type versionBump uint8

const (
	noBump versionBump = iota
	patchBump
	minorBump
	majorBump
)

func Major(ctx context.Context) (*semver.Version, error) {
	return bumpCurrent(ctx, majorBump)
}

func Minor(ctx context.Context) (*semver.Version, error) {
	return bumpCurrent(ctx, minorBump)
}

func Patch(ctx context.Context) (*semver.Version, error) {
	return bumpCurrent(ctx, patchBump)
}

func bumpCurrent(ctx context.Context, bump versionBump) (*semver.Version, error) {
	version, err := Current(ctx)
	if err != nil {
		return nil, err
	}
	return bumpVersion(version, bump)
}

func bumpVersion(version *semver.Version, bump versionBump) (*semver.Version, error) {
	var next semver.Version
	switch bump {
	case majorBump:
		if version.Major() == math.MaxUint64 {
			return nil, fmt.Errorf("cannot increment major version of %s: component would overflow", version)
		}
		next = version.IncMajor()
	case minorBump:
		if version.Minor() == math.MaxUint64 {
			return nil, fmt.Errorf("cannot increment minor version of %s: component would overflow", version)
		}
		next = version.IncMinor()
	case patchBump:
		if version.Prerelease() == "" && version.Patch() == math.MaxUint64 {
			return nil, fmt.Errorf("cannot increment patch version of %s: component would overflow", version)
		}
		next = version.IncPatch()
	default:
		return version, nil
	}
	return &next, nil
}
