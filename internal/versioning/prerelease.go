package versioning

import (
	"context"
	"errors"
	"fmt"
	"math/big"
	"strings"

	"github.com/Masterminds/semver/v3"
)

func Prerelease(ctx context.Context, suffix string) (*semver.Version, error) {
	current, tag, err := getCurrentVersion(ctx)
	if err != nil {
		return nil, err
	}
	if suffix == "" && current.Prerelease() == "" {
		return nil, errors.New("use --prerelease to name the series, for example --prerelease rc")
	}

	next, err := nextFromTag(ctx, current, tag)
	if err != nil {
		return nil, err
	}

	currentBase := semver.New(current.Major(), current.Minor(), current.Patch(), "", "")
	base := semver.New(next.Major(), next.Minor(), next.Patch(), "", "")
	if current.Prerelease() == "" && base.Equal(currentBase) {
		base, err = bumpVersion(currentBase, patchBump)
		if err != nil {
			return nil, err
		}
	}

	currentSeries, currentNumber := prereleaseSeries(current.Prerelease())
	series, explicitNumber := prereleaseSeries(suffix)
	if explicitNumber == nil {
		if suffix == "" {
			series = currentSeries
		}
		counter := "0"
		if base.Equal(currentBase) && series == currentSeries && currentNumber != nil {
			counter = currentNumber.Add(currentNumber, big.NewInt(1)).String()
		}
		suffix = series + "." + counter
	}

	result, err := base.SetPrerelease(suffix)
	if err != nil {
		return nil, fmt.Errorf("invalid prerelease suffix %q: %w", suffix, err)
	}
	return &result, nil
}

func prereleaseSeries(suffix string) (string, *big.Int) {
	dot := strings.LastIndexByte(suffix, '.')
	if dot == -1 {
		return suffix, nil
	}
	number := suffix[dot+1:]
	if number == "" || strings.Trim(number, "0123456789") != "" {
		return suffix, nil
	}
	counter, _ := new(big.Int).SetString(number, 10)
	return suffix[:dot], counter
}
