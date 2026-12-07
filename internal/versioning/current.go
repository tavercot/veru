package versioning

import (
	"context"
	"strings"

	"github.com/Masterminds/semver/v3"
	"github.com/tavercot/veru/internal/git"
)

func Current(ctx context.Context) (*semver.Version, error) {
	version, _, err := getCurrentVersion(ctx)
	return version, err
}

func getCurrentVersion(ctx context.Context) (*semver.Version, string, error) {
	tags, err := git.Tags(ctx)
	if err != nil {
		return nil, "", err
	}

	version, tag := latestVersion(tags)
	return version, tag, nil
}

func latestVersion(tags []string) (*semver.Version, string) {
	var latest *semver.Version
	var latestTag string

	for _, tag := range tags {
		version, err := semver.StrictNewVersion(strings.TrimPrefix(tag, "v"))
		if err != nil {
			continue
		}

		if latest == nil || compareVersions(version, latest) > 0 {
			latest = version
			latestTag = tag
		}
	}

	if latest == nil {
		return semver.New(0, 0, 0, "", ""), ""
	}

	return latest, latestTag
}
