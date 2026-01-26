//go:build mage

// Package main provides Git hooks automation for the kdo project.
//
// This file implements the Hooks namespace for Mage, providing commands to
// install, uninstall, and manage Git pre-commit and pre-push hooks. The hooks
// enforce code quality by running linting, formatting, building, and testing
// before commits and pushes.
//
// # Architecture
//
// All hook management code resides in magefiles/ following the build system
// isolation principle. This ensures the build system remains functional even
// when the main codebase has compilation errors.
//
// Hook scripts are minimal shell wrappers that invoke Mage targets, keeping
// the actual logic in Go. The scripts use marker comments (KDO-HOOKS-START
// and KDO-HOOKS-END) to identify kdo-managed sections, allowing safe
// coexistence with other tools like Git LFS.
//
// # Usage
//
// Install hooks:
//
//	mage hooks:install
//
// Uninstall hooks:
//
//	mage hooks:uninstall
//
// Check hook status:
//
//	mage hooks:status
//
// Bypass hooks (standard Git behavior):
//
//	git commit --no-verify
//	git push --no-verify
//
// # Hook Behavior
//
// Pre-commit hook runs:
//   - mage lint:fmt - Format staged Go files
//   - mage lint:check - Run golangci-lint
//
// Pre-push hook runs:
//   - mage build:binary - Verify the code compiles
//   - mage test:unit - Run unit tests
//
// **Validates: Requirements 7.1**
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/actualyze-ai/mage/mg"
)

// ============================================================================
// Git Hooks Automation - Core Data Structures and Constants
// ============================================================================

// Marker constants for identifying kdo-managed sections in hook files.
// These markers allow the hook manager to safely append to existing hooks
// without overwriting content from other tools (like Git LFS).
const (
	kdoHooksStartMarker = "# KDO-HOOKS-START"
	kdoHooksEndMarker   = "# KDO-HOOKS-END"
)

// hookFilePermissions defines the file permissions for hook scripts.
// Hooks must be executable (0755) to be invoked by Git.
const hookFilePermissions = 0o755

// hookType represents the type of Git hook.
type hookType string

// Supported hook types.
const (
	hookPreCommit hookType = "pre-commit"
	hookPrePush   hookType = "pre-push"
)

// hookStatus represents the installation status of a Git hook.
type hookStatus struct {
	Name      hookType // The hook type (pre-commit, pre-push)
	Installed bool     // Whether the kdo-managed section is installed
	Targets   []string // Mage targets this hook executes
}

// ============================================================================
// Git Repository Detection
// ============================================================================

// findGitHooksDir locates the .git/hooks directory by walking up the directory
// tree from the current working directory. Returns the absolute path to the
// hooks directory if found, or an error if not in a Git repository.
//
// This function handles both standard Git repositories (with .git directory)
// and stops at filesystem boundaries to avoid infinite loops.
func findGitHooksDir() (string, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("getting current directory: %w", err)
	}

	return findGitHooksDirFrom(cwd)
}

// findGitHooksDirFrom locates the .git/hooks directory starting from the given
// directory. This is separated from findGitHooksDir for testability.
func findGitHooksDirFrom(startDir string) (string, error) {
	dir := startDir

	for {
		gitDir := filepath.Join(dir, ".git")
		info, err := os.Stat(gitDir)
		if err == nil && info.IsDir() {
			hooksDir := filepath.Join(gitDir, "hooks")
			return hooksDir, nil
		}

		// Move to parent directory
		parent := filepath.Dir(dir)

		// Check if we've reached the filesystem root
		if parent == dir {
			return "", fmt.Errorf("not a git repository (or any parent up to mount point)")
		}

		dir = parent
	}
}

// ============================================================================
// Hook File Operations
// ============================================================================

// readHookFile reads the content of an existing hook file from the hooks directory.
// Returns the file content as a string, or an empty string if the file doesn't exist.
// Returns an error only for unexpected I/O errors (not for missing files).
//
// This function is used to preserve existing hook content when installing
// kdo-managed hooks, ensuring compatibility with other tools like Git LFS.
func readHookFile(hooksDir, hookName string) (string, error) {
	hookPath := filepath.Join(hooksDir, hookName)

	content, err := os.ReadFile(hookPath)
	if err != nil {
		// File doesn't exist - return empty string (not an error)
		if os.IsNotExist(err) {
			return "", nil
		}
		// Other I/O errors should be reported
		return "", fmt.Errorf("reading hook file %s: %w", hookPath, err)
	}

	return string(content), nil
}

// ============================================================================
// Marker Section Handling
// ============================================================================

// hasKdoSection checks if the given content contains a kdo-managed section.
// A kdo-managed section is identified by the presence of both the start marker
// (KDO-HOOKS-START) and the end marker (KDO-HOOKS-END).
//
// This function is used to determine whether a hook file already contains
// kdo-managed content, which helps decide whether to append new content or
// skip installation.
//
// Parameters:
//   - content: The hook file content to check
//
// Returns true if both markers are present, false otherwise.
//
// **Validates: Requirements 6.2**
func hasKdoSection(content string) bool {
	return strings.Contains(content, kdoHooksStartMarker) &&
		strings.Contains(content, kdoHooksEndMarker)
}

// extractKdoSection extracts the kdo-managed section from hook content.
// The extracted section includes both the start and end markers.
//
// This function is used to identify and retrieve the kdo-managed portion
// of a hook file, which is useful for inspection, comparison, or replacement
// operations.
//
// Parameters:
//   - content: The hook file content to extract from
//
// Returns the kdo-managed section (inclusive of markers) if both markers
// are present and the start marker appears before the end marker.
// Returns an empty string if:
//   - Either marker is missing
//   - The end marker appears before the start marker
//
// **Validates: Requirements 2.1**
func extractKdoSection(content string) string {
	startIdx := strings.Index(content, kdoHooksStartMarker)
	if startIdx == -1 {
		return ""
	}

	endIdx := strings.Index(content, kdoHooksEndMarker)
	if endIdx == -1 {
		return ""
	}

	// End marker must come after start marker
	if endIdx < startIdx {
		return ""
	}

	// Include the end marker in the extracted section
	endIdx += len(kdoHooksEndMarker)

	return content[startIdx:endIdx]
}

// removeKdoSection removes the kdo-managed section from hook content,
// preserving all other content. The removal includes both the start and
// end markers.
//
// This function is used during hook uninstallation to remove kdo-managed
// content while preserving other hook content (such as Git LFS hooks or
// custom scripts).
//
// Parameters:
//   - content: The hook file content to process
//
// Returns the content with the kdo-managed section removed if both markers
// are present and the start marker appears before the end marker.
// Returns the original content unchanged if:
//   - Either marker is missing
//   - The end marker appears before the start marker
//
// The function also handles cleanup of extra newlines that may result from
// section removal to maintain clean formatting.
//
// **Validates: Requirements 2.1, 2.2**
func removeKdoSection(content string) string {
	startIdx := strings.Index(content, kdoHooksStartMarker)
	if startIdx == -1 {
		return content
	}

	endIdx := strings.Index(content, kdoHooksEndMarker)
	if endIdx == -1 {
		return content
	}

	// End marker must come after start marker
	if endIdx < startIdx {
		return content
	}

	// Calculate the end position (after the end marker)
	endPos := endIdx + len(kdoHooksEndMarker)

	// Include trailing newline if present to avoid double newlines
	if endPos < len(content) && content[endPos] == '\n' {
		endPos++
	}

	// Build the result by concatenating content before and after the section
	before := content[:startIdx]
	after := content[endPos:]

	// Clean up: if the section was preceded by a newline and followed by content,
	// we may have an extra newline at the junction point
	result := before + after

	// Remove any double newlines that may have been created at the junction
	result = strings.ReplaceAll(result, "\n\n\n", "\n\n")

	return result
}

// ============================================================================
// Hook Script Generation
// ============================================================================

// generatePreCommitScript generates the pre-commit hook script content.
// The generated script is a minimal shell wrapper that:
//   - Contains KDO-HOOKS-START and KDO-HOOKS-END markers for identification
//   - Checks for mage availability and displays a helpful error if not found
//   - Invokes `mage hooks:preCommit` to run the actual pre-commit checks
//   - Propagates the exit code from mage to abort the commit on failure
//
// The script follows the project's minimal shell script philosophy by keeping
// the actual logic in Go (via Mage targets) rather than in shell.
//
// Returns the complete hook script content as a string.
//
// **Validates: Requirements 3.1, 3.2, 6.1, 6.2, 6.4**
func generatePreCommitScript() string {
	return `#!/bin/sh
# KDO-HOOKS-START
# Managed by kdo - do not edit this section manually
# Run: mage hooks:uninstall to remove

if ! command -v mage >/dev/null 2>&1; then
    echo "Error: mage not found. Install with: go install github.com/actualyze-ai/mage@latest"
    exit 1
fi

mage hooks:preCommit
exit_code=$?
if [ $exit_code -ne 0 ]; then
    exit $exit_code
fi
# KDO-HOOKS-END
`
}

// generatePrePushScript generates the pre-push hook script content.
// The generated script is a minimal shell wrapper that:
//   - Contains KDO-HOOKS-START and KDO-HOOKS-END markers for identification
//   - Checks for mage availability and displays a helpful error if not found
//   - Invokes `mage hooks:prePush` to run the actual pre-push checks
//   - Propagates the exit code from mage to abort the push on failure
//
// The script follows the project's minimal shell script philosophy by keeping
// the actual logic in Go (via Mage targets) rather than in shell.
//
// Returns the complete hook script content as a string.
//
// **Validates: Requirements 4.1, 4.2, 6.1, 6.2, 6.4**
func generatePrePushScript() string {
	return `#!/bin/sh
# KDO-HOOKS-START
# Managed by kdo - do not edit this section manually
# Run: mage hooks:uninstall to remove

if ! command -v mage >/dev/null 2>&1; then
    echo "Error: mage not found. Install with: go install github.com/actualyze-ai/mage@latest"
    exit 1
fi

mage hooks:prePush
exit_code=$?
if [ $exit_code -ne 0 ]; then
    exit $exit_code
fi
# KDO-HOOKS-END
`
}

// writeHookFile writes hook content to a file in the hooks directory with
// executable permissions (0755). Creates the file if it doesn't exist, or
// overwrites it if it does.
//
// The hooks directory must exist before calling this function. The function
// handles permission errors with helpful messages suggesting corrective actions.
//
// Parameters:
//   - hooksDir: The path to the .git/hooks directory
//   - hookName: The name of the hook file (e.g., "pre-commit", "pre-push")
//   - content: The content to write to the hook file
//
// Returns an error if the file cannot be written due to permission issues
// or other I/O errors.
func writeHookFile(hooksDir, hookName, content string) error {
	hookPath := filepath.Join(hooksDir, hookName)

	// Ensure the hooks directory exists
	if err := os.MkdirAll(hooksDir, 0o755); err != nil {
		if os.IsPermission(err) {
			return fmt.Errorf("creating hooks directory %s: permission denied. "+
				"Check directory permissions or run with appropriate privileges", hooksDir)
		}
		return fmt.Errorf("creating hooks directory %s: %w", hooksDir, err)
	}

	// Write the hook file with executable permissions
	err := os.WriteFile(hookPath, []byte(content), hookFilePermissions)
	if err != nil {
		if os.IsPermission(err) {
			return fmt.Errorf("writing hook file %s: permission denied. "+
				"Check directory permissions or run with appropriate privileges", hookPath)
		}
		return fmt.Errorf("writing hook file %s: %w", hookPath, err)
	}

	// Explicitly set permissions to ensure they are correct even for existing files
	// os.WriteFile only sets permissions on file creation, not when overwriting
	if err := os.Chmod(hookPath, hookFilePermissions); err != nil {
		if os.IsPermission(err) {
			return fmt.Errorf("setting permissions on hook file %s: permission denied. "+
				"Check file permissions or run with appropriate privileges", hookPath)
		}
		return fmt.Errorf("setting permissions on hook file %s: %w", hookPath, err)
	}

	return nil
}

// ============================================================================
// Hooks Namespace - Mage Targets for Git Hook Management
// ============================================================================
//
// The Hooks namespace provides Mage targets for installing, uninstalling,
// and managing Git hooks. These targets are invoked via `mage hooks:<target>`.

// Hooks is the Mage namespace for Git hook management operations.
type Hooks mg.Namespace

// Install creates pre-commit and pre-push hooks in .git/hooks/.
// It preserves existing hook content by appending the kdo-managed section
// rather than overwriting. If hooks are already installed, they are skipped.
//
// Usage:
//
//	mage hooks:install
//
// The installed hooks will:
//   - pre-commit: Run `mage lint:fmt` and `mage lint:check`
//   - pre-push: Run `mage build:binary` and `mage test:unit`
//
// **Validates: Requirements 1.1, 1.3, 1.4, 1.5**
func (Hooks) Install() error {
	// Find the Git hooks directory
	hooksDir, err := findGitHooksDir()
	if err != nil {
		return fmt.Errorf("finding git hooks directory: %w", err)
	}

	// Define the hooks to install with their generators
	hooks := []struct {
		name     hookType
		generate func() string
	}{
		{hookPreCommit, generatePreCommitScript},
		{hookPrePush, generatePrePushScript},
	}

	var installedHooks []string

	for _, hook := range hooks {
		hookName := string(hook.name)

		// Read existing hook content
		existingContent, err := readHookFile(hooksDir, hookName)
		if err != nil {
			return fmt.Errorf("reading existing %s hook: %w", hookName, err)
		}

		// Check if kdo section already exists
		if hasKdoSection(existingContent) {
			fmt.Printf("Hook %s already has kdo section, skipping\n", hookName)
			continue
		}

		// Generate the new hook script
		newScript := hook.generate()

		// Combine existing content with new script
		var finalContent string
		if existingContent == "" {
			// No existing hook, use the generated script as-is
			finalContent = newScript
		} else {
			// Append kdo section to existing content
			// Ensure there's a newline between existing content and new section
			if !strings.HasSuffix(existingContent, "\n") {
				existingContent += "\n"
			}
			// Extract just the kdo section from the generated script
			// (the generated script includes shebang which we don't want to duplicate)
			kdoSection := extractKdoSection(newScript)
			finalContent = existingContent + "\n" + kdoSection + "\n"
		}

		// Write the hook file with executable permissions
		if err := writeHookFile(hooksDir, hookName, finalContent); err != nil {
			return fmt.Errorf("writing %s hook: %w", hookName, err)
		}

		installedHooks = append(installedHooks, hookName)
	}

	// Display confirmation message
	if len(installedHooks) == 0 {
		fmt.Println("All hooks already installed, nothing to do")
	} else {
		fmt.Printf("Successfully installed hooks: %s\n", strings.Join(installedHooks, ", "))
		fmt.Println("\nInstalled hooks will run:")
		fmt.Println("  pre-commit: mage lint:fmt, mage lint:check")
		fmt.Println("  pre-push:   mage build:binary, mage test:unit")
		fmt.Println("\nTo bypass hooks, use: git commit --no-verify")
	}

	return nil
}

// Uninstall removes kdo-managed hook sections from .git/hooks/.
// It preserves any non-kdo hook content (such as Git LFS hooks or custom scripts).
// If a hook file contains only the kdo-managed section, the file is deleted.
//
// Usage:
//
//	mage hooks:uninstall
//
// **Validates: Requirements 2.1, 2.2, 2.3, 2.4**
func (Hooks) Uninstall() error {
	// Find the Git hooks directory
	hooksDir, err := findGitHooksDir()
	if err != nil {
		return fmt.Errorf("finding git hooks directory: %w", err)
	}

	// Define the hooks to uninstall
	hookTypes := []hookType{hookPreCommit, hookPrePush}

	var uninstalledHooks []string

	for _, hook := range hookTypes {
		hookName := string(hook)
		hookPath := filepath.Join(hooksDir, hookName)

		// Read existing hook content
		existingContent, err := readHookFile(hooksDir, hookName)
		if err != nil {
			return fmt.Errorf("reading existing %s hook: %w", hookName, err)
		}

		// Check if kdo section exists
		if !hasKdoSection(existingContent) {
			// No kdo section in this hook, skip
			continue
		}

		// Remove the kdo section
		updatedContent := removeKdoSection(existingContent)

		// Check if remaining content is empty or whitespace only
		if isEmptyOrWhitespace(updatedContent) {
			// Delete the hook file entirely
			if err := deleteHookFile(hookPath); err != nil {
				return fmt.Errorf("deleting %s hook: %w", hookName, err)
			}
		} else {
			// Write the updated content back
			if err := writeHookFile(hooksDir, hookName, updatedContent); err != nil {
				return fmt.Errorf("writing updated %s hook: %w", hookName, err)
			}
		}

		uninstalledHooks = append(uninstalledHooks, hookName)
	}

	// Display confirmation message
	if len(uninstalledHooks) == 0 {
		fmt.Println("No kdo-managed hooks found to remove")
	} else {
		fmt.Printf("Successfully uninstalled hooks: %s\n", strings.Join(uninstalledHooks, ", "))
		fmt.Println("\nTo reinstall hooks, run: mage hooks:install")
	}

	return nil
}

// isEmptyOrWhitespace checks if a string contains only whitespace characters,
// is empty, or contains only a shebang line. This is used to determine if a
// hook file should be deleted after removing the kdo section.
//
// A file is considered "empty" for deletion purposes if it contains:
//   - Nothing (empty string)
//   - Only whitespace characters
//   - Only a shebang line (e.g., "#!/bin/sh\n")
//
// This handles the case where we installed a hook that only contained our
// kdo-managed section plus the shebang - after removing the kdo section,
// only the shebang remains, and the file should be deleted.
func isEmptyOrWhitespace(s string) bool {
	trimmed := strings.TrimSpace(s)
	if trimmed == "" {
		return true
	}

	// Check if the content is only a shebang line
	// Common shebangs: #!/bin/sh, #!/bin/bash, #!/usr/bin/env bash, etc.
	if strings.HasPrefix(trimmed, "#!") {
		// Check if there's only one line (the shebang)
		lines := strings.Split(trimmed, "\n")
		if len(lines) == 1 {
			return true
		}
		// Check if all other lines are empty or whitespace
		for i := 1; i < len(lines); i++ {
			if strings.TrimSpace(lines[i]) != "" {
				return false
			}
		}
		return true
	}

	return false
}

// deleteHookFile removes a hook file from the filesystem.
// Returns nil if the file doesn't exist (idempotent operation).
func deleteHookFile(hookPath string) error {
	err := os.Remove(hookPath)
	if err != nil && !os.IsNotExist(err) {
		if os.IsPermission(err) {
			return fmt.Errorf("permission denied. " +
				"Check file permissions or run with appropriate privileges")
		}
		return fmt.Errorf("removing file: %w", err)
	}
	return nil
}

// Status displays the current state of installed hooks.
// It checks each hook type (pre-commit, pre-push) for the presence of
// kdo-managed sections and reports their installation status.
//
// Usage:
//
//	mage hooks:status
//
// The output shows:
//   - Whether each hook is installed
//   - Which Mage targets each hook executes (if installed)
//   - A suggestion to run `mage hooks:install` if hooks are not installed
//
// **Validates: Requirements 5.1, 5.2, 5.3, 5.4**
func (Hooks) Status() error {
	// Find the Git hooks directory
	hooksDir, err := findGitHooksDir()
	if err != nil {
		return fmt.Errorf("finding git hooks directory: %w", err)
	}

	// Define the hooks to check with their associated targets
	hookConfigs := []struct {
		hookType hookType
		targets  []string
	}{
		{hookPreCommit, []string{"lint:fmt", "lint:check"}},
		{hookPrePush, []string{"build:binary", "test:unit"}},
	}

	// Collect status for each hook
	var statuses []hookStatus
	for _, config := range hookConfigs {
		status := getHookStatus(hooksDir, config.hookType, config.targets)
		statuses = append(statuses, status)
	}

	// Display status
	displayHookStatus(statuses)

	return nil
}

// getHookStatus checks the installation status of a specific hook.
// It reads the hook file and checks for the presence of kdo-managed sections.
//
// Parameters:
//   - hooksDir: The path to the .git/hooks directory
//   - hook: The hook type to check
//   - targets: The Mage targets this hook executes when installed
//
// Returns a hookStatus struct with the installation status and targets.
func getHookStatus(hooksDir string, hook hookType, targets []string) hookStatus {
	hookName := string(hook)

	// Read existing hook content
	content, err := readHookFile(hooksDir, hookName)
	if err != nil {
		// If we can't read the file, assume not installed
		return hookStatus{
			Name:      hook,
			Installed: false,
			Targets:   targets,
		}
	}

	// Check if kdo section exists
	installed := hasKdoSection(content)

	return hookStatus{
		Name:      hook,
		Installed: installed,
		Targets:   targets,
	}
}

// displayHookStatus prints the status of all hooks to stdout.
// It shows whether each hook is installed and what targets it executes.
// If any hooks are not installed, it suggests running `mage hooks:install`.
func displayHookStatus(statuses []hookStatus) {
	fmt.Println("Git Hooks Status")
	fmt.Println("================")
	fmt.Println()

	allInstalled := true

	for _, status := range statuses {
		if status.Installed {
			fmt.Printf("✓ %s: installed\n", status.Name)
			fmt.Printf("  Executes: %s\n", strings.Join(formatTargets(status.Targets), ", "))
		} else {
			fmt.Printf("✗ %s: not installed\n", status.Name)
			fmt.Printf("  Would execute: %s\n", strings.Join(formatTargets(status.Targets), ", "))
			allInstalled = false
		}
		fmt.Println()
	}

	// Suggest install command if any hooks are not installed
	if !allInstalled {
		fmt.Println("To install hooks, run: mage hooks:install")
	} else {
		fmt.Println("All hooks are installed.")
		fmt.Println("To uninstall hooks, run: mage hooks:uninstall")
		fmt.Println("To bypass hooks, use: git commit --no-verify")
	}
}

// formatTargets formats Mage target names for display.
// It prefixes each target with "mage " for clarity.
func formatTargets(targets []string) []string {
	formatted := make([]string, len(targets))
	for i, target := range targets {
		formatted[i] = "mage " + target
	}
	return formatted
}

// ============================================================================
// Hook Execution Targets
// ============================================================================
//
// These targets are invoked by the hook scripts to run the actual checks.
// They are not intended to be called directly by users.

// PreCommit runs pre-commit checks. This target is called by the pre-commit
// hook script and should not be called directly by users.
//
// The pre-commit hook executes:
//   - lint:fmt - Format staged Go files
//   - lint:check - Run golangci-lint
//
// If any check fails, the commit is aborted and the error is displayed.
// If lint:fmt modifies files, the developer should re-stage the formatted files.
//
// Usage (via hook script):
//
//	mage hooks:preCommit
//
// **Validates: Requirements 3.1, 3.2, 3.3, 3.5**
func (Hooks) PreCommit() error {
	fmt.Println("Running pre-commit checks...")

	// Run lint:fmt and lint:check in sequence
	// mg.SerialDeps ensures they run in order and stops on first failure
	mg.SerialDeps(Lint.Fmt, Lint.Check)

	fmt.Println("Pre-commit checks passed")
	return nil
}

// PrePush runs pre-push checks. This target is called by the pre-push
// hook script and should not be called directly by users.
//
// The pre-push hook executes:
//   - build:binary - Verify the code compiles
//   - test:unit - Run unit tests
//
// If any check fails, the push is aborted and the error is displayed.
// This ensures that only code that compiles and passes tests is pushed
// to the remote repository.
//
// Usage (via hook script):
//
//	mage hooks:prePush
//
// **Validates: Requirements 4.1, 4.2, 4.3, 4.4, 4.5**
func (Hooks) PrePush() error {
	fmt.Println("Running pre-push checks...")

	// Run build:binary and test:unit in sequence
	// mg.SerialDeps ensures they run in order and stops on first failure
	mg.SerialDeps(Build.Binary, Test.Unit)

	fmt.Println("Pre-push checks passed")
	return nil
}
