package versioning

import (
	"context"
	"regexp"
	"strings"

	"github.com/Masterminds/semver/v3"
	"github.com/xandr0x/veru/internal/git"
)

var (
	breakingHeader = regexp.MustCompile(`^[a-zA-Z0-9-]+(\([^()]+\))?!:`)
	breakingFooter = regexp.MustCompile(`(?m)^BREAKING[ -]CHANGE:`)
	featureHeader  = regexp.MustCompile(`^feat(\([^()]+\))?:`)
	fixHeader      = regexp.MustCompile(`^fix(\([^()]+\))?:`)
)

func Next(ctx context.Context) (*semver.Version, error) {
	version, tag, err := getCurrentVersion(ctx)
	if err != nil {
		return nil, err
	}

	commits, err := git.Commits(ctx, tag)
	if err != nil {
		return nil, err
	}

	var minor, patch bool

	for _, commit := range commits {
		header, _, _ := strings.Cut(commit, "\n")

		switch {
		case breakingHeader.MatchString(header), breakingFooter.MatchString(commit):
			next := version.IncMajor()
			return &next, nil
		case featureHeader.MatchString(header):
			minor = true
		case fixHeader.MatchString(header):
			patch = true
		}
	}

	switch {
	case minor:
		next := version.IncMinor()
		return &next, nil
	case patch:
		next := version.IncPatch()
		return &next, nil
	default:
		return version, nil
	}
}
