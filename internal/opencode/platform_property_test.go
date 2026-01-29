//go:build property

package opencode

import (
	"fmt"
	"reflect"
	"regexp"
	"runtime"
	"strings"
	"testing"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

// validOSValues contains all valid OS values for platform detection.
var validOSValues = []string{"darwin", "linux", "windows"}

// validArchValues contains all valid architecture values for platform detection.
var validArchValues = []string{"amd64", "arm64"}

// genValidVersion generates a valid semantic version string.
// Constrains to realistic version patterns: v?MAJOR.MINOR.PATCH[-prerelease]
func genValidVersion() gopter.Gen {
	return gen.Struct(reflect.TypeOf(struct {
		Major      int
		Minor      int
		Patch      int
		Prerelease string
	}{}), map[string]gopter.Gen{
		"Major":      gen.IntRange(0, 99),
		"Minor":      gen.IntRange(0, 99),
		"Patch":      gen.IntRange(0, 99),
		"Prerelease": gen.OneConstOf("", "-alpha", "-beta", "-rc1", "-rc2"),
	}).Map(func(v struct {
		Major      int
		Minor      int
		Patch      int
		Prerelease string
	}) string {
		return fmt.Sprintf("%d.%d.%d%s", v.Major, v.Minor, v.Patch, v.Prerelease)
	})
}

// TestProperty_PlatformDetectionValidity tests Property 1 from the design document:
// For any execution of platform detection, the returned OS must be one of
// {darwin, linux, windows} and the returned architecture must be one of
// {amd64, arm64}, and the combination must be in the supported platforms list.
//
// **Validates: Requirements 1.1, 8.1**
func TestProperty_PlatformDetectionValidity(t *testing.T) {
	properties := gopter.NewProperties(gopter.DefaultTestParameters())

	// Property: DetectPlatform always returns valid OS
	properties.Property("DetectPlatform returns valid OS", prop.ForAll(
		func(_ int) bool {
			platform := DetectPlatform()
			for _, validOS := range validOSValues {
				if platform.OS == validOS {
					return true
				}
			}
			t.Logf("Invalid OS detected: %s", platform.OS)
			return false
		},
		gen.IntRange(0, 100),
	))

	// Property: DetectPlatform always returns valid architecture
	properties.Property("DetectPlatform returns valid architecture", prop.ForAll(
		func(_ int) bool {
			platform := DetectPlatform()
			for _, validArch := range validArchValues {
				if platform.Arch == validArch {
					return true
				}
			}
			t.Logf("Invalid architecture detected: %s", platform.Arch)
			return false
		},
		gen.IntRange(0, 100),
	))

	// Property: DetectPlatform matches runtime values
	properties.Property("DetectPlatform matches runtime.GOOS and runtime.GOARCH", prop.ForAll(
		func(_ int) bool {
			platform := DetectPlatform()
			if platform.OS != runtime.GOOS {
				t.Logf("OS mismatch: expected %s, got %s", runtime.GOOS, platform.OS)
				return false
			}
			if platform.Arch != runtime.GOARCH {
				t.Logf("Arch mismatch: expected %s, got %s", runtime.GOARCH, platform.Arch)
				return false
			}
			return true
		},
		gen.IntRange(0, 100),
	))

	// Property: DetectPlatform is deterministic
	properties.Property("DetectPlatform is deterministic", prop.ForAll(
		func(_ int) bool {
			p1 := DetectPlatform()
			p2 := DetectPlatform()
			return p1.OS == p2.OS && p1.Arch == p2.Arch
		},
		gen.IntRange(0, 100),
	))

	// Property: All supported platforms have valid OS and Arch values
	properties.Property("all supported platforms have valid OS and Arch", prop.ForAll(
		func(idx int) bool {
			if idx < 0 || idx >= len(SupportedPlatforms) {
				return true
			}
			platform := SupportedPlatforms[idx]

			osValid := false
			for _, validOS := range validOSValues {
				if platform.OS == validOS {
					osValid = true
					break
				}
			}
			if !osValid {
				t.Logf("Invalid OS in SupportedPlatforms[%d]: %s", idx, platform.OS)
				return false
			}

			archValid := false
			for _, validArch := range validArchValues {
				if platform.Arch == validArch {
					archValid = true
					break
				}
			}
			if !archValid {
				t.Logf("Invalid Arch in SupportedPlatforms[%d]: %s", idx, platform.Arch)
				return false
			}

			return true
		},
		gen.IntRange(0, len(SupportedPlatforms)-1),
	))

	properties.TestingRun(t)
}

// TestProperty_AssetNameGenerationCorrectness tests Property 2 from the design document:
// For any supported platform and version string, the generated asset name must follow
// the pattern `opencode_{version}_{os}_{arch}` with `.exe` suffix only for Windows.
//
// **Validates: Requirements 1.1, 8.2**
func TestProperty_AssetNameGenerationCorrectness(t *testing.T) {
	properties := gopter.NewProperties(gopter.DefaultTestParameters())

	// Asset name pattern: opencode_{version}_{os}_{arch}[.exe]
	assetNamePattern := regexp.MustCompile(`^opencode_([^_]+)_([^_]+)_([^_.]+)(\.exe)?$`)

	// Property: Asset name follows correct pattern for all supported platforms
	properties.Property("asset name follows pattern opencode_{version}_{os}_{arch}", prop.ForAll(
		func(platformIdx int, version string) bool {
			if platformIdx < 0 || platformIdx >= len(SupportedPlatforms) {
				return true
			}
			if version == "" {
				return true
			}

			platform := SupportedPlatforms[platformIdx]
			assetName := platform.AssetName(version)

			if !assetNamePattern.MatchString(assetName) {
				t.Logf("Asset name doesn't match pattern: %s", assetName)
				return false
			}

			matches := assetNamePattern.FindStringSubmatch(assetName)
			if len(matches) < 4 {
				t.Logf("Failed to extract components from asset name: %s", assetName)
				return false
			}

			extractedVersion := matches[1]
			extractedOS := matches[2]
			extractedArch := matches[3]
			hasExeExtension := len(matches) > 4 && matches[4] == ".exe"

			if extractedVersion != version {
				t.Logf("Version mismatch: expected %s, got %s", version, extractedVersion)
				return false
			}

			if extractedOS != platform.OS {
				t.Logf("OS mismatch: expected %s, got %s", platform.OS, extractedOS)
				return false
			}

			if extractedArch != platform.Arch {
				t.Logf("Arch mismatch: expected %s, got %s", platform.Arch, extractedArch)
				return false
			}

			if platform.OS == "windows" && !hasExeExtension {
				t.Logf("Windows asset missing .exe extension: %s", assetName)
				return false
			}
			if platform.OS != "windows" && hasExeExtension {
				t.Logf("Non-Windows asset has .exe extension: %s", assetName)
				return false
			}

			return true
		},
		gen.IntRange(0, len(SupportedPlatforms)-1),
		genVersionString(),
	))

	// Property: Asset name contains all required components
	properties.Property("asset name contains version, os, and arch", prop.ForAll(
		func(platformIdx int, version string) bool {
			if platformIdx < 0 || platformIdx >= len(SupportedPlatforms) {
				return true
			}
			if version == "" {
				return true
			}

			platform := SupportedPlatforms[platformIdx]
			assetName := platform.AssetName(version)

			if !strings.Contains(assetName, version) {
				t.Logf("Asset name missing version: %s (expected %s)", assetName, version)
				return false
			}

			if !strings.Contains(assetName, platform.OS) {
				t.Logf("Asset name missing OS: %s (expected %s)", assetName, platform.OS)
				return false
			}

			if !strings.Contains(assetName, platform.Arch) {
				t.Logf("Asset name missing Arch: %s (expected %s)", assetName, platform.Arch)
				return false
			}

			return true
		},
		gen.IntRange(0, len(SupportedPlatforms)-1),
		genVersionString(),
	))

	// Property: Asset name generation is deterministic
	properties.Property("asset name generation is deterministic", prop.ForAll(
		func(platformIdx int, version string) bool {
			if platformIdx < 0 || platformIdx >= len(SupportedPlatforms) {
				return true
			}

			platform := SupportedPlatforms[platformIdx]
			name1 := platform.AssetName(version)
			name2 := platform.AssetName(version)

			if name1 != name2 {
				t.Logf("Non-deterministic asset name: %s != %s", name1, name2)
				return false
			}

			return true
		},
		gen.IntRange(0, len(SupportedPlatforms)-1),
		genVersionString(),
	))

	properties.TestingRun(t)
}

// TestProperty_BinaryPathPlatformAppropriateness tests Property 3 from the design document:
// For any supported platform, the generated binary path must use the correct path
// separator (/ for Unix, \ for Windows) and the correct base directory
// (~/.kdo/bin/ on Unix, %APPDATA%\kdo\bin on Windows).
//
// **Validates: Requirements 1.6, 8.3**
func TestProperty_BinaryPathPlatformAppropriateness(t *testing.T) {
	properties := gopter.NewProperties(gopter.DefaultTestParameters())

	// Property: Binary path uses correct path separator for platform
	properties.Property("binary path uses correct path separator", prop.ForAll(
		func(platformIdx int) bool {
			if platformIdx < 0 || platformIdx >= len(SupportedPlatforms) {
				return true
			}

			platform := SupportedPlatforms[platformIdx]
			binaryPath, err := platform.BinaryPath()

			if err != nil {
				t.Logf("Skipping platform %s/%s: %v", platform.OS, platform.Arch, err)
				return true
			}

			if platform.OS == "windows" {
				if !strings.Contains(binaryPath, "kdo") || !strings.Contains(binaryPath, "bin") {
					t.Logf("Windows path missing expected components: %s", binaryPath)
					return false
				}
			} else {
				if strings.Contains(binaryPath, "\\") {
					t.Logf("Unix path contains backslash: %s", binaryPath)
					return false
				}
			}

			return true
		},
		gen.IntRange(0, len(SupportedPlatforms)-1),
	))

	// Property: Binary path contains correct directory structure
	properties.Property("binary path contains bin directory", prop.ForAll(
		func(platformIdx int) bool {
			if platformIdx < 0 || platformIdx >= len(SupportedPlatforms) {
				return true
			}

			platform := SupportedPlatforms[platformIdx]
			binaryPath, err := platform.BinaryPath()

			if err != nil {
				t.Logf("Skipping platform %s/%s: %v", platform.OS, platform.Arch, err)
				return true
			}

			if !strings.Contains(binaryPath, "bin") {
				t.Logf("Binary path missing 'bin' directory: %s", binaryPath)
				return false
			}

			if !strings.Contains(binaryPath, "kdo") {
				t.Logf("Binary path missing 'kdo' directory: %s", binaryPath)
				return false
			}

			return true
		},
		gen.IntRange(0, len(SupportedPlatforms)-1),
	))

	// Property: Binary path ends with correct binary name
	properties.Property("binary path ends with correct binary name", prop.ForAll(
		func(platformIdx int) bool {
			if platformIdx < 0 || platformIdx >= len(SupportedPlatforms) {
				return true
			}

			platform := SupportedPlatforms[platformIdx]
			binaryPath, err := platform.BinaryPath()

			if err != nil {
				t.Logf("Skipping platform %s/%s: %v", platform.OS, platform.Arch, err)
				return true
			}

			if platform.OS == "windows" {
				if !strings.HasSuffix(binaryPath, "opencode.exe") {
					t.Logf("Windows binary path should end with opencode.exe: %s", binaryPath)
					return false
				}
			} else {
				if !strings.HasSuffix(binaryPath, "opencode") {
					t.Logf("Unix binary path should end with opencode: %s", binaryPath)
					return false
				}
				if strings.HasSuffix(binaryPath, ".exe") {
					t.Logf("Unix binary path should not have .exe extension: %s", binaryPath)
					return false
				}
			}

			return true
		},
		gen.IntRange(0, len(SupportedPlatforms)-1),
	))

	// Property: Binary path generation is deterministic
	properties.Property("binary path generation is deterministic", prop.ForAll(
		func(platformIdx int) bool {
			if platformIdx < 0 || platformIdx >= len(SupportedPlatforms) {
				return true
			}

			platform := SupportedPlatforms[platformIdx]
			path1, err1 := platform.BinaryPath()
			path2, err2 := platform.BinaryPath()

			if (err1 == nil) != (err2 == nil) {
				t.Logf("Inconsistent error behavior: err1=%v, err2=%v", err1, err2)
				return false
			}

			if err1 != nil {
				return true
			}

			if path1 != path2 {
				t.Logf("Non-deterministic binary path: %s != %s", path1, path2)
				return false
			}

			return true
		},
		gen.IntRange(0, len(SupportedPlatforms)-1),
	))

	// Property: IsSupported returns true for all SupportedPlatforms
	properties.Property("IsSupported returns true for all supported platforms", prop.ForAll(
		func(platformIdx int) bool {
			if platformIdx < 0 || platformIdx >= len(SupportedPlatforms) {
				return true
			}

			platform := SupportedPlatforms[platformIdx]
			if !platform.IsSupported() {
				t.Logf("Platform %s/%s should be supported", platform.OS, platform.Arch)
				return false
			}

			return true
		},
		gen.IntRange(0, len(SupportedPlatforms)-1),
	))

	// Property: IsSupported returns false for unsupported platforms
	properties.Property("IsSupported returns false for unsupported platforms", prop.ForAll(
		func(os, arch string) bool {
			platform := Platform{OS: os, Arch: arch}

			isActuallySupported := false
			for _, supported := range SupportedPlatforms {
				if platform.OS == supported.OS && platform.Arch == supported.Arch {
					isActuallySupported = true
					break
				}
			}

			if platform.IsSupported() != isActuallySupported {
				t.Logf("IsSupported mismatch for %s/%s: expected %v, got %v",
					os, arch, isActuallySupported, platform.IsSupported())
				return false
			}

			return true
		},
		gen.OneConstOf("darwin", "linux", "windows", "freebsd", "openbsd"),
		gen.OneConstOf("amd64", "arm64", "386", "arm"),
	))

	properties.TestingRun(t)
}

// genVersionString generates realistic version strings for testing.
func genVersionString() gopter.Gen {
	return gen.OneConstOf(
		"0.0.1",
		"0.1.0",
		"1.0.0",
		"1.2.3",
		"2.0.0",
		"10.20.30",
		"0.0.1-alpha",
		"1.0.0-beta",
		"2.0.0-rc1",
		"1.2.3-alpha.1",
		"v1.0.0",
		"v2.3.4",
	)
}
