package versioning

import (
	"cmp"
	"slices"
	"strings"

	"github.com/Masterminds/semver/v3"
)

func compareVersions(left, right *semver.Version) int {
	leftSuffix, rightSuffix := left.Prerelease(), right.Prerelease()
	if leftSuffix == "" || rightSuffix == "" ||
		left.Major() != right.Major() || left.Minor() != right.Minor() || left.Patch() != right.Patch() {
		return left.Compare(right)
	}

	return slices.CompareFunc(strings.Split(leftSuffix, "."), strings.Split(rightSuffix, "."), comparePrereleaseIdentifiers)
}

func comparePrereleaseIdentifiers(left, right string) int {
	leftNumeric := strings.Trim(left, "0123456789") == ""
	rightNumeric := strings.Trim(right, "0123456789") == ""
	switch {
	case leftNumeric && !rightNumeric:
		return -1
	case rightNumeric && !leftNumeric:
		return 1
	case leftNumeric && len(left) != len(right):
		// Valid numeric identifiers have no leading zeros, so length orders them
		// by magnitude even when they exceed uint64.
		return cmp.Compare(len(left), len(right))
	default:
		return strings.Compare(left, right)
	}
}
