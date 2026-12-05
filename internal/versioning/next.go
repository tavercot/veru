package versioning

import (
	"context"
	"regexp"
	"strings"

	"github.com/Masterminds/semver/v3"
	"github.com/xandr0x/veru/internal/git"
)

var (
	conventionalHeader = regexp.MustCompile(`(?i)^([a-z0-9-]+)(?:\([^()]+\))?(!)?: [^\s]`)
	breakingFooter     = regexp.MustCompile(`(?m)^BREAKING[ -]CHANGE: [^\s]`)
	footerStart        = regexp.MustCompile(`^(BREAKING CHANGE|[a-zA-Z0-9-]+)(: | #)[^\s]`)
	blankLine          = regexp.MustCompile(`\n(?:[ \t]*\n)+`)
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
	if hasBreakingFooter(commit) {
		return majorBump
	}
	match := conventionalHeader.FindStringSubmatch(header)
	if match == nil {
		return noBump
	}
	if match[2] == "!" {
		return majorBump
	}
	switch strings.ToLower(match[1]) {
	case "feat":
		return minorBump
	case "fix":
		return patchBump
	default:
		return noBump
	}
}

func hasBreakingFooter(commit string) bool {
	separators := blankLine.FindAllStringIndex(strings.TrimRight(commit, " \t\n"), -1)
	for i := len(separators) - 1; i >= 0; i-- {
		// A footer value can continue across blank lines.
		footer := commit[separators[i][1]:]
		if footerStart.MatchString(footer) {
			return breakingFooter.MatchString(footer)
		}
	}
	return false
}
