//go:build mage && property

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

// ============================================================================
// Property-Based Tests for Hook Installation
// ============================================================================
//
// These property tests verify that hook installation creates executable files
// with correct permissions across various repository configurations.
//
// **Property 1: Installation Creates Executable Hook Files**
// **Validates: Requirements 1.1, 1.5**

// TestProperty_InstallationCreatesExecutableHookFiles verifies that for any
// valid Git repository structure, after calling installHooksInDir(), both
// pre-commit and pre-push hook files exist with executable permissions (0755).
//
// **Property 1: Installation Creates Executable Hook Files**
// **Validates: Requirements 1.1, 1.5**
func TestProperty_InstallationCreatesExecutableHookFiles(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100

	properties := gopter.NewProperties(parameters)

	properties.Property("installation creates both hook files", prop.ForAll(
		func(dirSuffix string) bool {
			// Create a temporary directory for this test iteration
			baseDir, err := os.MkdirTemp("", "hooks-test-"+sanitizeDirName(dirSuffix))
			if err != nil {
				return false
			}
			defer os.RemoveAll(baseDir)

			// Create the hooks directory structure
			hooksDir := filepath.Join(baseDir, ".git", "hooks")
			if err := os.MkdirAll(hooksDir, 0o755); err != nil {
				return false
			}

			// Install hooks
			if err := installHooksInDir(hooksDir); err != nil {
				return false
			}

			// Verify both hook files exist
			preCommitPath := filepath.Join(hooksDir, "pre-commit")
			prePushPath := filepath.Join(hooksDir, "pre-push")

			if _, err := os.Stat(preCommitPath); os.IsNotExist(err) {
				return false
			}
			if _, err := os.Stat(prePushPath); os.IsNotExist(err) {
				return false
			}

			return true
		},
		gen.AlphaString(),
	))

	properties.TestingRun(t)
}

// TestProperty_InstallationCreatesExecutablePermissions verifies that for any
// valid Git repository structure, after calling installHooksInDir(), both
// hook files have executable permissions (0755).
//
// **Property 1: Installation Creates Executable Hook Files**
// **Validates: Requirements 1.1, 1.5**
func TestProperty_InstallationCreatesExecutablePermissions(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100

	properties := gopter.NewProperties(parameters)

	properties.Property("pre-commit hook has executable permissions", prop.ForAll(
		func(dirSuffix string) bool {
			baseDir, err := os.MkdirTemp("", "hooks-perm-"+sanitizeDirName(dirSuffix))
			if err != nil {
				return false
			}
			defer os.RemoveAll(baseDir)

			hooksDir := filepath.Join(baseDir, ".git", "hooks")
			if err := os.MkdirAll(hooksDir, 0o755); err != nil {
				return false
			}

			if err := installHooksInDir(hooksDir); err != nil {
				return false
			}

			preCommitPath := filepath.Join(hooksDir, "pre-commit")
			info, err := os.Stat(preCommitPath)
			if err != nil {
				return false
			}

			// Check for executable permissions (0755)
			return info.Mode().Perm() == hookFilePermissions
		},
		gen.AlphaString(),
	))

	properties.Property("pre-push hook has executable permissions", prop.ForAll(
		func(dirSuffix string) bool {
			baseDir, err := os.MkdirTemp("", "hooks-perm-"+sanitizeDirName(dirSuffix))
			if err != nil {
				return false
			}
			defer os.RemoveAll(baseDir)

			hooksDir := filepath.Join(baseDir, ".git", "hooks")
			if err := os.MkdirAll(hooksDir, 0o755); err != nil {
				return false
			}

			if err := installHooksInDir(hooksDir); err != nil {
				return false
			}

			prePushPath := filepath.Join(hooksDir, "pre-push")
			info, err := os.Stat(prePushPath)
			if err != nil {
				return false
			}

			// Check for executable permissions (0755)
			return info.Mode().Perm() == hookFilePermissions
		},
		gen.AlphaString(),
	))

	properties.TestingRun(t)
}

// TestProperty_InstallationWithRandomDirectoryDepth verifies that installation
// works correctly regardless of the directory depth of the hooks directory.
//
// **Property 1: Installation Creates Executable Hook Files**
// **Validates: Requirements 1.1, 1.5**
func TestProperty_InstallationWithRandomDirectoryDepth(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100

	properties := gopter.NewProperties(parameters)

	properties.Property("installation works at any directory depth", prop.ForAll(
		func(depth int) bool {
			// Limit depth to reasonable range (1-10)
			actualDepth := (depth % 10) + 1
			if actualDepth < 1 {
				actualDepth = 1
			}

			baseDir, err := os.MkdirTemp("", "hooks-depth-")
			if err != nil {
				return false
			}
			defer os.RemoveAll(baseDir)

			// Build nested directory path
			nestedPath := baseDir
			for i := 0; i < actualDepth; i++ {
				nestedPath = filepath.Join(nestedPath, "level")
			}
			hooksDir := filepath.Join(nestedPath, ".git", "hooks")

			if err := os.MkdirAll(hooksDir, 0o755); err != nil {
				return false
			}

			if err := installHooksInDir(hooksDir); err != nil {
				return false
			}

			// Verify both hooks exist with correct permissions
			for _, hookName := range []string{"pre-commit", "pre-push"} {
				hookPath := filepath.Join(hooksDir, hookName)
				info, err := os.Stat(hookPath)
				if err != nil {
					return false
				}
				if info.Mode().Perm() != hookFilePermissions {
					return false
				}
			}

			return true
		},
		gen.Int(),
	))

	properties.TestingRun(t)
}

// TestProperty_InstallationIdempotence verifies that running installation
// multiple times produces the same result (idempotent operation).
//
// **Property 1: Installation Creates Executable Hook Files**
// **Validates: Requirements 1.1, 1.5**
func TestProperty_InstallationIdempotence(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100

	properties := gopter.NewProperties(parameters)

	properties.Property("multiple installations produce same result", prop.ForAll(
		func(numInstalls int) bool {
			// Limit number of installs to reasonable range (2-5)
			actualInstalls := (numInstalls % 4) + 2
			if actualInstalls < 2 {
				actualInstalls = 2
			}

			baseDir, err := os.MkdirTemp("", "hooks-idempotent-")
			if err != nil {
				return false
			}
			defer os.RemoveAll(baseDir)

			hooksDir := filepath.Join(baseDir, ".git", "hooks")
			if err := os.MkdirAll(hooksDir, 0o755); err != nil {
				return false
			}

			// Run installation multiple times
			for i := 0; i < actualInstalls; i++ {
				if err := installHooksInDir(hooksDir); err != nil {
					return false
				}
			}

			// Verify both hooks exist with correct permissions
			for _, hookName := range []string{"pre-commit", "pre-push"} {
				hookPath := filepath.Join(hooksDir, hookName)
				info, err := os.Stat(hookPath)
				if err != nil {
					return false
				}
				if info.Mode().Perm() != hookFilePermissions {
					return false
				}

				// Verify the hook has exactly one kdo section
				content, err := os.ReadFile(hookPath)
				if err != nil {
					return false
				}
				if !hasKdoSection(string(content)) {
					return false
				}
				// Count occurrences of start marker - should be exactly 1
				if strings.Count(string(content), kdoHooksStartMarker) != 1 {
					return false
				}
			}

			return true
		},
		gen.Int(),
	))

	properties.TestingRun(t)
}

// TestProperty_InstallationCreatesValidHookContent verifies that installed
// hooks contain valid content with all required elements.
//
// **Property 1: Installation Creates Executable Hook Files**
// **Validates: Requirements 1.1, 1.5**
func TestProperty_InstallationCreatesValidHookContent(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100

	properties := gopter.NewProperties(parameters)

	properties.Property("installed hooks contain valid kdo sections", prop.ForAll(
		func(_ int) bool {
			baseDir, err := os.MkdirTemp("", "hooks-content-")
			if err != nil {
				return false
			}
			defer os.RemoveAll(baseDir)

			hooksDir := filepath.Join(baseDir, ".git", "hooks")
			if err := os.MkdirAll(hooksDir, 0o755); err != nil {
				return false
			}

			if err := installHooksInDir(hooksDir); err != nil {
				return false
			}

			// Verify pre-commit hook content
			preCommitContent, err := os.ReadFile(filepath.Join(hooksDir, "pre-commit"))
			if err != nil {
				return false
			}
			if !checkScriptRequiredElements(string(preCommitContent), "mage hooks:preCommit") {
				return false
			}

			// Verify pre-push hook content
			prePushContent, err := os.ReadFile(filepath.Join(hooksDir, "pre-push"))
			if err != nil {
				return false
			}
			if !checkScriptRequiredElements(string(prePushContent), "mage hooks:prePush") {
				return false
			}

			return true
		},
		gen.Int(),
	))

	properties.TestingRun(t)
}

// sanitizeDirName removes or replaces characters that are invalid in directory names.
func sanitizeDirName(s string) string {
	// Replace any problematic characters with underscores
	result := strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '_' {
			return r
		}
		return '_'
	}, s)

	// Limit length to avoid path length issues
	if len(result) > 20 {
		result = result[:20]
	}

	// Ensure non-empty
	if result == "" {
		result = "default"
	}

	return result
}

// ============================================================================
// Property-Based Tests for Generated Hook Scripts
// ============================================================================
//
// These property tests verify that generated hook scripts contain all required
// elements as specified in the design document.
//
// **Property 5: Generated Scripts Contain Required Elements**
// **Validates: Requirements 6.1, 6.2**

// TestProperty_GeneratedScripts_ContainStartMarker verifies that for any
// generated hook script, the content contains the KDO-HOOKS-START marker.
//
// **Property 5: Generated Scripts Contain Required Elements**
// **Validates: Requirements 6.1, 6.2**
func TestProperty_GeneratedScripts_ContainStartMarker(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100

	properties := gopter.NewProperties(parameters)

	properties.Property("pre-commit script contains KDO-HOOKS-START marker", prop.ForAll(
		func(_ int) bool {
			script := generatePreCommitScript()
			return strings.Contains(script, kdoHooksStartMarker)
		},
		gen.Int(), // Dummy generator to run 100 iterations
	))

	properties.Property("pre-push script contains KDO-HOOKS-START marker", prop.ForAll(
		func(_ int) bool {
			script := generatePrePushScript()
			return strings.Contains(script, kdoHooksStartMarker)
		},
		gen.Int(),
	))

	properties.TestingRun(t)
}

// TestProperty_GeneratedScripts_ContainEndMarker verifies that for any
// generated hook script, the content contains the KDO-HOOKS-END marker.
//
// **Property 5: Generated Scripts Contain Required Elements**
// **Validates: Requirements 6.1, 6.2**
func TestProperty_GeneratedScripts_ContainEndMarker(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100

	properties := gopter.NewProperties(parameters)

	properties.Property("pre-commit script contains KDO-HOOKS-END marker", prop.ForAll(
		func(_ int) bool {
			script := generatePreCommitScript()
			return strings.Contains(script, kdoHooksEndMarker)
		},
		gen.Int(),
	))

	properties.Property("pre-push script contains KDO-HOOKS-END marker", prop.ForAll(
		func(_ int) bool {
			script := generatePrePushScript()
			return strings.Contains(script, kdoHooksEndMarker)
		},
		gen.Int(),
	))

	properties.TestingRun(t)
}

// TestProperty_GeneratedScripts_ContainMageAvailabilityCheck verifies that
// for any generated hook script, the content contains a mage availability check.
//
// **Property 5: Generated Scripts Contain Required Elements**
// **Validates: Requirements 6.1, 6.2**
func TestProperty_GeneratedScripts_ContainMageAvailabilityCheck(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100

	properties := gopter.NewProperties(parameters)

	properties.Property("pre-commit script contains mage availability check", prop.ForAll(
		func(_ int) bool {
			script := generatePreCommitScript()
			return strings.Contains(script, "command -v mage")
		},
		gen.Int(),
	))

	properties.Property("pre-push script contains mage availability check", prop.ForAll(
		func(_ int) bool {
			script := generatePrePushScript()
			return strings.Contains(script, "command -v mage")
		},
		gen.Int(),
	))

	properties.TestingRun(t)
}

// TestProperty_GeneratedScripts_ContainCorrectMageTarget verifies that
// for any generated hook script, the content contains the appropriate
// mage target invocation (hooks:preCommit or hooks:prePush).
//
// **Property 5: Generated Scripts Contain Required Elements**
// **Validates: Requirements 6.1, 6.2**
func TestProperty_GeneratedScripts_ContainCorrectMageTarget(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100

	properties := gopter.NewProperties(parameters)

	properties.Property("pre-commit script contains hooks:preCommit target", prop.ForAll(
		func(_ int) bool {
			script := generatePreCommitScript()
			return strings.Contains(script, "mage hooks:preCommit")
		},
		gen.Int(),
	))

	properties.Property("pre-push script contains hooks:prePush target", prop.ForAll(
		func(_ int) bool {
			script := generatePrePushScript()
			return strings.Contains(script, "mage hooks:prePush")
		},
		gen.Int(),
	))

	properties.TestingRun(t)
}

// TestProperty_GeneratedScripts_MarkerOrdering verifies that for any
// generated hook script, the KDO-HOOKS-START marker appears before
// the KDO-HOOKS-END marker.
//
// **Property 5: Generated Scripts Contain Required Elements**
// **Validates: Requirements 6.1, 6.2**
func TestProperty_GeneratedScripts_MarkerOrdering(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100

	properties := gopter.NewProperties(parameters)

	properties.Property("pre-commit script has start marker before end marker", prop.ForAll(
		func(_ int) bool {
			script := generatePreCommitScript()
			startIdx := strings.Index(script, kdoHooksStartMarker)
			endIdx := strings.Index(script, kdoHooksEndMarker)
			return startIdx != -1 && endIdx != -1 && startIdx < endIdx
		},
		gen.Int(),
	))

	properties.Property("pre-push script has start marker before end marker", prop.ForAll(
		func(_ int) bool {
			script := generatePrePushScript()
			startIdx := strings.Index(script, kdoHooksStartMarker)
			endIdx := strings.Index(script, kdoHooksEndMarker)
			return startIdx != -1 && endIdx != -1 && startIdx < endIdx
		},
		gen.Int(),
	))

	properties.TestingRun(t)
}

// TestProperty_GeneratedScripts_MageTargetBetweenMarkers verifies that
// for any generated hook script, the mage target invocation appears
// between the start and end markers.
//
// **Property 5: Generated Scripts Contain Required Elements**
// **Validates: Requirements 6.1, 6.2**
func TestProperty_GeneratedScripts_MageTargetBetweenMarkers(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100

	properties := gopter.NewProperties(parameters)

	properties.Property("pre-commit mage target is between markers", prop.ForAll(
		func(_ int) bool {
			script := generatePreCommitScript()
			startIdx := strings.Index(script, kdoHooksStartMarker)
			endIdx := strings.Index(script, kdoHooksEndMarker)
			mageIdx := strings.Index(script, "mage hooks:preCommit")
			return startIdx != -1 && endIdx != -1 && mageIdx != -1 &&
				mageIdx > startIdx && mageIdx < endIdx
		},
		gen.Int(),
	))

	properties.Property("pre-push mage target is between markers", prop.ForAll(
		func(_ int) bool {
			script := generatePrePushScript()
			startIdx := strings.Index(script, kdoHooksStartMarker)
			endIdx := strings.Index(script, kdoHooksEndMarker)
			mageIdx := strings.Index(script, "mage hooks:prePush")
			return startIdx != -1 && endIdx != -1 && mageIdx != -1 &&
				mageIdx > startIdx && mageIdx < endIdx
		},
		gen.Int(),
	))

	properties.TestingRun(t)
}

// checkScriptRequiredElements verifies that a hook script contains all required
// elements: start marker, end marker, mage check, target, and proper ordering.
func checkScriptRequiredElements(script, expectedTarget string) bool {
	if !strings.Contains(script, kdoHooksStartMarker) ||
		!strings.Contains(script, kdoHooksEndMarker) ||
		!strings.Contains(script, "command -v mage") ||
		!strings.Contains(script, expectedTarget) {
		return false
	}

	startIdx := strings.Index(script, kdoHooksStartMarker)
	endIdx := strings.Index(script, kdoHooksEndMarker)
	mageIdx := strings.Index(script, expectedTarget)

	return startIdx < endIdx && mageIdx > startIdx && mageIdx < endIdx
}

// TestProperty_GeneratedScripts_AllRequiredElements verifies that for any
// generated hook script, ALL required elements are present simultaneously.
//
// **Property 5: Generated Scripts Contain Required Elements**
// **Validates: Requirements 6.1, 6.2**
func TestProperty_GeneratedScripts_AllRequiredElements(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("pre-commit script contains all required elements", prop.ForAll(
		func(_ int) bool {
			return checkScriptRequiredElements(generatePreCommitScript(), "mage hooks:preCommit")
		},
		gen.Int(),
	))

	properties.Property("pre-push script contains all required elements", prop.ForAll(
		func(_ int) bool {
			return checkScriptRequiredElements(generatePrePushScript(), "mage hooks:prePush")
		},
		gen.Int(),
	))

	properties.TestingRun(t)
}

// getScriptAndTarget returns the generated script and expected target for a hook type.
func getScriptAndTarget(ht hookType) (script, target string, ok bool) {
	switch ht {
	case hookPreCommit:
		return generatePreCommitScript(), "mage hooks:preCommit", true
	case hookPrePush:
		return generatePrePushScript(), "mage hooks:prePush", true
	default:
		return "", "", false
	}
}

// TestProperty_GeneratedScripts_HookTypeVariation verifies that the property
// holds across different hook types by using a generator to select between
// pre-commit and pre-push hooks.
//
// **Property 5: Generated Scripts Contain Required Elements**
// **Validates: Requirements 6.1, 6.2**
func TestProperty_GeneratedScripts_HookTypeVariation(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)
	hookTypeGen := gen.OneConstOf(hookPreCommit, hookPrePush)

	properties.Property("any hook type generates script with all required elements", prop.ForAll(
		func(ht hookType) bool {
			script, target, ok := getScriptAndTarget(ht)
			if !ok {
				return false
			}
			return checkScriptRequiredElements(script, target)
		},
		hookTypeGen,
	))

	properties.TestingRun(t)
}

// getScriptForHookType returns the generated script for a hook type.
func getScriptForHookType(ht hookType) (string, bool) {
	switch ht {
	case hookPreCommit:
		return generatePreCommitScript(), true
	case hookPrePush:
		return generatePrePushScript(), true
	default:
		return "", false
	}
}

// TestProperty_GeneratedScripts_CanBeDetectedByHasKdoSection verifies that
// generated scripts can be correctly detected by the hasKdoSection function.
//
// **Property 5: Generated Scripts Contain Required Elements**
// **Validates: Requirements 6.1, 6.2**
func TestProperty_GeneratedScripts_CanBeDetectedByHasKdoSection(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)
	hookTypeGen := gen.OneConstOf(hookPreCommit, hookPrePush)

	properties.Property("generated scripts are detected by hasKdoSection", prop.ForAll(
		func(ht hookType) bool {
			script, ok := getScriptForHookType(ht)
			return ok && hasKdoSection(script)
		},
		hookTypeGen,
	))

	properties.TestingRun(t)
}

// verifyExtractedSection checks that an extracted section contains both markers.
func verifyExtractedSection(extracted string) bool {
	return extracted != "" &&
		strings.Contains(extracted, kdoHooksStartMarker) &&
		strings.Contains(extracted, kdoHooksEndMarker)
}

// TestProperty_GeneratedScripts_CanBeExtracted verifies that generated
// scripts can be correctly extracted by the extractKdoSection function.
//
// **Property 5: Generated Scripts Contain Required Elements**
// **Validates: Requirements 6.1, 6.2**
func TestProperty_GeneratedScripts_CanBeExtracted(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)
	hookTypeGen := gen.OneConstOf(hookPreCommit, hookPrePush)

	properties.Property("generated scripts can be extracted", prop.ForAll(
		func(ht hookType) bool {
			script, ok := getScriptForHookType(ht)
			if !ok {
				return false
			}
			return verifyExtractedSection(extractKdoSection(script))
		},
		hookTypeGen,
	))

	properties.TestingRun(t)
}

// ============================================================================
// Property-Based Tests for Marker Section Handling
// ============================================================================
//
// These property tests verify the correctness of marker section extraction
// and removal functions across a wide range of inputs.
//
// **Validates: Requirements 2.1, 6.2**

// TestProperty_ExtractKdoSection_ReturnsContentBetweenMarkers verifies that
// for any string containing both KDO-HOOKS-START and KDO-HOOKS-END markers,
// the extractKdoSection function returns exactly the content between these
// markers (inclusive).
//
// **Property 6: Marker Section Extraction Correctness**
// **Validates: Requirements 2.1, 6.2**
func TestProperty_ExtractKdoSection_ReturnsContentBetweenMarkers(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100

	properties := gopter.NewProperties(parameters)

	properties.Property("extractKdoSection returns content between markers (inclusive)", prop.ForAll(
		func(before, middle, after string) bool {
			// Construct content with markers
			content := before + kdoHooksStartMarker + middle + kdoHooksEndMarker + after

			// Extract the kdo section
			result := extractKdoSection(content)

			// The result should be exactly the markers with the middle content
			expected := kdoHooksStartMarker + middle + kdoHooksEndMarker

			return result == expected
		},
		// Generate random strings for before, middle, and after sections
		// Avoid generating strings that contain the markers themselves
		genSafeString(),
		genSafeString(),
		genSafeString(),
	))

	properties.TestingRun(t)
}

// TestProperty_ExtractKdoSection_ReturnsEmptyWithoutMarkers verifies that
// extractKdoSection returns an empty string when markers are missing.
//
// **Property 6: Marker Section Extraction Correctness**
// **Validates: Requirements 2.1, 6.2**
func TestProperty_ExtractKdoSection_ReturnsEmptyWithoutMarkers(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100

	properties := gopter.NewProperties(parameters)

	properties.Property("extractKdoSection returns empty string when markers are missing", prop.ForAll(
		func(content string) bool {
			// Skip if content accidentally contains both markers
			if strings.Contains(content, kdoHooksStartMarker) &&
				strings.Contains(content, kdoHooksEndMarker) {
				return true // Skip this case
			}

			result := extractKdoSection(content)
			return result == ""
		},
		gen.AnyString(),
	))

	properties.TestingRun(t)
}

// TestProperty_RemoveKdoSection_RemovesContentBetweenMarkers verifies that
// for any string containing both KDO-HOOKS-START and KDO-HOOKS-END markers,
// the removeKdoSection function returns the string with this section removed.
//
// **Property 6: Marker Section Extraction Correctness**
// **Validates: Requirements 2.1, 6.2**
func TestProperty_RemoveKdoSection_RemovesContentBetweenMarkers(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100

	properties := gopter.NewProperties(parameters)

	properties.Property("removeKdoSection removes content between markers", prop.ForAll(
		func(before, middle, after string) bool {
			// Construct content with markers
			content := before + kdoHooksStartMarker + middle + kdoHooksEndMarker + after

			// Remove the kdo section
			result := removeKdoSection(content)

			// The result should not contain the markers
			if strings.Contains(result, kdoHooksStartMarker) {
				return false
			}
			if strings.Contains(result, kdoHooksEndMarker) {
				return false
			}

			// The result should not contain the middle content
			// (unless it was also in before or after)
			if middle != "" &&
				!strings.Contains(before, middle) &&
				!strings.Contains(after, middle) &&
				strings.Contains(result, middle) {
				return false
			}

			return true
		},
		genSafeString(),
		genSafeString(),
		genSafeString(),
	))

	properties.TestingRun(t)
}

// TestProperty_RemoveKdoSection_PreservesNonKdoContent verifies that
// removeKdoSection preserves all content outside the kdo-managed section.
//
// **Property 6: Marker Section Extraction Correctness**
// **Validates: Requirements 2.1, 6.2**
func TestProperty_RemoveKdoSection_PreservesNonKdoContent(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100

	properties := gopter.NewProperties(parameters)

	properties.Property("removeKdoSection preserves content before and after markers", prop.ForAll(
		func(before, middle, after string) bool {
			// Construct content with markers
			content := before + kdoHooksStartMarker + middle + kdoHooksEndMarker + after

			// Remove the kdo section
			result := removeKdoSection(content)

			// The before content should be preserved (at the start)
			if before != "" && !strings.HasPrefix(result, before) {
				return false
			}

			// The after content should be preserved
			// Note: removeKdoSection may consume a trailing newline after the end marker
			// so we check if after is contained rather than exact suffix match
			if after != "" {
				// Handle the case where after starts with newline which may be consumed
				afterToCheck := after
				if strings.HasPrefix(after, "\n") {
					afterToCheck = after[1:]
				}
				if afterToCheck != "" && !strings.Contains(result, afterToCheck) {
					return false
				}
			}

			return true
		},
		genSafeString(),
		genSafeString(),
		genSafeString(),
	))

	properties.TestingRun(t)
}

// TestProperty_RemoveKdoSection_ReturnsOriginalWithoutMarkers verifies that
// removeKdoSection returns the original content unchanged when markers are missing.
//
// **Property 6: Marker Section Extraction Correctness**
// **Validates: Requirements 2.1, 6.2**
func TestProperty_RemoveKdoSection_ReturnsOriginalWithoutMarkers(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100

	properties := gopter.NewProperties(parameters)

	properties.Property("removeKdoSection returns original content when markers are missing", prop.ForAll(
		func(content string) bool {
			// Skip if content accidentally contains both markers
			if strings.Contains(content, kdoHooksStartMarker) &&
				strings.Contains(content, kdoHooksEndMarker) {
				return true // Skip this case
			}

			result := removeKdoSection(content)
			return result == content
		},
		gen.AnyString(),
	))

	properties.TestingRun(t)
}

// TestProperty_ExtractAndRemove_AreComplementary verifies that extractKdoSection
// and removeKdoSection are complementary operations - the extracted section plus
// the removed result should account for all original content.
//
// **Property 6: Marker Section Extraction Correctness**
// **Validates: Requirements 2.1, 6.2**
func TestProperty_ExtractAndRemove_AreComplementary(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100

	properties := gopter.NewProperties(parameters)

	properties.Property("extract and remove are complementary operations", prop.ForAll(
		func(before, middle, after string) bool {
			// Construct content with markers
			content := before + kdoHooksStartMarker + middle + kdoHooksEndMarker + after

			// Extract and remove
			extracted := extractKdoSection(content)
			removed := removeKdoSection(content)

			// The extracted section should be the markers with middle content
			expectedExtracted := kdoHooksStartMarker + middle + kdoHooksEndMarker
			if extracted != expectedExtracted {
				return false
			}

			// The removed result should not contain the extracted section
			if strings.Contains(removed, extracted) {
				return false
			}

			// The length of removed + extracted should be close to original
			// (accounting for possible newline handling)
			originalLen := len(content)
			combinedLen := len(removed) + len(extracted)

			// Allow for up to 2 characters difference due to newline handling
			diff := originalLen - combinedLen
			if diff < 0 {
				diff = -diff
			}
			if diff > 2 {
				return false
			}

			return true
		},
		genSafeString(),
		genSafeString(),
		genSafeString(),
	))

	properties.TestingRun(t)
}

// TestProperty_HasKdoSection_ConsistentWithExtract verifies that hasKdoSection
// returns true if and only if extractKdoSection returns a non-empty string.
//
// **Property 6: Marker Section Extraction Correctness**
// **Validates: Requirements 2.1, 6.2**
func TestProperty_HasKdoSection_ConsistentWithExtract(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100

	properties := gopter.NewProperties(parameters)

	properties.Property("hasKdoSection is consistent with extractKdoSection", prop.ForAll(
		func(before, middle, after string) bool {
			// Construct content with markers
			content := before + kdoHooksStartMarker + middle + kdoHooksEndMarker + after

			hasSection := hasKdoSection(content)
			extracted := extractKdoSection(content)

			// If hasKdoSection returns true, extractKdoSection should return non-empty
			if hasSection && extracted == "" {
				return false
			}

			// If extractKdoSection returns non-empty, hasKdoSection should return true
			if extracted != "" && !hasSection {
				return false
			}

			return true
		},
		genSafeString(),
		genSafeString(),
		genSafeString(),
	))

	properties.TestingRun(t)
}

// TestProperty_ExtractKdoSection_HandlesEndBeforeStart verifies that
// extractKdoSection returns empty when end marker appears before start marker.
//
// **Property 6: Marker Section Extraction Correctness**
// **Validates: Requirements 2.1, 6.2**
func TestProperty_ExtractKdoSection_HandlesEndBeforeStart(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100

	properties := gopter.NewProperties(parameters)

	properties.Property("extractKdoSection returns empty when end marker before start", prop.ForAll(
		func(before, middle, after string) bool {
			// Construct content with markers in wrong order
			content := before + kdoHooksEndMarker + middle + kdoHooksStartMarker + after

			result := extractKdoSection(content)

			// Should return empty string for invalid marker order
			return result == ""
		},
		genSafeString(),
		genSafeString(),
		genSafeString(),
	))

	properties.TestingRun(t)
}

// TestProperty_RemoveKdoSection_HandlesEndBeforeStart verifies that
// removeKdoSection returns original content when end marker appears before start marker.
//
// **Property 6: Marker Section Extraction Correctness**
// **Validates: Requirements 2.1, 6.2**
func TestProperty_RemoveKdoSection_HandlesEndBeforeStart(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100

	properties := gopter.NewProperties(parameters)

	properties.Property("removeKdoSection returns original when end marker before start", prop.ForAll(
		func(before, middle, after string) bool {
			// Construct content with markers in wrong order
			content := before + kdoHooksEndMarker + middle + kdoHooksStartMarker + after

			result := removeKdoSection(content)

			// Should return original content for invalid marker order
			return result == content
		},
		genSafeString(),
		genSafeString(),
		genSafeString(),
	))

	properties.TestingRun(t)
}

// ============================================================================
// Custom Generators
// ============================================================================

// genSafeString generates random strings that do not contain the kdo markers.
// This ensures we can construct test cases with predictable marker positions.
func genSafeString() gopter.Gen {
	return gen.AnyString().Map(func(s string) string {
		// Remove any occurrences of the markers from the generated string
		s = strings.ReplaceAll(s, kdoHooksStartMarker, "")
		s = strings.ReplaceAll(s, kdoHooksEndMarker, "")
		// Also remove partial markers that could combine with other parts
		s = strings.ReplaceAll(s, "KDO-HOOKS-START", "")
		s = strings.ReplaceAll(s, "KDO-HOOKS-END", "")
		return s
	})
}

// genExistingHookContent generates random hook content that simulates existing
// hooks (like Git LFS or custom scripts) without kdo markers.
// The generated content always starts with a shebang line to be valid.
func genExistingHookContent() gopter.Gen {
	return gen.AnyString().Map(func(s string) string {
		// Remove any occurrences of the markers from the generated string
		s = strings.ReplaceAll(s, kdoHooksStartMarker, "")
		s = strings.ReplaceAll(s, kdoHooksEndMarker, "")
		s = strings.ReplaceAll(s, "KDO-HOOKS-START", "")
		s = strings.ReplaceAll(s, "KDO-HOOKS-END", "")

		// Ensure the content is a valid hook script with shebang
		if s == "" {
			return "#!/bin/sh\necho 'existing hook'\n"
		}

		// Prefix with shebang if not present
		if !strings.HasPrefix(s, "#!") {
			s = "#!/bin/sh\n" + s
		}

		// Ensure trailing newline
		if !strings.HasSuffix(s, "\n") {
			s += "\n"
		}

		return s
	})
}

// ============================================================================
// Property-Based Tests for Content Preservation on Installation
// ============================================================================
//
// These property tests verify that existing hook content is preserved when
// installing kdo-managed hooks. This ensures compatibility with other tools
// like Git LFS or custom scripts.
//
// **Property 2: Content Preservation on Installation**
// **Validates: Requirements 1.3, 4.6**

// TestProperty_ContentPreservation_OriginalContentPresent verifies that for any
// existing hook content that does NOT contain kdo markers, after installation,
// the original content is still present in the hook file.
//
// **Property 2: Content Preservation on Installation**
// **Validates: Requirements 1.3, 4.6**
func TestProperty_ContentPreservation_OriginalContentPresent(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100

	properties := gopter.NewProperties(parameters)

	properties.Property("original content is preserved after installation", prop.ForAll(
		func(existingContent string) bool {
			// Create a temporary directory for this test iteration
			baseDir, err := os.MkdirTemp("", "hooks-preserve-")
			if err != nil {
				return false
			}
			defer os.RemoveAll(baseDir)

			// Create the hooks directory structure
			hooksDir := filepath.Join(baseDir, ".git", "hooks")
			if err := os.MkdirAll(hooksDir, 0o755); err != nil {
				return false
			}

			// Write existing content to pre-commit hook
			preCommitPath := filepath.Join(hooksDir, "pre-commit")
			if err := os.WriteFile(preCommitPath, []byte(existingContent), 0o755); err != nil {
				return false
			}

			// Install hooks
			if err := installHooksInDir(hooksDir); err != nil {
				return false
			}

			// Read the resulting hook content
			resultContent, err := os.ReadFile(preCommitPath)
			if err != nil {
				return false
			}

			// Verify the original content is still present
			// The original content should be contained in the result
			return strings.Contains(string(resultContent), existingContent)
		},
		genExistingHookContent(),
	))

	properties.TestingRun(t)
}

// TestProperty_ContentPreservation_KdoSectionAppended verifies that for any
// existing hook content that does NOT contain kdo markers, after installation,
// the kdo section is appended (not replacing existing content).
//
// **Property 2: Content Preservation on Installation**
// **Validates: Requirements 1.3, 4.6**
func TestProperty_ContentPreservation_KdoSectionAppended(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100

	properties := gopter.NewProperties(parameters)

	properties.Property("kdo section is appended after installation", prop.ForAll(
		func(existingContent string) bool {
			// Create a temporary directory for this test iteration
			baseDir, err := os.MkdirTemp("", "hooks-append-")
			if err != nil {
				return false
			}
			defer os.RemoveAll(baseDir)

			// Create the hooks directory structure
			hooksDir := filepath.Join(baseDir, ".git", "hooks")
			if err := os.MkdirAll(hooksDir, 0o755); err != nil {
				return false
			}

			// Write existing content to pre-commit hook
			preCommitPath := filepath.Join(hooksDir, "pre-commit")
			if err := os.WriteFile(preCommitPath, []byte(existingContent), 0o755); err != nil {
				return false
			}

			// Install hooks
			if err := installHooksInDir(hooksDir); err != nil {
				return false
			}

			// Read the resulting hook content
			resultContent, err := os.ReadFile(preCommitPath)
			if err != nil {
				return false
			}

			// Verify the kdo section is present
			if !hasKdoSection(string(resultContent)) {
				return false
			}

			// Verify the result contains both original content and kdo section
			// The result should be longer than just the original content
			return len(resultContent) > len(existingContent)
		},
		genExistingHookContent(),
	))

	properties.TestingRun(t)
}

// TestProperty_ContentPreservation_OriginalBeforeKdo verifies that for any
// existing hook content that does NOT contain kdo markers, after installation,
// the original content appears before the kdo section.
//
// **Property 2: Content Preservation on Installation**
// **Validates: Requirements 1.3, 4.6**
func TestProperty_ContentPreservation_OriginalBeforeKdo(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100

	properties := gopter.NewProperties(parameters)

	properties.Property("original content appears before kdo section", prop.ForAll(
		func(existingContent string) bool {
			// Create a temporary directory for this test iteration
			baseDir, err := os.MkdirTemp("", "hooks-order-")
			if err != nil {
				return false
			}
			defer os.RemoveAll(baseDir)

			// Create the hooks directory structure
			hooksDir := filepath.Join(baseDir, ".git", "hooks")
			if err := os.MkdirAll(hooksDir, 0o755); err != nil {
				return false
			}

			// Write existing content to pre-commit hook
			preCommitPath := filepath.Join(hooksDir, "pre-commit")
			if err := os.WriteFile(preCommitPath, []byte(existingContent), 0o755); err != nil {
				return false
			}

			// Install hooks
			if err := installHooksInDir(hooksDir); err != nil {
				return false
			}

			// Read the resulting hook content
			resultContent, err := os.ReadFile(preCommitPath)
			if err != nil {
				return false
			}

			resultStr := string(resultContent)

			// Find the position of the original content (should be at the start)
			originalIdx := strings.Index(resultStr, existingContent)
			if originalIdx == -1 {
				return false
			}

			// Find the position of the kdo section start marker
			kdoStartIdx := strings.Index(resultStr, kdoHooksStartMarker)
			if kdoStartIdx == -1 {
				return false
			}

			// The original content should appear before the kdo section
			return originalIdx < kdoStartIdx
		},
		genExistingHookContent(),
	))

	properties.TestingRun(t)
}

// TestProperty_ContentPreservation_BothHookTypes verifies that content
// preservation works for both pre-commit and pre-push hooks.
//
// **Property 2: Content Preservation on Installation**
// **Validates: Requirements 1.3, 4.6**
func TestProperty_ContentPreservation_BothHookTypes(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100

	properties := gopter.NewProperties(parameters)

	hookTypeGen := gen.OneConstOf(hookPreCommit, hookPrePush)

	properties.Property("content preservation works for any hook type", prop.ForAll(
		func(ht hookType, existingContent string) bool {
			// Create a temporary directory for this test iteration
			baseDir, err := os.MkdirTemp("", "hooks-both-")
			if err != nil {
				return false
			}
			defer os.RemoveAll(baseDir)

			// Create the hooks directory structure
			hooksDir := filepath.Join(baseDir, ".git", "hooks")
			if err := os.MkdirAll(hooksDir, 0o755); err != nil {
				return false
			}

			// Write existing content to the specified hook type
			hookPath := filepath.Join(hooksDir, string(ht))
			if err := os.WriteFile(hookPath, []byte(existingContent), 0o755); err != nil {
				return false
			}

			// Install hooks
			if err := installHooksInDir(hooksDir); err != nil {
				return false
			}

			// Read the resulting hook content
			resultContent, err := os.ReadFile(hookPath)
			if err != nil {
				return false
			}

			resultStr := string(resultContent)

			// Verify all three properties:
			// 1. Original content is present
			if !strings.Contains(resultStr, existingContent) {
				return false
			}

			// 2. Kdo section is present
			if !hasKdoSection(resultStr) {
				return false
			}

			// 3. Original content appears before kdo section
			originalIdx := strings.Index(resultStr, existingContent)
			kdoStartIdx := strings.Index(resultStr, kdoHooksStartMarker)
			if originalIdx >= kdoStartIdx {
				return false
			}

			return true
		},
		hookTypeGen,
		genExistingHookContent(),
	))

	properties.TestingRun(t)
}

// TestProperty_ContentPreservation_GitLFSSimulation verifies that content
// preservation works with Git LFS-like hook content.
//
// **Property 2: Content Preservation on Installation**
// **Validates: Requirements 1.3, 4.6**
func TestProperty_ContentPreservation_GitLFSSimulation(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100

	properties := gopter.NewProperties(parameters)

	// Generator for Git LFS-like content
	gitLFSGen := gen.OneConstOf(
		"#!/bin/sh\ncommand -v git-lfs >/dev/null 2>&1 || { echo >&2 \"Git LFS not installed.\"; exit 1; }\ngit lfs pre-push \"$@\"\n",
		"#!/bin/sh\ngit lfs pre-push \"$@\"\n",
		"#!/bin/bash\n# Git LFS hook\ngit lfs pre-push \"$@\"\nexit $?\n",
	)

	properties.Property("Git LFS-like content is preserved", prop.ForAll(
		func(lfsContent string) bool {
			// Create a temporary directory for this test iteration
			baseDir, err := os.MkdirTemp("", "hooks-lfs-")
			if err != nil {
				return false
			}
			defer os.RemoveAll(baseDir)

			// Create the hooks directory structure
			hooksDir := filepath.Join(baseDir, ".git", "hooks")
			if err := os.MkdirAll(hooksDir, 0o755); err != nil {
				return false
			}

			// Write Git LFS content to pre-push hook
			prePushPath := filepath.Join(hooksDir, "pre-push")
			if err := os.WriteFile(prePushPath, []byte(lfsContent), 0o755); err != nil {
				return false
			}

			// Install hooks
			if err := installHooksInDir(hooksDir); err != nil {
				return false
			}

			// Read the resulting hook content
			resultContent, err := os.ReadFile(prePushPath)
			if err != nil {
				return false
			}

			resultStr := string(resultContent)

			// Verify Git LFS content is preserved
			if !strings.Contains(resultStr, "git lfs") || !strings.Contains(resultStr, "git-lfs") {
				// At least one of the LFS references should be present
				if !strings.Contains(resultStr, "git lfs") && !strings.Contains(resultStr, "git-lfs") {
					return false
				}
			}

			// Verify kdo section is also present
			if !hasKdoSection(resultStr) {
				return false
			}

			return true
		},
		gitLFSGen,
	))

	properties.TestingRun(t)
}

// TestProperty_ContentPreservation_RandomShellScripts verifies that content
// preservation works with various random shell script patterns.
//
// **Property 2: Content Preservation on Installation**
// **Validates: Requirements 1.3, 4.6**
func TestProperty_ContentPreservation_RandomShellScripts(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100

	properties := gopter.NewProperties(parameters)

	// Generator for random shell script content
	shellScriptGen := gen.AnyString().Map(func(s string) string {
		// Remove kdo markers
		s = strings.ReplaceAll(s, kdoHooksStartMarker, "")
		s = strings.ReplaceAll(s, kdoHooksEndMarker, "")
		s = strings.ReplaceAll(s, "KDO-HOOKS-START", "")
		s = strings.ReplaceAll(s, "KDO-HOOKS-END", "")

		// Create a valid shell script
		script := "#!/bin/sh\n"
		script += "# Custom hook script\n"
		if s != "" {
			// Add the random content as a comment to avoid syntax errors
			script += "# " + strings.ReplaceAll(s, "\n", "\n# ") + "\n"
		}
		script += "echo 'Running custom hook'\n"
		script += "exit 0\n"
		return script
	})

	properties.Property("random shell scripts are preserved", prop.ForAll(
		func(scriptContent string) bool {
			// Create a temporary directory for this test iteration
			baseDir, err := os.MkdirTemp("", "hooks-script-")
			if err != nil {
				return false
			}
			defer os.RemoveAll(baseDir)

			// Create the hooks directory structure
			hooksDir := filepath.Join(baseDir, ".git", "hooks")
			if err := os.MkdirAll(hooksDir, 0o755); err != nil {
				return false
			}

			// Write script content to pre-commit hook
			preCommitPath := filepath.Join(hooksDir, "pre-commit")
			if err := os.WriteFile(preCommitPath, []byte(scriptContent), 0o755); err != nil {
				return false
			}

			// Install hooks
			if err := installHooksInDir(hooksDir); err != nil {
				return false
			}

			// Read the resulting hook content
			resultContent, err := os.ReadFile(preCommitPath)
			if err != nil {
				return false
			}

			resultStr := string(resultContent)

			// Verify the script content is preserved
			if !strings.Contains(resultStr, scriptContent) {
				return false
			}

			// Verify kdo section is present
			if !hasKdoSection(resultStr) {
				return false
			}

			// Verify original content appears before kdo section
			originalIdx := strings.Index(resultStr, scriptContent)
			kdoStartIdx := strings.Index(resultStr, kdoHooksStartMarker)
			return originalIdx < kdoStartIdx
		},
		shellScriptGen,
	))

	properties.TestingRun(t)
}

// ============================================================================
// Property-Based Tests for Content Preservation on Uninstallation
// ============================================================================
//
// These property tests verify that non-kdo content is preserved when
// uninstalling kdo-managed hooks. This ensures compatibility with other tools
// like Git LFS or custom scripts.
//
// **Property 3: Content Preservation on Uninstallation**
// **Validates: Requirements 2.1, 2.2**

// TestProperty_UninstallPreservation_NonKdoContentPresent verifies that for any
// hook file containing both kdo-managed sections AND non-kdo content, after
// uninstallation, the non-kdo content is still present in the hook file.
//
// **Property 3: Content Preservation on Uninstallation**
// **Validates: Requirements 2.1, 2.2**
func TestProperty_UninstallPreservation_NonKdoContentPresent(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100

	properties := gopter.NewProperties(parameters)

	properties.Property("non-kdo content is preserved after uninstallation", prop.ForAll(
		func(existingContent string) bool {
			// Create a temporary directory for this test iteration
			baseDir, err := os.MkdirTemp("", "hooks-uninstall-preserve-")
			if err != nil {
				return false
			}
			defer os.RemoveAll(baseDir)

			// Create the hooks directory structure
			hooksDir := filepath.Join(baseDir, ".git", "hooks")
			if err := os.MkdirAll(hooksDir, 0o755); err != nil {
				return false
			}

			// Write existing content to pre-commit hook
			preCommitPath := filepath.Join(hooksDir, "pre-commit")
			if err := os.WriteFile(preCommitPath, []byte(existingContent), 0o755); err != nil {
				return false
			}

			// Install hooks (this adds the kdo section)
			if err := installHooksInDir(hooksDir); err != nil {
				return false
			}

			// Verify kdo section was added
			afterInstall, err := os.ReadFile(preCommitPath)
			if err != nil {
				return false
			}
			if !hasKdoSection(string(afterInstall)) {
				return false
			}

			// Uninstall hooks (this should remove only the kdo section)
			if err := uninstallHooksInDir(hooksDir); err != nil {
				return false
			}

			// Read the resulting hook content
			resultContent, err := os.ReadFile(preCommitPath)
			if err != nil {
				return false
			}

			// Verify the original non-kdo content is still present
			return strings.Contains(string(resultContent), existingContent)
		},
		genExistingHookContent(),
	))

	properties.TestingRun(t)
}

// TestProperty_UninstallPreservation_KdoSectionRemoved verifies that for any
// hook file containing both kdo-managed sections AND non-kdo content, after
// uninstallation, the kdo section (between markers) is removed.
//
// **Property 3: Content Preservation on Uninstallation**
// **Validates: Requirements 2.1, 2.2**
func TestProperty_UninstallPreservation_KdoSectionRemoved(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100

	properties := gopter.NewProperties(parameters)

	properties.Property("kdo section is removed after uninstallation", prop.ForAll(
		func(existingContent string) bool {
			// Create a temporary directory for this test iteration
			baseDir, err := os.MkdirTemp("", "hooks-uninstall-remove-")
			if err != nil {
				return false
			}
			defer os.RemoveAll(baseDir)

			// Create the hooks directory structure
			hooksDir := filepath.Join(baseDir, ".git", "hooks")
			if err := os.MkdirAll(hooksDir, 0o755); err != nil {
				return false
			}

			// Write existing content to pre-commit hook
			preCommitPath := filepath.Join(hooksDir, "pre-commit")
			if err := os.WriteFile(preCommitPath, []byte(existingContent), 0o755); err != nil {
				return false
			}

			// Install hooks (this adds the kdo section)
			if err := installHooksInDir(hooksDir); err != nil {
				return false
			}

			// Verify kdo section was added
			afterInstall, err := os.ReadFile(preCommitPath)
			if err != nil {
				return false
			}
			if !hasKdoSection(string(afterInstall)) {
				return false
			}

			// Uninstall hooks (this should remove only the kdo section)
			if err := uninstallHooksInDir(hooksDir); err != nil {
				return false
			}

			// Read the resulting hook content
			resultContent, err := os.ReadFile(preCommitPath)
			if err != nil {
				return false
			}

			// Verify the kdo section is removed (no markers present)
			resultStr := string(resultContent)
			return !strings.Contains(resultStr, kdoHooksStartMarker) &&
				!strings.Contains(resultStr, kdoHooksEndMarker)
		},
		genExistingHookContent(),
	))

	properties.TestingRun(t)
}

// TestProperty_UninstallPreservation_FileStillExists verifies that for any
// hook file containing both kdo-managed sections AND non-kdo content, after
// uninstallation, the file still exists (not deleted).
//
// **Property 3: Content Preservation on Uninstallation**
// **Validates: Requirements 2.1, 2.2**
func TestProperty_UninstallPreservation_FileStillExists(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100

	properties := gopter.NewProperties(parameters)

	properties.Property("hook file still exists after uninstallation when non-kdo content remains", prop.ForAll(
		func(existingContent string) bool {
			// Create a temporary directory for this test iteration
			baseDir, err := os.MkdirTemp("", "hooks-uninstall-exists-")
			if err != nil {
				return false
			}
			defer os.RemoveAll(baseDir)

			// Create the hooks directory structure
			hooksDir := filepath.Join(baseDir, ".git", "hooks")
			if err := os.MkdirAll(hooksDir, 0o755); err != nil {
				return false
			}

			// Write existing content to pre-commit hook
			preCommitPath := filepath.Join(hooksDir, "pre-commit")
			if err := os.WriteFile(preCommitPath, []byte(existingContent), 0o755); err != nil {
				return false
			}

			// Install hooks (this adds the kdo section)
			if err := installHooksInDir(hooksDir); err != nil {
				return false
			}

			// Uninstall hooks (this should remove only the kdo section)
			if err := uninstallHooksInDir(hooksDir); err != nil {
				return false
			}

			// Verify the file still exists
			_, err = os.Stat(preCommitPath)
			return err == nil
		},
		genExistingHookContent(),
	))

	properties.TestingRun(t)
}

// TestProperty_UninstallPreservation_BothHookTypes verifies that content
// preservation on uninstallation works for both pre-commit and pre-push hooks.
//
// **Property 3: Content Preservation on Uninstallation**
// **Validates: Requirements 2.1, 2.2**
func TestProperty_UninstallPreservation_BothHookTypes(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100

	properties := gopter.NewProperties(parameters)

	hookTypeGen := gen.OneConstOf(hookPreCommit, hookPrePush)

	properties.Property("content preservation on uninstall works for any hook type", prop.ForAll(
		func(ht hookType, existingContent string) bool {
			// Create a temporary directory for this test iteration
			baseDir, err := os.MkdirTemp("", "hooks-uninstall-both-")
			if err != nil {
				return false
			}
			defer os.RemoveAll(baseDir)

			// Create the hooks directory structure
			hooksDir := filepath.Join(baseDir, ".git", "hooks")
			if err := os.MkdirAll(hooksDir, 0o755); err != nil {
				return false
			}

			// Write existing content to the specified hook type
			hookPath := filepath.Join(hooksDir, string(ht))
			if err := os.WriteFile(hookPath, []byte(existingContent), 0o755); err != nil {
				return false
			}

			// Install hooks (this adds the kdo section)
			if err := installHooksInDir(hooksDir); err != nil {
				return false
			}

			// Verify kdo section was added
			afterInstall, err := os.ReadFile(hookPath)
			if err != nil {
				return false
			}
			if !hasKdoSection(string(afterInstall)) {
				return false
			}

			// Uninstall hooks (this should remove only the kdo section)
			if err := uninstallHooksInDir(hooksDir); err != nil {
				return false
			}

			// Read the resulting hook content
			resultContent, err := os.ReadFile(hookPath)
			if err != nil {
				return false
			}

			resultStr := string(resultContent)

			// Verify all three properties:
			// 1. Original content is present
			if !strings.Contains(resultStr, existingContent) {
				return false
			}

			// 2. Kdo section is removed
			if strings.Contains(resultStr, kdoHooksStartMarker) ||
				strings.Contains(resultStr, kdoHooksEndMarker) {
				return false
			}

			// 3. File still exists (already verified by successful read)
			return true
		},
		hookTypeGen,
		genExistingHookContent(),
	))

	properties.TestingRun(t)
}

// TestProperty_UninstallPreservation_GitLFSSimulation verifies that content
// preservation on uninstallation works with Git LFS-like hook content.
//
// **Property 3: Content Preservation on Uninstallation**
// **Validates: Requirements 2.1, 2.2**
func TestProperty_UninstallPreservation_GitLFSSimulation(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100

	properties := gopter.NewProperties(parameters)

	// Generator for Git LFS-like content
	gitLFSGen := gen.OneConstOf(
		"#!/bin/sh\ncommand -v git-lfs >/dev/null 2>&1 || { echo >&2 \"Git LFS not installed.\"; exit 1; }\ngit lfs pre-push \"$@\"\n",
		"#!/bin/sh\ngit lfs pre-push \"$@\"\n",
		"#!/bin/bash\n# Git LFS hook\ngit lfs pre-push \"$@\"\nexit $?\n",
	)

	properties.Property("Git LFS-like content is preserved after uninstallation", prop.ForAll(
		func(lfsContent string) bool {
			// Create a temporary directory for this test iteration
			baseDir, err := os.MkdirTemp("", "hooks-uninstall-lfs-")
			if err != nil {
				return false
			}
			defer os.RemoveAll(baseDir)

			// Create the hooks directory structure
			hooksDir := filepath.Join(baseDir, ".git", "hooks")
			if err := os.MkdirAll(hooksDir, 0o755); err != nil {
				return false
			}

			// Write Git LFS content to pre-push hook
			prePushPath := filepath.Join(hooksDir, "pre-push")
			if err := os.WriteFile(prePushPath, []byte(lfsContent), 0o755); err != nil {
				return false
			}

			// Install hooks (this adds the kdo section)
			if err := installHooksInDir(hooksDir); err != nil {
				return false
			}

			// Verify kdo section was added
			afterInstall, err := os.ReadFile(prePushPath)
			if err != nil {
				return false
			}
			if !hasKdoSection(string(afterInstall)) {
				return false
			}

			// Uninstall hooks (this should remove only the kdo section)
			if err := uninstallHooksInDir(hooksDir); err != nil {
				return false
			}

			// Read the resulting hook content
			resultContent, err := os.ReadFile(prePushPath)
			if err != nil {
				return false
			}

			resultStr := string(resultContent)

			// Verify Git LFS content is preserved
			if !strings.Contains(resultStr, "git lfs") && !strings.Contains(resultStr, "git-lfs") {
				return false
			}

			// Verify kdo section is removed
			if strings.Contains(resultStr, kdoHooksStartMarker) ||
				strings.Contains(resultStr, kdoHooksEndMarker) {
				return false
			}

			// Verify file still exists (already verified by successful read)
			return true
		},
		gitLFSGen,
	))

	properties.TestingRun(t)
}

// TestProperty_UninstallPreservation_RandomShellScripts verifies that content
// preservation on uninstallation works with various random shell script patterns.
//
// **Property 3: Content Preservation on Uninstallation**
// **Validates: Requirements 2.1, 2.2**
func TestProperty_UninstallPreservation_RandomShellScripts(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100

	properties := gopter.NewProperties(parameters)

	// Generator for random shell script content
	shellScriptGen := gen.AnyString().Map(func(s string) string {
		// Remove kdo markers
		s = strings.ReplaceAll(s, kdoHooksStartMarker, "")
		s = strings.ReplaceAll(s, kdoHooksEndMarker, "")
		s = strings.ReplaceAll(s, "KDO-HOOKS-START", "")
		s = strings.ReplaceAll(s, "KDO-HOOKS-END", "")

		// Create a valid shell script
		script := "#!/bin/sh\n"
		script += "# Custom hook script\n"
		if s != "" {
			// Add the random content as a comment to avoid syntax errors
			script += "# " + strings.ReplaceAll(s, "\n", "\n# ") + "\n"
		}
		script += "echo 'Running custom hook'\n"
		script += "exit 0\n"
		return script
	})

	properties.Property("random shell scripts are preserved after uninstallation", prop.ForAll(
		func(scriptContent string) bool {
			// Create a temporary directory for this test iteration
			baseDir, err := os.MkdirTemp("", "hooks-uninstall-script-")
			if err != nil {
				return false
			}
			defer os.RemoveAll(baseDir)

			// Create the hooks directory structure
			hooksDir := filepath.Join(baseDir, ".git", "hooks")
			if err := os.MkdirAll(hooksDir, 0o755); err != nil {
				return false
			}

			// Write script content to pre-commit hook
			preCommitPath := filepath.Join(hooksDir, "pre-commit")
			if err := os.WriteFile(preCommitPath, []byte(scriptContent), 0o755); err != nil {
				return false
			}

			// Install hooks (this adds the kdo section)
			if err := installHooksInDir(hooksDir); err != nil {
				return false
			}

			// Verify kdo section was added
			afterInstall, err := os.ReadFile(preCommitPath)
			if err != nil {
				return false
			}
			if !hasKdoSection(string(afterInstall)) {
				return false
			}

			// Uninstall hooks (this should remove only the kdo section)
			if err := uninstallHooksInDir(hooksDir); err != nil {
				return false
			}

			// Read the resulting hook content
			resultContent, err := os.ReadFile(preCommitPath)
			if err != nil {
				return false
			}

			resultStr := string(resultContent)

			// Verify the script content is preserved
			if !strings.Contains(resultStr, scriptContent) {
				return false
			}

			// Verify kdo section is removed
			if strings.Contains(resultStr, kdoHooksStartMarker) ||
				strings.Contains(resultStr, kdoHooksEndMarker) {
				return false
			}

			return true
		},
		shellScriptGen,
	))

	properties.TestingRun(t)
}

// TestProperty_UninstallPreservation_DirectConstruction verifies content
// preservation using directly constructed hook content with kdo section,
// without going through the install process.
//
// **Property 3: Content Preservation on Uninstallation**
// **Validates: Requirements 2.1, 2.2**
func TestProperty_UninstallPreservation_DirectConstruction(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100

	properties := gopter.NewProperties(parameters)

	properties.Property("directly constructed mixed content preserves non-kdo parts", prop.ForAll(
		func(before, after string) bool {
			// Create a temporary directory for this test iteration
			baseDir, err := os.MkdirTemp("", "hooks-uninstall-direct-")
			if err != nil {
				return false
			}
			defer os.RemoveAll(baseDir)

			// Create the hooks directory structure
			hooksDir := filepath.Join(baseDir, ".git", "hooks")
			if err := os.MkdirAll(hooksDir, 0o755); err != nil {
				return false
			}

			// Construct hook content with kdo section directly
			kdoSection := generatePreCommitScript()
			kdoSectionOnly := extractKdoSection(kdoSection)

			// Ensure before has a shebang and some meaningful content
			// This ensures we always have non-kdo content to preserve
			if !strings.HasPrefix(before, "#!") {
				before = "#!/bin/sh\n" + before
			}
			// Add a meaningful command to ensure non-empty content
			if strings.TrimSpace(before) == "#!/bin/sh" {
				before = "#!/bin/sh\necho 'existing hook'\n"
			}
			if !strings.HasSuffix(before, "\n") {
				before += "\n"
			}

			// Construct the full content: before + kdo section + after
			fullContent := before + "\n" + kdoSectionOnly + "\n" + after

			// Write the constructed content to pre-commit hook
			preCommitPath := filepath.Join(hooksDir, "pre-commit")
			if err := os.WriteFile(preCommitPath, []byte(fullContent), 0o755); err != nil {
				return false
			}

			// Verify kdo section is present
			if !hasKdoSection(fullContent) {
				return false
			}

			// Uninstall hooks (this should remove only the kdo section)
			if err := uninstallHooksInDir(hooksDir); err != nil {
				return false
			}

			// Read the resulting hook content
			resultContent, err := os.ReadFile(preCommitPath)
			if err != nil {
				return false
			}

			resultStr := string(resultContent)

			// Verify the before content is preserved (check for key parts)
			// The shebang should always be present
			if !strings.Contains(resultStr, "#!/bin/sh") {
				return false
			}

			// Verify the after content is preserved (if non-empty)
			if strings.TrimSpace(after) != "" && !strings.Contains(resultStr, strings.TrimSpace(after)) {
				return false
			}

			// Verify kdo section is removed
			if strings.Contains(resultStr, kdoHooksStartMarker) ||
				strings.Contains(resultStr, kdoHooksEndMarker) {
				return false
			}

			return true
		},
		genSafeString(),
		genSafeString(),
	))

	properties.TestingRun(t)
}

// ============================================================================
// Property-Based Tests for Install-Uninstall Round Trip
// ============================================================================
//
// These property tests verify that the install-uninstall round trip preserves
// the original hook content - executing install followed by uninstall returns
// the hook file to a state equivalent to the original (with only whitespace
// differences allowed due to newline normalization during install/uninstall).
//
// **Property 4: Install-Uninstall Round Trip**
// **Validates: Requirements 1.3, 2.1, 2.2**

// normalizeWhitespace normalizes whitespace in hook content for comparison.
// This accounts for the fact that install/uninstall may add/remove newlines
// at section boundaries, but the semantic content should be preserved.
func normalizeWhitespace(s string) string {
	// Trim leading/trailing whitespace
	s = strings.TrimSpace(s)
	// Normalize multiple consecutive newlines to single newlines
	for strings.Contains(s, "\n\n\n") {
		s = strings.ReplaceAll(s, "\n\n\n", "\n\n")
	}
	return s
}

// TestProperty_RoundTrip_ReturnsToOriginalContent verifies that for any
// existing hook content that does NOT contain kdo markers, after install
// followed by uninstall, the hook file contains the original content
// (with only whitespace normalization differences allowed).
//
// **Property 4: Install-Uninstall Round Trip**
// **Validates: Requirements 1.3, 2.1, 2.2**
func TestProperty_RoundTrip_ReturnsToOriginalContent(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100

	properties := gopter.NewProperties(parameters)

	properties.Property("install then uninstall returns to original content", prop.ForAll(
		func(existingContent string) bool {
			// Create a temporary directory for this test iteration
			baseDir, err := os.MkdirTemp("", "hooks-roundtrip-")
			if err != nil {
				return false
			}
			defer os.RemoveAll(baseDir)

			// Create the hooks directory structure
			hooksDir := filepath.Join(baseDir, ".git", "hooks")
			if err := os.MkdirAll(hooksDir, 0o755); err != nil {
				return false
			}

			// Write existing content to pre-commit hook
			preCommitPath := filepath.Join(hooksDir, "pre-commit")
			if err := os.WriteFile(preCommitPath, []byte(existingContent), 0o755); err != nil {
				return false
			}

			// Install hooks (this adds the kdo section)
			if err := installHooksInDir(hooksDir); err != nil {
				return false
			}

			// Verify kdo section was added
			afterInstall, err := os.ReadFile(preCommitPath)
			if err != nil {
				return false
			}
			if !hasKdoSection(string(afterInstall)) {
				return false
			}

			// Uninstall hooks (this should remove only the kdo section)
			if err := uninstallHooksInDir(hooksDir); err != nil {
				return false
			}

			// Read the resulting hook content
			resultContent, err := os.ReadFile(preCommitPath)
			if err != nil {
				return false
			}

			// The result should be equivalent to the original content
			// (allowing for whitespace normalization at section boundaries)
			return normalizeWhitespace(string(resultContent)) == normalizeWhitespace(existingContent)
		},
		genExistingHookContent(),
	))

	properties.TestingRun(t)
}

// TestProperty_RoundTrip_BothHookTypes verifies that the round trip property
// holds for both pre-commit and pre-push hooks.
//
// **Property 4: Install-Uninstall Round Trip**
// **Validates: Requirements 1.3, 2.1, 2.2**
func TestProperty_RoundTrip_BothHookTypes(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100

	properties := gopter.NewProperties(parameters)

	hookTypeGen := gen.OneConstOf(hookPreCommit, hookPrePush)

	properties.Property("round trip works for any hook type", prop.ForAll(
		func(ht hookType, existingContent string) bool {
			// Create a temporary directory for this test iteration
			baseDir, err := os.MkdirTemp("", "hooks-roundtrip-both-")
			if err != nil {
				return false
			}
			defer os.RemoveAll(baseDir)

			// Create the hooks directory structure
			hooksDir := filepath.Join(baseDir, ".git", "hooks")
			if err := os.MkdirAll(hooksDir, 0o755); err != nil {
				return false
			}

			// Write existing content to the specified hook type
			hookPath := filepath.Join(hooksDir, string(ht))
			if err := os.WriteFile(hookPath, []byte(existingContent), 0o755); err != nil {
				return false
			}

			// Install hooks (this adds the kdo section)
			if err := installHooksInDir(hooksDir); err != nil {
				return false
			}

			// Verify kdo section was added
			afterInstall, err := os.ReadFile(hookPath)
			if err != nil {
				return false
			}
			if !hasKdoSection(string(afterInstall)) {
				return false
			}

			// Uninstall hooks (this should remove only the kdo section)
			if err := uninstallHooksInDir(hooksDir); err != nil {
				return false
			}

			// Read the resulting hook content
			resultContent, err := os.ReadFile(hookPath)
			if err != nil {
				return false
			}

			// The result should be equivalent to the original content
			return normalizeWhitespace(string(resultContent)) == normalizeWhitespace(existingContent)
		},
		hookTypeGen,
		genExistingHookContent(),
	))

	properties.TestingRun(t)
}

// TestProperty_RoundTrip_MultipleIterations verifies that multiple round trips
// produce the same result (idempotent operation).
//
// **Property 4: Install-Uninstall Round Trip**
// **Validates: Requirements 1.3, 2.1, 2.2**
func TestProperty_RoundTrip_MultipleIterations(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100

	properties := gopter.NewProperties(parameters)

	properties.Property("multiple round trips produce same result", prop.ForAll(
		func(existingContent string, numIterations int) bool {
			// Limit iterations to reasonable range (2-5)
			actualIterations := (numIterations % 4) + 2
			if actualIterations < 2 {
				actualIterations = 2
			}

			// Create a temporary directory for this test iteration
			baseDir, err := os.MkdirTemp("", "hooks-roundtrip-multi-")
			if err != nil {
				return false
			}
			defer os.RemoveAll(baseDir)

			// Create the hooks directory structure
			hooksDir := filepath.Join(baseDir, ".git", "hooks")
			if err := os.MkdirAll(hooksDir, 0o755); err != nil {
				return false
			}

			// Write existing content to pre-commit hook
			preCommitPath := filepath.Join(hooksDir, "pre-commit")
			if err := os.WriteFile(preCommitPath, []byte(existingContent), 0o755); err != nil {
				return false
			}

			// Perform multiple install-uninstall round trips
			for i := 0; i < actualIterations; i++ {
				// Install hooks
				if err := installHooksInDir(hooksDir); err != nil {
					return false
				}

				// Verify kdo section was added
				afterInstall, err := os.ReadFile(preCommitPath)
				if err != nil {
					return false
				}
				if !hasKdoSection(string(afterInstall)) {
					return false
				}

				// Uninstall hooks
				if err := uninstallHooksInDir(hooksDir); err != nil {
					return false
				}
			}

			// Read the final content
			resultContent, err := os.ReadFile(preCommitPath)
			if err != nil {
				return false
			}

			// The result should be equivalent to the original content
			return normalizeWhitespace(string(resultContent)) == normalizeWhitespace(existingContent)
		},
		genExistingHookContent(),
		gen.Int(),
	))

	properties.TestingRun(t)
}

// TestProperty_RoundTrip_GitLFSSimulation verifies that the round trip property
// holds for Git LFS-like hook content.
//
// **Property 4: Install-Uninstall Round Trip**
// **Validates: Requirements 1.3, 2.1, 2.2**
func TestProperty_RoundTrip_GitLFSSimulation(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100

	properties := gopter.NewProperties(parameters)

	// Generator for Git LFS-like content
	gitLFSGen := gen.OneConstOf(
		"#!/bin/sh\ncommand -v git-lfs >/dev/null 2>&1 || { echo >&2 \"Git LFS not installed.\"; exit 1; }\ngit lfs pre-push \"$@\"\n",
		"#!/bin/sh\ngit lfs pre-push \"$@\"\n",
		"#!/bin/bash\n# Git LFS hook\ngit lfs pre-push \"$@\"\nexit $?\n",
	)

	properties.Property("Git LFS-like content survives round trip", prop.ForAll(
		func(lfsContent string) bool {
			// Create a temporary directory for this test iteration
			baseDir, err := os.MkdirTemp("", "hooks-roundtrip-lfs-")
			if err != nil {
				return false
			}
			defer os.RemoveAll(baseDir)

			// Create the hooks directory structure
			hooksDir := filepath.Join(baseDir, ".git", "hooks")
			if err := os.MkdirAll(hooksDir, 0o755); err != nil {
				return false
			}

			// Write Git LFS content to pre-push hook
			prePushPath := filepath.Join(hooksDir, "pre-push")
			if err := os.WriteFile(prePushPath, []byte(lfsContent), 0o755); err != nil {
				return false
			}

			// Install hooks (this adds the kdo section)
			if err := installHooksInDir(hooksDir); err != nil {
				return false
			}

			// Verify kdo section was added
			afterInstall, err := os.ReadFile(prePushPath)
			if err != nil {
				return false
			}
			if !hasKdoSection(string(afterInstall)) {
				return false
			}

			// Uninstall hooks (this should remove only the kdo section)
			if err := uninstallHooksInDir(hooksDir); err != nil {
				return false
			}

			// Read the resulting hook content
			resultContent, err := os.ReadFile(prePushPath)
			if err != nil {
				return false
			}

			// The result should be equivalent to the original Git LFS content
			return normalizeWhitespace(string(resultContent)) == normalizeWhitespace(lfsContent)
		},
		gitLFSGen,
	))

	properties.TestingRun(t)
}

// TestProperty_RoundTrip_RandomShellScripts verifies that the round trip property
// holds for various random shell script patterns.
//
// **Property 4: Install-Uninstall Round Trip**
// **Validates: Requirements 1.3, 2.1, 2.2**
func TestProperty_RoundTrip_RandomShellScripts(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100

	properties := gopter.NewProperties(parameters)

	// Generator for random shell script content
	shellScriptGen := gen.AnyString().Map(func(s string) string {
		// Remove kdo markers
		s = strings.ReplaceAll(s, kdoHooksStartMarker, "")
		s = strings.ReplaceAll(s, kdoHooksEndMarker, "")
		s = strings.ReplaceAll(s, "KDO-HOOKS-START", "")
		s = strings.ReplaceAll(s, "KDO-HOOKS-END", "")

		// Create a valid shell script
		script := "#!/bin/sh\n"
		script += "# Custom hook script\n"
		if s != "" {
			// Add the random content as a comment to avoid syntax errors
			script += "# " + strings.ReplaceAll(s, "\n", "\n# ") + "\n"
		}
		script += "echo 'Running custom hook'\n"
		script += "exit 0\n"
		return script
	})

	properties.Property("random shell scripts survive round trip", prop.ForAll(
		func(scriptContent string) bool {
			// Create a temporary directory for this test iteration
			baseDir, err := os.MkdirTemp("", "hooks-roundtrip-script-")
			if err != nil {
				return false
			}
			defer os.RemoveAll(baseDir)

			// Create the hooks directory structure
			hooksDir := filepath.Join(baseDir, ".git", "hooks")
			if err := os.MkdirAll(hooksDir, 0o755); err != nil {
				return false
			}

			// Write script content to pre-commit hook
			preCommitPath := filepath.Join(hooksDir, "pre-commit")
			if err := os.WriteFile(preCommitPath, []byte(scriptContent), 0o755); err != nil {
				return false
			}

			// Install hooks (this adds the kdo section)
			if err := installHooksInDir(hooksDir); err != nil {
				return false
			}

			// Verify kdo section was added
			afterInstall, err := os.ReadFile(preCommitPath)
			if err != nil {
				return false
			}
			if !hasKdoSection(string(afterInstall)) {
				return false
			}

			// Uninstall hooks (this should remove only the kdo section)
			if err := uninstallHooksInDir(hooksDir); err != nil {
				return false
			}

			// Read the resulting hook content
			resultContent, err := os.ReadFile(preCommitPath)
			if err != nil {
				return false
			}

			// The result should be equivalent to the original script content
			return normalizeWhitespace(string(resultContent)) == normalizeWhitespace(scriptContent)
		},
		shellScriptGen,
	))

	properties.TestingRun(t)
}

// TestProperty_RoundTrip_FilePermissionsPreserved verifies that file permissions
// are preserved through the install-uninstall round trip.
//
// **Property 4: Install-Uninstall Round Trip**
// **Validates: Requirements 1.3, 2.1, 2.2**
func TestProperty_RoundTrip_FilePermissionsPreserved(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100

	properties := gopter.NewProperties(parameters)

	properties.Property("file permissions are preserved through round trip", prop.ForAll(
		func(existingContent string) bool {
			// Create a temporary directory for this test iteration
			baseDir, err := os.MkdirTemp("", "hooks-roundtrip-perms-")
			if err != nil {
				return false
			}
			defer os.RemoveAll(baseDir)

			// Create the hooks directory structure
			hooksDir := filepath.Join(baseDir, ".git", "hooks")
			if err := os.MkdirAll(hooksDir, 0o755); err != nil {
				return false
			}

			// Write existing content to pre-commit hook with executable permissions
			preCommitPath := filepath.Join(hooksDir, "pre-commit")
			if err := os.WriteFile(preCommitPath, []byte(existingContent), 0o755); err != nil {
				return false
			}

			// Install hooks
			if err := installHooksInDir(hooksDir); err != nil {
				return false
			}

			// Uninstall hooks
			if err := uninstallHooksInDir(hooksDir); err != nil {
				return false
			}

			// Verify file still has executable permissions
			info, err := os.Stat(preCommitPath)
			if err != nil {
				return false
			}

			return info.Mode().Perm() == hookFilePermissions
		},
		genExistingHookContent(),
	))

	properties.TestingRun(t)
}

// TestProperty_RoundTrip_FileExistsAfterRoundTrip verifies that the hook file
// still exists after the install-uninstall round trip when it had non-kdo content.
//
// **Property 4: Install-Uninstall Round Trip**
// **Validates: Requirements 1.3, 2.1, 2.2**
func TestProperty_RoundTrip_FileExistsAfterRoundTrip(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100

	properties := gopter.NewProperties(parameters)

	properties.Property("file exists after round trip when it had non-kdo content", prop.ForAll(
		func(existingContent string) bool {
			// Create a temporary directory for this test iteration
			baseDir, err := os.MkdirTemp("", "hooks-roundtrip-exists-")
			if err != nil {
				return false
			}
			defer os.RemoveAll(baseDir)

			// Create the hooks directory structure
			hooksDir := filepath.Join(baseDir, ".git", "hooks")
			if err := os.MkdirAll(hooksDir, 0o755); err != nil {
				return false
			}

			// Write existing content to pre-commit hook
			preCommitPath := filepath.Join(hooksDir, "pre-commit")
			if err := os.WriteFile(preCommitPath, []byte(existingContent), 0o755); err != nil {
				return false
			}

			// Install hooks
			if err := installHooksInDir(hooksDir); err != nil {
				return false
			}

			// Uninstall hooks
			if err := uninstallHooksInDir(hooksDir); err != nil {
				return false
			}

			// Verify file still exists
			_, err = os.Stat(preCommitPath)
			return err == nil
		},
		genExistingHookContent(),
	))

	properties.TestingRun(t)
}

// TestProperty_RoundTrip_NoKdoMarkersAfterUninstall verifies that after the
// round trip, no kdo markers remain in the hook file.
//
// **Property 4: Install-Uninstall Round Trip**
// **Validates: Requirements 1.3, 2.1, 2.2**
func TestProperty_RoundTrip_NoKdoMarkersAfterUninstall(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100

	properties := gopter.NewProperties(parameters)

	properties.Property("no kdo markers remain after round trip", prop.ForAll(
		func(existingContent string) bool {
			// Create a temporary directory for this test iteration
			baseDir, err := os.MkdirTemp("", "hooks-roundtrip-markers-")
			if err != nil {
				return false
			}
			defer os.RemoveAll(baseDir)

			// Create the hooks directory structure
			hooksDir := filepath.Join(baseDir, ".git", "hooks")
			if err := os.MkdirAll(hooksDir, 0o755); err != nil {
				return false
			}

			// Write existing content to pre-commit hook
			preCommitPath := filepath.Join(hooksDir, "pre-commit")
			if err := os.WriteFile(preCommitPath, []byte(existingContent), 0o755); err != nil {
				return false
			}

			// Install hooks
			if err := installHooksInDir(hooksDir); err != nil {
				return false
			}

			// Uninstall hooks
			if err := uninstallHooksInDir(hooksDir); err != nil {
				return false
			}

			// Read the resulting hook content
			resultContent, err := os.ReadFile(preCommitPath)
			if err != nil {
				return false
			}

			resultStr := string(resultContent)

			// Verify no kdo markers remain
			return !strings.Contains(resultStr, kdoHooksStartMarker) &&
				!strings.Contains(resultStr, kdoHooksEndMarker)
		},
		genExistingHookContent(),
	))

	properties.TestingRun(t)
}
