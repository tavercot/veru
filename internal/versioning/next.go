package versioning

import (
	"context"
	"regexp"
	"strings"

	"github.com/Masterminds/semver/v3"
	"github.com/xandr0x/veru/internal/git"
)

var (
	breakingHeader = regexp.MustCompile(`^[a-zA-Z0-9-]+(\([^()]+\))?!: [^\s]`)
	breakingFooter = regexp.MustCompile(`(?m)^BREAKING[ -]CHANGE: [^\s]`)
	footerStart    = regexp.MustCompile(`^(BREAKING CHANGE|[a-zA-Z0-9-]+)(: | #)[^\s]`)
	blankLine      = regexp.MustCompile(`\n(?:[ \t]*\n)+`)
	featureHeader  = regexp.MustCompile(`(?i)^feat(\([^()]+\))?: [^\s]`)
	fixHeader      = regexp.MustCompile(`(?i)^fix(\([^()]+\))?: [^\s]`)
)

func Next(ctx context.Context) (*semver.Version, error) {
	version, tag, err := getCurrentVersion(ctx)
	if err != nil {
		return nil, err
	}
	next, err := nextFromTag(ctx, version, tag)
	if err != nil || next.Prerelease() == "" {
		return next, err
	}

	stable, err := next.SetPrerelease("")
	if err != nil {
		return nil, err
	}
	return &stable, nil
}

func nextFromTag(ctx context.Context, version *semver.Version, tag string) (*semver.Version, error) {
	commits, err := git.Commits(ctx, tag)
	if err != nil {
		return nil, err
	}

	bump := noBump
	for _, commit := range commits {
		bump = max(bump, classifyCommit(commit))
		if bump == majorBump {
			break
		}
	}
	return bumpVersion(version, bump)
}

func classifyCommit(commit string) versionBump {
	commit = strings.ReplaceAll(commit, "\r\n", "\n")
	header, _, _ := strings.Cut(commit, "\n")
	switch {
	case breakingHeader.MatchString(header), hasBreakingFooter(commit):
		return majorBump
	case featureHeader.MatchString(header):
		return minorBump
	case fixHeader.MatchString(header):
		return patchBump
	default:
		return noBump
	}
}

func hasBreakingFooter(commit string) bool {
	paragraphs := blankLine.Split(strings.TrimRight(commit, " \t\n"), -1)
	if len(paragraphs) < 2 {
		return false
	}
	last := paragraphs[len(paragraphs)-1]
	return footerStart.MatchString(last) && breakingFooter.MatchString(last)
}
