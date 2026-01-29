package opencode

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// Version represents a parsed semantic version.
type Version struct {
	Major      int
	Minor      int
	Patch      int
	Prerelease string
}

// ErrInvalidVersion indicates a version string could not be parsed.
var ErrInvalidVersion = fmt.Errorf("invalid version string")

// semverRegex matches semantic version strings with optional v prefix.
var semverRegex = regexp.MustCompile(
	`^v?(\d+)\.(\d+)\.(\d+)(?:-([0-9A-Za-z-.]+))?$`,
)

// ParseVersion parses a semantic version string into a Version struct.
// Handles versions with or without 'v' prefix (e.g., "1.0.0" and "v1.0.0").
func ParseVersion(s string) (Version, error) {
	matches := semverRegex.FindStringSubmatch(s)
	if matches == nil {
		return Version{}, fmt.Errorf("%w: %q", ErrInvalidVersion, s)
	}

	return buildVersion(matches)
}

// buildVersion constructs a Version from regex matches.
func buildVersion(matches []string) (Version, error) {
	major, err := strconv.Atoi(matches[1])
	if err != nil {
		return Version{}, fmt.Errorf("parsing major version: %w", err)
	}

	minor, err := strconv.Atoi(matches[2])
	if err != nil {
		return Version{}, fmt.Errorf("parsing minor version: %w", err)
	}

	patch, err := strconv.Atoi(matches[3])
	if err != nil {
		return Version{}, fmt.Errorf("parsing patch version: %w", err)
	}

	return Version{
		Major:      major,
		Minor:      minor,
		Patch:      patch,
		Prerelease: matches[4],
	}, nil
}

// String returns the version as a string without 'v' prefix.
func (v Version) String() string {
	if v.Prerelease == "" {
		return fmt.Sprintf("%d.%d.%d", v.Major, v.Minor, v.Patch)
	}
	return fmt.Sprintf("%d.%d.%d-%s", v.Major, v.Minor, v.Patch, v.Prerelease)
}

// IsPrerelease returns true if this version has a prerelease identifier.
func (v Version) IsPrerelease() bool {
	return v.Prerelease != ""
}

// CompareVersions compares two semantic version strings.
// Returns -1 if a < b, 0 if a == b, 1 if a > b.
// Returns error if either version string is invalid.
func CompareVersions(a, b string) (int, error) {
	va, err := ParseVersion(a)
	if err != nil {
		return 0, fmt.Errorf("parsing version a: %w", err)
	}

	vb, err := ParseVersion(b)
	if err != nil {
		return 0, fmt.Errorf("parsing version b: %w", err)
	}

	return va.Compare(vb), nil
}

// Compare compares this version with another.
// Returns -1 if v < other, 0 if v == other, 1 if v > other.
func (v Version) Compare(other Version) int {
	if cmp := compareInts(v.Major, other.Major); cmp != 0 {
		return cmp
	}

	if cmp := compareInts(v.Minor, other.Minor); cmp != 0 {
		return cmp
	}

	if cmp := compareInts(v.Patch, other.Patch); cmp != 0 {
		return cmp
	}

	return comparePrereleases(v.Prerelease, other.Prerelease)
}

// compareInts compares two integers, returning -1, 0, or 1.
func compareInts(a, b int) int {
	if a < b {
		return -1
	}
	if a > b {
		return 1
	}
	return 0
}

// comparePrereleases compares prerelease identifiers per semver spec.
// Empty prerelease (release version) > any prerelease.
func comparePrereleases(a, b string) int {
	if a == b {
		return 0
	}

	// Release version has higher precedence than prerelease
	if a == "" {
		return 1
	}
	if b == "" {
		return -1
	}

	return comparePrereleaseIdentifiers(a, b)
}

// comparePrereleaseIdentifiers compares dot-separated prerelease identifiers.
func comparePrereleaseIdentifiers(a, b string) int {
	partsA := strings.Split(a, ".")
	partsB := strings.Split(b, ".")

	minLen := len(partsA)
	if len(partsB) < minLen {
		minLen = len(partsB)
	}

	for i := 0; i < minLen; i++ {
		if cmp := compareIdentifier(partsA[i], partsB[i]); cmp != 0 {
			return cmp
		}
	}

	// Longer prerelease has higher precedence
	return compareInts(len(partsA), len(partsB))
}

// compareIdentifier compares a single prerelease identifier.
// Numeric identifiers are compared as integers; alphanumeric as strings.
func compareIdentifier(a, b string) int {
	aNum, aIsNum := parseNumericIdentifier(a)
	bNum, bIsNum := parseNumericIdentifier(b)

	// Numeric identifiers have lower precedence than alphanumeric
	if aIsNum && !bIsNum {
		return -1
	}
	if !aIsNum && bIsNum {
		return 1
	}

	if aIsNum && bIsNum {
		return compareInts(aNum, bNum)
	}

	return strings.Compare(a, b)
}

// parseNumericIdentifier attempts to parse an identifier as a number.
func parseNumericIdentifier(s string) (int, bool) {
	n, err := strconv.Atoi(s)
	return n, err == nil
}

// IsVersionAtLeast checks if current version meets minimum requirement.
// Returns true if current >= minimum.
func IsVersionAtLeast(current, minimum string) (bool, error) {
	cmp, err := CompareVersions(current, minimum)
	if err != nil {
		return false, err
	}
	return cmp >= 0, nil
}
