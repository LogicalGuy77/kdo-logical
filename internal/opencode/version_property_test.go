//go:build property

package opencode

import (
	"fmt"
	"reflect"
	"sort"
	"testing"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

// genVersion generates a valid Version struct with constrained values.
func genVersion() gopter.Gen {
	return gen.Struct(reflect.TypeOf(Version{}), map[string]gopter.Gen{
		"Major":      gen.IntRange(0, 99),
		"Minor":      gen.IntRange(0, 99),
		"Patch":      gen.IntRange(0, 99),
		"Prerelease": genPrerelease(),
	})
}

// genPrerelease generates valid prerelease identifiers.
func genPrerelease() gopter.Gen {
	return gen.OneConstOf(
		"",
		"alpha",
		"alpha.1",
		"alpha.2",
		"alpha.beta",
		"beta",
		"beta.1",
		"beta.2",
		"beta.11",
		"rc.1",
		"rc.2",
		"0",
		"1",
		"2",
	)
}

// genValidVersionString generates a valid semantic version string.
func genValidVersionString() gopter.Gen {
	return genVersion().Map(func(v Version) string {
		return v.String()
	})
}

// genValidVersionStringWithPrefix generates version strings with optional v prefix.
func genValidVersionStringWithPrefix() gopter.Gen {
	return gen.Struct(reflect.TypeOf(struct {
		Version   Version
		HasPrefix bool
	}{}), map[string]gopter.Gen{
		"Version":   genVersion(),
		"HasPrefix": gen.Bool(),
	}).Map(func(s struct {
		Version   Version
		HasPrefix bool
	}) string {
		if s.HasPrefix {
			return "v" + s.Version.String()
		}
		return s.Version.String()
	})
}

// TestProperty_SemanticVersionOrdering tests Property 4 from the design document:
// For any two valid semantic version strings, the version comparison function must
// correctly determine which is greater, less, or equal, following semver precedence rules.
//
// **Validates: Requirements 1.3, 1.5**
func TestProperty_SemanticVersionOrdering(t *testing.T) {
	properties := gopter.NewProperties(gopter.DefaultTestParameters())

	// Property 1: Reflexivity - v.Compare(v) == 0 for any valid version
	// **Validates: Requirements 1.3, 1.5**
	properties.Property("reflexivity: v.Compare(v) == 0", prop.ForAll(
		func(v Version) bool {
			cmp := v.Compare(v)
			if cmp != 0 {
				t.Logf("Reflexivity failed: %s.Compare(%s) = %d, expected 0",
					v.String(), v.String(), cmp)
				return false
			}
			return true
		},
		genVersion(),
	))

	// Property 2: Antisymmetry - if v1.Compare(v2) == -1 then v2.Compare(v1) == 1
	// **Validates: Requirements 1.3, 1.5**
	properties.Property("antisymmetry: if v1 < v2 then v2 > v1", prop.ForAll(
		func(v1, v2 Version) bool {
			cmp1 := v1.Compare(v2)
			cmp2 := v2.Compare(v1)

			// If v1 < v2, then v2 > v1
			if cmp1 == -1 && cmp2 != 1 {
				t.Logf("Antisymmetry failed: %s < %s but reverse comparison = %d",
					v1.String(), v2.String(), cmp2)
				return false
			}

			// If v1 > v2, then v2 < v1
			if cmp1 == 1 && cmp2 != -1 {
				t.Logf("Antisymmetry failed: %s > %s but reverse comparison = %d",
					v1.String(), v2.String(), cmp2)
				return false
			}

			// If v1 == v2, then v2 == v1
			if cmp1 == 0 && cmp2 != 0 {
				t.Logf("Antisymmetry failed: %s == %s but reverse comparison = %d",
					v1.String(), v2.String(), cmp2)
				return false
			}

			return true
		},
		genVersion(),
		genVersion(),
	))

	// Property 3: Transitivity - if v1 < v2 and v2 < v3 then v1 < v3
	// **Validates: Requirements 1.3, 1.5**
	properties.Property("transitivity: if v1 < v2 and v2 < v3 then v1 < v3", prop.ForAll(
		func(v1, v2, v3 Version) bool {
			cmp12 := v1.Compare(v2)
			cmp23 := v2.Compare(v3)
			cmp13 := v1.Compare(v3)

			// If v1 < v2 and v2 < v3, then v1 < v3
			if cmp12 == -1 && cmp23 == -1 {
				if cmp13 != -1 {
					t.Logf("Transitivity failed: %s < %s < %s but %s.Compare(%s) = %d",
						v1.String(), v2.String(), v3.String(),
						v1.String(), v3.String(), cmp13)
					return false
				}
			}

			// If v1 > v2 and v2 > v3, then v1 > v3
			if cmp12 == 1 && cmp23 == 1 {
				if cmp13 != 1 {
					t.Logf("Transitivity failed: %s > %s > %s but %s.Compare(%s) = %d",
						v1.String(), v2.String(), v3.String(),
						v1.String(), v3.String(), cmp13)
					return false
				}
			}

			// If v1 == v2 and v2 == v3, then v1 == v3
			if cmp12 == 0 && cmp23 == 0 {
				if cmp13 != 0 {
					t.Logf("Transitivity failed: %s == %s == %s but %s.Compare(%s) = %d",
						v1.String(), v2.String(), v3.String(),
						v1.String(), v3.String(), cmp13)
					return false
				}
			}

			return true
		},
		genVersion(),
		genVersion(),
		genVersion(),
	))

	// Property 4: Prerelease ordering - prerelease < release for same major.minor.patch
	// **Validates: Requirements 1.3, 1.5**
	properties.Property("prerelease < release for same version", prop.ForAll(
		func(major, minor, patch int, prerelease string) bool {
			if prerelease == "" {
				return true // Skip if no prerelease
			}

			prereleaseVersion := Version{
				Major:      major,
				Minor:      minor,
				Patch:      patch,
				Prerelease: prerelease,
			}
			releaseVersion := Version{
				Major: major,
				Minor: minor,
				Patch: patch,
			}

			cmp := prereleaseVersion.Compare(releaseVersion)
			if cmp != -1 {
				t.Logf("Prerelease ordering failed: %s should be < %s, got %d",
					prereleaseVersion.String(), releaseVersion.String(), cmp)
				return false
			}

			return true
		},
		gen.IntRange(0, 99),
		gen.IntRange(0, 99),
		gen.IntRange(0, 99),
		gen.OneConstOf("alpha", "beta", "rc.1", "0", "1"),
	))

	// Property 5: IsVersionAtLeast consistency
	// IsVersionAtLeast(a, b) == (CompareVersions(a, b) >= 0)
	// **Validates: Requirements 1.3, 1.5**
	properties.Property("IsVersionAtLeast consistent with CompareVersions", prop.ForAll(
		func(v1, v2 Version) bool {
			s1 := v1.String()
			s2 := v2.String()

			cmp, err := CompareVersions(s1, s2)
			if err != nil {
				t.Logf("CompareVersions error: %v", err)
				return false
			}

			atLeast, err := IsVersionAtLeast(s1, s2)
			if err != nil {
				t.Logf("IsVersionAtLeast error: %v", err)
				return false
			}

			expected := cmp >= 0
			if atLeast != expected {
				t.Logf("IsVersionAtLeast inconsistent: %s vs %s, Compare=%d, AtLeast=%v, expected=%v",
					s1, s2, cmp, atLeast, expected)
				return false
			}

			return true
		},
		genVersion(),
		genVersion(),
	))

	properties.TestingRun(t)
}

// TestProperty_VersionCompareReturnValues tests that Compare always returns -1, 0, or 1.
//
// **Validates: Requirements 1.3, 1.5**
func TestProperty_VersionCompareReturnValues(t *testing.T) {
	properties := gopter.NewProperties(gopter.DefaultTestParameters())

	properties.Property("Compare returns only -1, 0, or 1", prop.ForAll(
		func(v1, v2 Version) bool {
			cmp := v1.Compare(v2)
			if cmp != -1 && cmp != 0 && cmp != 1 {
				t.Logf("Invalid Compare result: %s.Compare(%s) = %d",
					v1.String(), v2.String(), cmp)
				return false
			}
			return true
		},
		genVersion(),
		genVersion(),
	))

	properties.TestingRun(t)
}

// TestProperty_ParseVersionRoundTrip tests that parsing a version string and
// converting back to string preserves the version information.
//
// **Validates: Requirements 1.3, 1.5**
func TestProperty_ParseVersionRoundTrip(t *testing.T) {
	properties := gopter.NewProperties(gopter.DefaultTestParameters())

	properties.Property("parse and string round-trip preserves version", prop.ForAll(
		func(v Version) bool {
			s := v.String()
			parsed, err := ParseVersion(s)
			if err != nil {
				t.Logf("ParseVersion(%q) error: %v", s, err)
				return false
			}

			if parsed.Major != v.Major {
				t.Logf("Major mismatch: %d != %d", parsed.Major, v.Major)
				return false
			}
			if parsed.Minor != v.Minor {
				t.Logf("Minor mismatch: %d != %d", parsed.Minor, v.Minor)
				return false
			}
			if parsed.Patch != v.Patch {
				t.Logf("Patch mismatch: %d != %d", parsed.Patch, v.Patch)
				return false
			}
			if parsed.Prerelease != v.Prerelease {
				t.Logf("Prerelease mismatch: %q != %q", parsed.Prerelease, v.Prerelease)
				return false
			}

			return true
		},
		genVersion(),
	))

	properties.TestingRun(t)
}

// TestProperty_VersionPrefixEquivalence tests that versions with and without
// 'v' prefix are treated as equivalent.
//
// **Validates: Requirements 1.3, 1.5**
func TestProperty_VersionPrefixEquivalence(t *testing.T) {
	properties := gopter.NewProperties(gopter.DefaultTestParameters())

	properties.Property("v prefix does not affect comparison", prop.ForAll(
		func(v Version) bool {
			withPrefix := "v" + v.String()
			withoutPrefix := v.String()

			cmp, err := CompareVersions(withPrefix, withoutPrefix)
			if err != nil {
				t.Logf("CompareVersions error: %v", err)
				return false
			}

			if cmp != 0 {
				t.Logf("v prefix affected comparison: %s vs %s = %d",
					withPrefix, withoutPrefix, cmp)
				return false
			}

			return true
		},
		genVersion(),
	))

	properties.TestingRun(t)
}

// TestProperty_VersionSortingConsistency tests that sorting versions produces
// a consistent ordering that respects the comparison function.
//
// **Validates: Requirements 1.3, 1.5**
func TestProperty_VersionSortingConsistency(t *testing.T) {
	properties := gopter.NewProperties(gopter.DefaultTestParameters())

	properties.Property("sorted versions are in ascending order", prop.ForAll(
		func(versions []Version) bool {
			if len(versions) < 2 {
				return true
			}

			// Sort versions
			sorted := make([]Version, len(versions))
			copy(sorted, versions)
			sort.Slice(sorted, func(i, j int) bool {
				return sorted[i].Compare(sorted[j]) < 0
			})

			// Verify sorted order
			for i := 0; i < len(sorted)-1; i++ {
				cmp := sorted[i].Compare(sorted[i+1])
				if cmp > 0 {
					t.Logf("Sort order violated: %s should be <= %s",
						sorted[i].String(), sorted[i+1].String())
					return false
				}
			}

			return true
		},
		gen.SliceOfN(5, genVersion()),
	))

	properties.TestingRun(t)
}

// TestProperty_MajorVersionDominance tests that major version differences
// always dominate minor and patch differences.
//
// **Validates: Requirements 1.3, 1.5**
func TestProperty_MajorVersionDominance(t *testing.T) {
	properties := gopter.NewProperties(gopter.DefaultTestParameters())

	properties.Property("higher major version is always greater", prop.ForAll(
		func(major1, major2, minor1, minor2, patch1, patch2 int) bool {
			if major1 >= major2 {
				return true // Skip when major1 is not less than major2
			}

			v1 := Version{Major: major1, Minor: minor1, Patch: patch1}
			v2 := Version{Major: major2, Minor: minor2, Patch: patch2}

			cmp := v1.Compare(v2)
			if cmp != -1 {
				t.Logf("Major dominance failed: %s should be < %s",
					v1.String(), v2.String())
				return false
			}

			return true
		},
		gen.IntRange(0, 49),
		gen.IntRange(50, 99),
		gen.IntRange(0, 99),
		gen.IntRange(0, 99),
		gen.IntRange(0, 99),
		gen.IntRange(0, 99),
	))

	properties.TestingRun(t)
}

// TestProperty_MinorVersionDominance tests that minor version differences
// dominate patch differences when major versions are equal.
//
// **Validates: Requirements 1.3, 1.5**
func TestProperty_MinorVersionDominance(t *testing.T) {
	properties := gopter.NewProperties(gopter.DefaultTestParameters())

	properties.Property("higher minor version is greater when major equal", prop.ForAll(
		func(major, minor1, minor2, patch1, patch2 int) bool {
			if minor1 >= minor2 {
				return true // Skip when minor1 is not less than minor2
			}

			v1 := Version{Major: major, Minor: minor1, Patch: patch1}
			v2 := Version{Major: major, Minor: minor2, Patch: patch2}

			cmp := v1.Compare(v2)
			if cmp != -1 {
				t.Logf("Minor dominance failed: %s should be < %s",
					v1.String(), v2.String())
				return false
			}

			return true
		},
		gen.IntRange(0, 99),
		gen.IntRange(0, 49),
		gen.IntRange(50, 99),
		gen.IntRange(0, 99),
		gen.IntRange(0, 99),
	))

	properties.TestingRun(t)
}

// TestProperty_PrereleaseAlphabeticOrdering tests that alphabetic prerelease
// identifiers are compared lexicographically.
//
// **Validates: Requirements 1.3, 1.5**
func TestProperty_PrereleaseAlphabeticOrdering(t *testing.T) {
	properties := gopter.NewProperties(gopter.DefaultTestParameters())

	// Test known alphabetic ordering: alpha < beta < rc
	properties.Property("alpha < beta < rc ordering", prop.ForAll(
		func(major, minor, patch int) bool {
			alpha := Version{Major: major, Minor: minor, Patch: patch, Prerelease: "alpha"}
			beta := Version{Major: major, Minor: minor, Patch: patch, Prerelease: "beta"}
			rc := Version{Major: major, Minor: minor, Patch: patch, Prerelease: "rc"}
			release := Version{Major: major, Minor: minor, Patch: patch}

			if alpha.Compare(beta) != -1 {
				t.Logf("alpha should be < beta")
				return false
			}
			if beta.Compare(rc) != -1 {
				t.Logf("beta should be < rc")
				return false
			}
			if rc.Compare(release) != -1 {
				t.Logf("rc should be < release")
				return false
			}

			return true
		},
		gen.IntRange(0, 99),
		gen.IntRange(0, 99),
		gen.IntRange(0, 99),
	))

	properties.TestingRun(t)
}

// TestProperty_NumericPrereleaseOrdering tests that numeric prerelease
// identifiers are compared numerically, not lexicographically.
//
// **Validates: Requirements 1.3, 1.5**
func TestProperty_NumericPrereleaseOrdering(t *testing.T) {
	properties := gopter.NewProperties(gopter.DefaultTestParameters())

	properties.Property("numeric prereleases compared numerically", prop.ForAll(
		func(major, minor, patch, num1, num2 int) bool {
			if num1 >= num2 {
				return true // Skip when num1 is not less than num2
			}

			v1 := Version{
				Major:      major,
				Minor:      minor,
				Patch:      patch,
				Prerelease: fmt.Sprintf("%d", num1),
			}
			v2 := Version{
				Major:      major,
				Minor:      minor,
				Patch:      patch,
				Prerelease: fmt.Sprintf("%d", num2),
			}

			cmp := v1.Compare(v2)
			if cmp != -1 {
				t.Logf("Numeric prerelease ordering failed: %s should be < %s",
					v1.String(), v2.String())
				return false
			}

			return true
		},
		gen.IntRange(0, 99),
		gen.IntRange(0, 99),
		gen.IntRange(0, 99),
		gen.IntRange(0, 49),
		gen.IntRange(50, 99),
	))

	// Specific test: 2 < 11 numerically (not lexicographically where "2" > "11")
	properties.Property("2 < 11 numerically in prerelease", prop.ForAll(
		func(major, minor, patch int) bool {
			v2 := Version{Major: major, Minor: minor, Patch: patch, Prerelease: "beta.2"}
			v11 := Version{Major: major, Minor: minor, Patch: patch, Prerelease: "beta.11"}

			cmp := v2.Compare(v11)
			if cmp != -1 {
				t.Logf("beta.2 should be < beta.11, got %d", cmp)
				return false
			}

			return true
		},
		gen.IntRange(0, 99),
		gen.IntRange(0, 99),
		gen.IntRange(0, 99),
	))

	properties.TestingRun(t)
}

// TestProperty_NumericVsAlphanumericPrerelease tests that numeric identifiers
// have lower precedence than alphanumeric identifiers per semver spec.
//
// **Validates: Requirements 1.3, 1.5**
func TestProperty_NumericVsAlphanumericPrerelease(t *testing.T) {
	properties := gopter.NewProperties(gopter.DefaultTestParameters())

	properties.Property("numeric < alphanumeric in prerelease", prop.ForAll(
		func(major, minor, patch, num int) bool {
			numeric := Version{
				Major:      major,
				Minor:      minor,
				Patch:      patch,
				Prerelease: fmt.Sprintf("%d", num),
			}
			alpha := Version{
				Major:      major,
				Minor:      minor,
				Patch:      patch,
				Prerelease: "alpha",
			}

			cmp := numeric.Compare(alpha)
			if cmp != -1 {
				t.Logf("Numeric prerelease should be < alphanumeric: %s vs %s = %d",
					numeric.String(), alpha.String(), cmp)
				return false
			}

			return true
		},
		gen.IntRange(0, 99),
		gen.IntRange(0, 99),
		gen.IntRange(0, 99),
		gen.IntRange(0, 99),
	))

	properties.TestingRun(t)
}

// TestProperty_CompareVersionsErrorHandling tests that CompareVersions
// returns errors for invalid version strings.
//
// **Validates: Requirements 1.3, 1.5**
func TestProperty_CompareVersionsErrorHandling(t *testing.T) {
	properties := gopter.NewProperties(gopter.DefaultTestParameters())

	// Generate invalid version strings
	genInvalidVersion := gen.OneConstOf(
		"",
		"invalid",
		"1.0",
		"1",
		"a.b.c",
		"1.0.0.0",
		"v",
		"1.0.0-",
	)

	properties.Property("invalid version strings return error", prop.ForAll(
		func(invalid string) bool {
			_, err := CompareVersions(invalid, "1.0.0")
			if err == nil {
				t.Logf("Expected error for invalid version: %q", invalid)
				return false
			}
			return true
		},
		genInvalidVersion,
	))

	properties.Property("valid vs invalid returns error", prop.ForAll(
		func(v Version, invalid string) bool {
			_, err := CompareVersions(v.String(), invalid)
			if err == nil {
				t.Logf("Expected error for invalid version: %q", invalid)
				return false
			}
			return true
		},
		genVersion(),
		genInvalidVersion,
	))

	properties.TestingRun(t)
}
