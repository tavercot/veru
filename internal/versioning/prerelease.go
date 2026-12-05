package versioning

import (
	"context"
	"errors"
	"fmt"
	"math/big"
	"strings"

	"github.com/Masterminds/semver/v3"
)

func Prerelease(ctx context.Context, requestedSuffix string) (*semver.Version, error) {
	current, tag, err := getCurrentVersion(ctx)
	if err != nil {
		return nil, err
	}
	currentSuffix := current.Prerelease()
	if requestedSuffix == "" && currentSuffix == "" {
		return nil, errors.New("use --prerelease to name the series, for example --prerelease rc")
	}

	next, err := nextFromTag(ctx, current, tag)
	if err != nil {
		return nil, err
	}

	currentBase := semver.New(current.Major(), current.Minor(), current.Patch(), "", "")
	base := semver.New(next.Major(), next.Minor(), next.Patch(), "", "")
	// A prerelease from a stable tag needs a newer base version.
	if currentSuffix == "" && base.Equal(currentBase) {
		base, err = bumpVersion(currentBase, patchBump)
		if err != nil {
			return nil, err
		}
	}

	suffix := nextPrereleaseSuffix(currentSuffix, requestedSuffix, base.Equal(currentBase))
	result, err := base.SetPrerelease(suffix)
	if err != nil {
		return nil, fmt.Errorf("invalid prerelease suffix %q: %w", suffix, err)
	}
	if compareVersions(&result, current) < 0 {
		return nil, fmt.Errorf("prerelease %s sorts below current version %s; choose a higher suffix or target a newer base version", &result, current)
	}
	return &result, nil
}

func nextPrereleaseSuffix(currentSuffix, requestedSuffix string, sameBase bool) string {
	currentSeries, currentCounter := splitPrereleaseSuffix(currentSuffix)
	series := currentSeries
	if requestedSuffix != "" {
		requestedSeries, requestedCounter := splitPrereleaseSuffix(requestedSuffix)
		if requestedCounter != nil {
			return requestedSuffix
		}
		series = requestedSeries
	}

	if sameBase && series == currentSeries && currentCounter != nil {
		currentCounter.Add(currentCounter, big.NewInt(1))
		return series + "." + currentCounter.String()
	}
	return series + ".0"
}

func splitPrereleaseSuffix(suffix string) (string, *big.Int) {
	lastDot := strings.LastIndexByte(suffix, '.')
	if lastDot == -1 {
		return suffix, nil
	}
	counterText := suffix[lastDot+1:]
	if counterText == "" || strings.Trim(counterText, "0123456789") != "" {
		return suffix, nil
	}
	counter, _ := new(big.Int).SetString(counterText, 10)
	return suffix[:lastDot], counter
}
