//go:build integration

package integration

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/actualyze-ai/kdo/test/release"
)

// TestSuccessfulRelease tests the complete release workflow end-to-end
// Requirements: 1.3, 4.2, 4.3
func TestSuccessfulRelease(t *testing.T) {
	if os.Getenv("KDO_INTEGRATION") == "" {
		t.Skip("KDO_INTEGRATION not set")
	}

	// Check if GITHUB_TOKEN is set (required for GitHub API access)
	if os.Getenv("GITHUB_TOKEN") == "" {
		t.Skip("GITHUB_TOKEN not set - required for release testing")
	}

	// Define test tag
	testTag := "v0.0.1-test"

	// Ensure we clean up the test release at the end
	t.Cleanup(func() {
		cleanupTestRelease(t, testTag)
	})

	// Step 1: Push test tag
	t.Log("Step 1: Creating and pushing test tag...")
	if err := createAndPushTag(t, testTag); err != nil {
		t.Fatalf("Failed to create and push tag: %v", err)
	}

	// Step 2: Wait for workflow to complete
	t.Log("Step 2: Waiting for workflow to complete...")
	if err := waitForWorkflowCompletion(t, testTag, 20*time.Minute); err != nil {
		t.Fatalf("Workflow did not complete successfully: %v", err)
	}

	// Step 3: Verify all artifacts are published
	t.Log("Step 3: Verifying all artifacts are published...")
	if err := verifyReleaseArtifacts(t, testTag); err != nil {
		t.Fatalf("Failed to verify release artifacts: %v", err)
	}

	// Step 4: Verify checksums are correct
	t.Log("Step 4: Verifying checksums...")
	if err := verifyChecksums(t, testTag); err != nil {
		t.Fatalf("Failed to verify checksums: %v", err)
	}

	// Step 5: Verify container images are accessible
	t.Log("Step 5: Verifying container images...")
	if err := verifyContainerImages(t, testTag); err != nil {
		t.Fatalf("Failed to verify container images: %v", err)
	}

	t.Log("✓ All release verification steps passed!")
}

// createAndPushTag creates a git tag and pushes it to trigger the release workflow
func createAndPushTag(t *testing.T, tag string) error {
	t.Helper()

	repoRoot := findRepoRoot(t)

	// Create the tag
	cmd := exec.Command("git", "tag", "-a", tag, "-m", fmt.Sprintf("Test release %s", tag))
	cmd.Dir = repoRoot
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("creating tag: %w, output: %s", err, string(output))
	}

	// Push the tag
	cmd = exec.Command("git", "push", "origin", tag)
	cmd.Dir = repoRoot
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("pushing tag: %w, output: %s", err, string(output))
	}

	return nil
}

// waitForWorkflowCompletion polls GitHub Actions to wait for the workflow to complete
func waitForWorkflowCompletion(t *testing.T, tag string, timeout time.Duration) error {
	t.Helper()

	startTime := time.Now()
	checkInterval := 30 * time.Second

	for {
		// Check if timeout exceeded
		if time.Since(startTime) > timeout {
			return fmt.Errorf("workflow did not complete within %v", timeout)
		}

		// Check workflow status using GitHub CLI
		cmd := exec.Command("gh", "run", "list",
			"--workflow=release.yml",
			"--json", "status,conclusion,headBranch",
			"--limit", "1")

		output, err := cmd.CombinedOutput()
		if err != nil {
			t.Logf("Warning: Failed to check workflow status: %v", err)
			time.Sleep(checkInterval)
			continue
		}

		// Parse output to check if workflow completed successfully
		outputStr := string(output)

		// Check if workflow is for our tag
		if !strings.Contains(outputStr, tag) {
			t.Logf("Waiting for workflow to start for tag %s...", tag)
			time.Sleep(checkInterval)
			continue
		}

		// Check if workflow completed
		if strings.Contains(outputStr, `"status":"completed"`) {
			// Check if it was successful
			if strings.Contains(outputStr, `"conclusion":"success"`) {
				t.Logf("✓ Workflow completed successfully")
				return nil
			}
			return fmt.Errorf("workflow completed but did not succeed: %s", outputStr)
		}

		t.Logf("Workflow still running, checking again in %v...", checkInterval)
		time.Sleep(checkInterval)
	}
}

// verifyReleaseArtifacts verifies that all expected artifacts are published to GitHub Release
func verifyReleaseArtifacts(t *testing.T, tag string) error {
	t.Helper()

	// Expected artifacts:
	// - 5 binary archives (linux/amd64, linux/arm64, darwin/amd64, darwin/arm64, windows/amd64)
	// - 1 checksums.txt file
	expectedArtifacts := []string{
		"kdo_*_linux_amd64.tar.gz",
		"kdo_*_linux_arm64.tar.gz",
		"kdo_*_darwin_amd64.tar.gz",
		"kdo_*_darwin_arm64.tar.gz",
		"kdo_*_windows_amd64.zip",
		"checksums.txt",
	}

	// Get release information
	ghRelease, err := release.GetGitHubRelease(t, tag)
	if err != nil {
		return fmt.Errorf("getting GitHub release: %w", err)
	}

	// Verify release exists and is published
	if ghRelease.TagName != tag {
		return fmt.Errorf("release tag mismatch: expected %s, got %s", tag, ghRelease.TagName)
	}

	// Verify asset count
	if len(ghRelease.Assets) != 6 {
		return fmt.Errorf("expected 6 assets, got %d", len(ghRelease.Assets))
	}

	// Verify each expected artifact exists
	for _, pattern := range expectedArtifacts {
		found := false
		for _, asset := range ghRelease.Assets {
			matched, err := filepath.Match(pattern, asset.Name)
			if err != nil {
				return fmt.Errorf("matching pattern %s: %w", pattern, err)
			}
			if matched {
				found = true
				t.Logf("✓ Found artifact: %s", asset.Name)
				break
			}
		}
		if !found {
			return fmt.Errorf("expected artifact matching pattern %s not found", pattern)
		}
	}

	return nil
}

// verifyChecksums downloads archives and verifies their checksums
func verifyChecksums(t *testing.T, tag string) error {
	t.Helper()

	// Create temporary directory for downloads
	tempDir := release.CreateTempDir(t)

	// Get release information
	ghRelease, err := release.GetGitHubRelease(t, tag)
	if err != nil {
		return fmt.Errorf("getting GitHub release: %w", err)
	}

	// Find checksums.txt asset
	var checksumsURL string
	for _, asset := range ghRelease.Assets {
		if asset.Name == "checksums.txt" {
			// Construct download URL
			checksumsURL = fmt.Sprintf("https://github.com/actualyze-ai/kdo/releases/download/%s/%s",
				tag, asset.Name)
			break
		}
	}

	if checksumsURL == "" {
		return fmt.Errorf("checksums.txt not found in release assets")
	}

	// Download checksums.txt
	checksumsPath := filepath.Join(tempDir, "checksums.txt")
	if err := release.DownloadArtifact(t, checksumsURL, checksumsPath); err != nil {
		return fmt.Errorf("downloading checksums.txt: %w", err)
	}

	// Parse checksums
	checksums, err := release.ParseChecksums(t, checksumsPath)
	if err != nil {
		return fmt.Errorf("parsing checksums: %w", err)
	}

	// Download and verify one archive (linux/amd64) as a sample
	var archiveAsset *release.GitHubAsset
	for i, asset := range ghRelease.Assets {
		if strings.Contains(asset.Name, "linux_amd64.tar.gz") {
			archiveAsset = &ghRelease.Assets[i]
			break
		}
	}

	if archiveAsset == nil {
		return fmt.Errorf("linux_amd64 archive not found")
	}

	// Download archive
	archiveURL := fmt.Sprintf("https://github.com/actualyze-ai/kdo/releases/download/%s/%s",
		tag, archiveAsset.Name)
	archivePath := filepath.Join(tempDir, archiveAsset.Name)

	if err := release.DownloadArtifact(t, archiveURL, archivePath); err != nil {
		return fmt.Errorf("downloading archive: %w", err)
	}

	// Compute checksum
	computed, err := release.ComputeSHA256(t, archivePath)
	if err != nil {
		return fmt.Errorf("computing checksum: %w", err)
	}

	// Verify checksum
	expected, ok := checksums[archiveAsset.Name]
	if !ok {
		return fmt.Errorf("checksum for %s not found in checksums.txt", archiveAsset.Name)
	}

	if computed != expected {
		return fmt.Errorf("checksum mismatch for %s: expected %s, got %s",
			archiveAsset.Name, expected, computed)
	}

	t.Logf("✓ Checksum verified for %s", archiveAsset.Name)
	return nil
}

// verifyContainerImages verifies that container images are accessible
func verifyContainerImages(t *testing.T, tag string) error {
	t.Helper()

	// Expected image
	imageName := fmt.Sprintf("ghcr.io/actualyze-ai/kdo:%s", tag)

	// Check if image exists
	if !release.ImageExists(t, imageName) {
		return fmt.Errorf("container image %s does not exist or is not accessible", imageName)
	}

	t.Logf("✓ Container image %s is accessible", imageName)

	// Verify multi-arch support
	platforms, err := release.GetImagePlatforms(t, imageName)
	if err != nil {
		return fmt.Errorf("getting image platforms: %w", err)
	}

	// Check for expected platforms
	expectedPlatforms := []string{"linux/amd64", "linux/arm64"}
	for _, expected := range expectedPlatforms {
		found := false
		for _, platform := range platforms {
			if platform == expected {
				found = true
				break
			}
		}
		if !found {
			return fmt.Errorf("expected platform %s not found in image", expected)
		}
	}

	t.Logf("✓ Container image supports platforms: %v", platforms)

	// For test releases (containing "test"), verify that "latest" tag is NOT applied
	if strings.Contains(tag, "test") || strings.Contains(tag, "alpha") ||
		strings.Contains(tag, "beta") || strings.Contains(tag, "rc") {
		// We can't easily verify that latest doesn't point to our test tag,
		// but we can log this for manual verification
		t.Logf("Note: Pre-release tag detected, 'latest' should not be updated")
	}

	return nil
}

// TestPreReleaseHandling tests that pre-release tags are properly handled
// Requirements: 4.5, 3.3
func TestPreReleaseHandling(t *testing.T) {
	if os.Getenv("KDO_INTEGRATION") == "" {
		t.Skip("KDO_INTEGRATION not set")
	}

	// Check if GITHUB_TOKEN is set (required for GitHub API access)
	if os.Getenv("GITHUB_TOKEN") == "" {
		t.Skip("GITHUB_TOKEN not set - required for release testing")
	}

	// Define pre-release test tag
	testTag := "v0.0.1-alpha.1"

	// Ensure we clean up the test release at the end
	t.Cleanup(func() {
		cleanupTestRelease(t, testTag)
	})

	// Step 1: Push pre-release tag
	t.Log("Step 1: Creating and pushing pre-release tag...")
	if err := createAndPushTag(t, testTag); err != nil {
		t.Fatalf("Failed to create and push tag: %v", err)
	}

	// Step 2: Wait for workflow to complete
	t.Log("Step 2: Waiting for workflow to complete...")
	if err := waitForWorkflowCompletion(t, testTag, 20*time.Minute); err != nil {
		t.Fatalf("Workflow did not complete successfully: %v", err)
	}

	// Step 3: Verify GitHub Release is marked as pre-release
	t.Log("Step 3: Verifying GitHub Release is marked as pre-release...")
	if err := verifyPreReleaseMarking(t, testTag); err != nil {
		t.Fatalf("Failed to verify pre-release marking: %v", err)
	}

	// Step 4: Verify latest tag is NOT applied to container images
	t.Log("Step 4: Verifying 'latest' tag is NOT applied to container images...")
	if err := verifyLatestTagNotApplied(t, testTag); err != nil {
		t.Fatalf("Failed to verify latest tag handling: %v", err)
	}

	t.Log("✓ All pre-release verification steps passed!")
}

// verifyPreReleaseMarking verifies that the GitHub Release is marked as a pre-release
func verifyPreReleaseMarking(t *testing.T, tag string) error {
	t.Helper()

	// Get release information
	ghRelease, err := release.GetGitHubRelease(t, tag)
	if err != nil {
		return fmt.Errorf("getting GitHub release: %w", err)
	}

	// Verify release exists
	if ghRelease.TagName != tag {
		return fmt.Errorf("release tag mismatch: expected %s, got %s", tag, ghRelease.TagName)
	}

	// Verify release is marked as pre-release
	if !ghRelease.Prerelease {
		return fmt.Errorf("release is not marked as pre-release (expected prerelease=true, got prerelease=false)")
	}

	t.Logf("✓ GitHub Release is correctly marked as pre-release")
	return nil
}

// verifyLatestTagNotApplied verifies that the 'latest' tag is NOT applied to pre-release container images
func verifyLatestTagNotApplied(t *testing.T, tag string) error {
	t.Helper()

	// Verify the version-specific tag exists
	versionImage := fmt.Sprintf("ghcr.io/actualyze-ai/kdo:%s", tag)
	if !release.ImageExists(t, versionImage) {
		return fmt.Errorf("version-specific container image %s does not exist", versionImage)
	}
	t.Logf("✓ Version-specific image %s exists", versionImage)

	// Get the digest of the version-specific image
	versionDigest, err := getImageDigest(t, versionImage)
	if err != nil {
		return fmt.Errorf("getting version image digest: %w", err)
	}
	t.Logf("Version image digest: %s", versionDigest)

	// Check if 'latest' tag exists
	latestImage := "ghcr.io/actualyze-ai/kdo:latest"
	if !release.ImageExists(t, latestImage) {
		// If 'latest' doesn't exist at all, that's acceptable for a pre-release
		t.Logf("✓ 'latest' tag does not exist (acceptable for pre-release)")
		return nil
	}

	// If 'latest' exists, verify it doesn't point to our pre-release
	latestDigest, err := getImageDigest(t, latestImage)
	if err != nil {
		return fmt.Errorf("getting latest image digest: %w", err)
	}
	t.Logf("Latest image digest: %s", latestDigest)

	// Verify the digests are different
	if versionDigest == latestDigest {
		return fmt.Errorf("'latest' tag incorrectly points to pre-release image (both have digest %s)", versionDigest)
	}

	t.Logf("✓ 'latest' tag does not point to pre-release image")
	return nil
}

// getImageDigest retrieves the digest of a container image
func getImageDigest(t *testing.T, imageName string) (string, error) {
	t.Helper()

	cmd := exec.Command("docker", "inspect", "--format={{.RepoDigests}}", imageName)
	output, err := cmd.CombinedOutput()
	if err != nil {
		// Try pulling the image first
		if pullErr := release.PullImage(t, imageName); pullErr != nil {
			return "", fmt.Errorf("pulling image: %w", pullErr)
		}

		// Try again after pulling
		cmd = exec.Command("docker", "inspect", "--format={{.RepoDigests}}", imageName)
		output, err = cmd.CombinedOutput()
		if err != nil {
			return "", fmt.Errorf("inspecting image: %w, output: %s", err, string(output))
		}
	}

	// Parse the digest from the output
	// Output format: [ghcr.io/actualyze-ai/kdo@sha256:...]
	outputStr := strings.TrimSpace(string(output))
	outputStr = strings.Trim(outputStr, "[]")

	if outputStr == "" {
		return "", fmt.Errorf("no digest found for image %s", imageName)
	}

	// Extract just the sha256 part
	if idx := strings.Index(outputStr, "@sha256:"); idx != -1 {
		return outputStr[idx+1:], nil // Return "sha256:..."
	}

	return outputStr, nil
}

// TestCIFailureHandling tests that the workflow fails at CI stage when there's a lint error
// Requirements: 1.4, 5.3, 10.3
func TestCIFailureHandling(t *testing.T) {
	if os.Getenv("KDO_INTEGRATION") == "" {
		t.Skip("KDO_INTEGRATION not set")
	}

	// Check if GITHUB_TOKEN is set (required for GitHub API access)
	if os.Getenv("GITHUB_TOKEN") == "" {
		t.Skip("GITHUB_TOKEN not set - required for release testing")
	}

	// Define test tag
	testTag := "v0.0.1-ci-fail-test"

	repoRoot := findRepoRoot(t)

	// Ensure we clean up at the end
	t.Cleanup(func() {
		// Restore the original file
		restoreLintError(t, repoRoot)
		// Clean up the test tag
		cleanupTestRelease(t, testTag)
	})

	// Step 1: Introduce a lint error
	t.Log("Step 1: Introducing lint error...")
	if err := introduceLintError(t, repoRoot); err != nil {
		t.Fatalf("Failed to introduce lint error: %v", err)
	}

	// Step 2: Commit the lint error
	t.Log("Step 2: Committing lint error...")
	if err := commitLintError(t, repoRoot); err != nil {
		t.Fatalf("Failed to commit lint error: %v", err)
	}

	// Step 3: Push the commit
	t.Log("Step 3: Pushing commit...")
	if err := pushCommit(t, repoRoot); err != nil {
		t.Fatalf("Failed to push commit: %v", err)
	}

	// Step 4: Push test tag
	t.Log("Step 4: Creating and pushing test tag...")
	if err := createAndPushTag(t, testTag); err != nil {
		t.Fatalf("Failed to create and push tag: %v", err)
	}

	// Step 5: Wait for workflow to fail at CI stage
	t.Log("Step 5: Waiting for workflow to fail at CI stage...")
	if err := waitForWorkflowFailure(t, testTag, 15*time.Minute); err != nil {
		t.Fatalf("Workflow did not fail as expected: %v", err)
	}

	// Step 6: Verify no artifacts are published
	t.Log("Step 6: Verifying no artifacts are published...")
	if err := verifyNoArtifactsPublished(t, testTag); err != nil {
		t.Fatalf("Unexpected artifacts found: %v", err)
	}

	t.Log("✓ All CI failure verification steps passed!")
}

// introduceLintError introduces a lint error in a test file
func introduceLintError(t *testing.T, repoRoot string) error {
	t.Helper()

	// Create a temporary file with a lint error
	testFilePath := filepath.Join(repoRoot, "cmd", "kdo", "lint_error_test.go")

	// Create a file with an unused variable (lint error)
	lintErrorCode := `package main

import "testing"

func TestLintError(t *testing.T) {
	unusedVariable := "this will cause a lint error"
	_ = unusedVariable // This line will be removed to cause the error
	t.Log("test")
}
`

	// Remove the line that uses the variable to cause a lint error
	lintErrorCode = strings.Replace(lintErrorCode, "\t_ = unusedVariable // This line will be removed to cause the error\n", "", 1)

	if err := os.WriteFile(testFilePath, []byte(lintErrorCode), 0644); err != nil {
		return fmt.Errorf("writing lint error file: %w", err)
	}

	t.Logf("✓ Created lint error file: %s", testFilePath)
	return nil
}

// restoreLintError removes the lint error file
func restoreLintError(t *testing.T, repoRoot string) {
	t.Helper()

	testFilePath := filepath.Join(repoRoot, "cmd", "kdo", "lint_error_test.go")

	// Remove the file
	if err := os.Remove(testFilePath); err != nil {
		if !os.IsNotExist(err) {
			t.Logf("Warning: Failed to remove lint error file: %v", err)
		}
	} else {
		t.Logf("✓ Removed lint error file")
	}

	// Reset any git changes
	cmd := exec.Command("git", "reset", "--hard", "HEAD")
	cmd.Dir = repoRoot
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Logf("Warning: Failed to reset git changes: %v, output: %s", err, string(output))
	}
}

// commitLintError commits the lint error
func commitLintError(t *testing.T, repoRoot string) error {
	t.Helper()

	// Add the file
	cmd := exec.Command("git", "add", "cmd/kdo/lint_error_test.go")
	cmd.Dir = repoRoot
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("adding file: %w, output: %s", err, string(output))
	}

	// Commit the file
	cmd = exec.Command("git", "commit", "-m", "test: introduce lint error for CI failure test")
	cmd.Dir = repoRoot
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("committing file: %w, output: %s", err, string(output))
	}

	t.Logf("✓ Committed lint error")
	return nil
}

// pushCommit pushes the commit to the remote repository
func pushCommit(t *testing.T, repoRoot string) error {
	t.Helper()

	// Get current branch
	cmd := exec.Command("git", "rev-parse", "--abbrev-ref", "HEAD")
	cmd.Dir = repoRoot
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("getting current branch: %w, output: %s", err, string(output))
	}

	branch := strings.TrimSpace(string(output))

	// Push the commit
	cmd = exec.Command("git", "push", "origin", branch)
	cmd.Dir = repoRoot
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("pushing commit: %w, output: %s", err, string(output))
	}

	t.Logf("✓ Pushed commit to branch %s", branch)
	return nil
}

// waitForWorkflowFailure polls GitHub Actions to wait for the workflow to fail
func waitForWorkflowFailure(t *testing.T, tag string, timeout time.Duration) error {
	t.Helper()

	startTime := time.Now()
	checkInterval := 30 * time.Second

	for {
		// Check if timeout exceeded
		if time.Since(startTime) > timeout {
			return fmt.Errorf("workflow did not fail within %v", timeout)
		}

		// Check workflow status using GitHub CLI
		cmd := exec.Command("gh", "run", "list",
			"--workflow=release.yml",
			"--json", "status,conclusion,headBranch",
			"--limit", "1")

		output, err := cmd.CombinedOutput()
		if err != nil {
			t.Logf("Warning: Failed to check workflow status: %v", err)
			time.Sleep(checkInterval)
			continue
		}

		// Parse output to check if workflow failed
		outputStr := string(output)

		// Check if workflow is for our tag
		if !strings.Contains(outputStr, tag) {
			t.Logf("Waiting for workflow to start for tag %s...", tag)
			time.Sleep(checkInterval)
			continue
		}

		// Check if workflow completed
		if strings.Contains(outputStr, `"status":"completed"`) {
			// Check if it failed
			if strings.Contains(outputStr, `"conclusion":"failure"`) {
				t.Logf("✓ Workflow failed as expected")
				return nil
			}
			return fmt.Errorf("workflow completed but did not fail: %s", outputStr)
		}

		t.Logf("Workflow still running, checking again in %v...", checkInterval)
		time.Sleep(checkInterval)
	}
}

// verifyNoArtifactsPublished verifies that no artifacts were published
func verifyNoArtifactsPublished(t *testing.T, tag string) error {
	t.Helper()

	// Try to get the GitHub release - it should not exist
	_, err := release.GetGitHubRelease(t, tag)
	if err == nil {
		return fmt.Errorf("GitHub release exists when it should not (workflow should have failed before creating release)")
	}

	// Verify the error is a 404 (not found)
	if !strings.Contains(err.Error(), "404") && !strings.Contains(err.Error(), "not found") {
		return fmt.Errorf("unexpected error when checking for release: %w", err)
	}

	t.Logf("✓ No GitHub release created (as expected)")

	// Verify container images were not pushed
	imageName := fmt.Sprintf("ghcr.io/actualyze-ai/kdo:%s", tag)
	if release.ImageExists(t, imageName) {
		return fmt.Errorf("container image %s exists when it should not", imageName)
	}

	t.Logf("✓ No container images pushed (as expected)")

	return nil
}

// TestBinaryBuildFailureHandling tests that the workflow fails at release stage when there's a build error
// Requirements: 1.4, 5.3, 10.3
func TestBinaryBuildFailureHandling(t *testing.T) {
	if os.Getenv("KDO_INTEGRATION") == "" {
		t.Skip("KDO_INTEGRATION not set")
	}

	// Check if GITHUB_TOKEN is set (required for GitHub API access)
	if os.Getenv("GITHUB_TOKEN") == "" {
		t.Skip("GITHUB_TOKEN not set - required for release testing")
	}

	// Define test tag
	testTag := "v0.0.1-build-fail-test"

	repoRoot := findRepoRoot(t)

	// Ensure we clean up at the end
	t.Cleanup(func() {
		// Restore the original file
		restoreBuildError(t, repoRoot)
		// Clean up the test tag
		cleanupTestRelease(t, testTag)
	})

	// Step 1: Introduce a build error
	t.Log("Step 1: Introducing build error...")
	if err := introduceBuildError(t, repoRoot); err != nil {
		t.Fatalf("Failed to introduce build error: %v", err)
	}

	// Step 2: Commit the build error
	t.Log("Step 2: Committing build error...")
	if err := commitBuildError(t, repoRoot); err != nil {
		t.Fatalf("Failed to commit build error: %v", err)
	}

	// Step 3: Push the commit
	t.Log("Step 3: Pushing commit...")
	if err := pushCommit(t, repoRoot); err != nil {
		t.Fatalf("Failed to push commit: %v", err)
	}

	// Step 4: Push test tag
	t.Log("Step 4: Creating and pushing test tag...")
	if err := createAndPushTag(t, testTag); err != nil {
		t.Fatalf("Failed to create and push tag: %v", err)
	}

	// Step 5: Wait for workflow to fail at release stage
	t.Log("Step 5: Waiting for workflow to fail at release stage...")
	if err := waitForWorkflowFailure(t, testTag, 15*time.Minute); err != nil {
		t.Fatalf("Workflow did not fail as expected: %v", err)
	}

	// Step 6: Verify no GitHub Release is created
	t.Log("Step 6: Verifying no GitHub Release is created...")
	if err := verifyNoGitHubRelease(t, testTag); err != nil {
		t.Fatalf("Unexpected GitHub Release found: %v", err)
	}

	t.Log("✓ All binary build failure verification steps passed!")
}

// introduceBuildError introduces a build error in the main package
func introduceBuildError(t *testing.T, repoRoot string) error {
	t.Helper()

	// Create a file with a build error in cmd/kdo
	buildErrorFilePath := filepath.Join(repoRoot, "cmd", "kdo", "build_error.go")

	// Create a file with a syntax error that will cause build to fail
	buildErrorCode := `package main

// This file intentionally contains a build error for testing

func buildErrorFunction() {
	// Missing closing brace will cause build error
	if true {
		println("This will cause a build error")
	// Missing closing brace here
}
`

	if err := os.WriteFile(buildErrorFilePath, []byte(buildErrorCode), 0644); err != nil {
		return fmt.Errorf("writing build error file: %w", err)
	}

	t.Logf("✓ Created build error file: %s", buildErrorFilePath)
	return nil
}

// restoreBuildError removes the build error file
func restoreBuildError(t *testing.T, repoRoot string) {
	t.Helper()

	buildErrorFilePath := filepath.Join(repoRoot, "cmd", "kdo", "build_error.go")

	// Remove the file
	if err := os.Remove(buildErrorFilePath); err != nil {
		if !os.IsNotExist(err) {
			t.Logf("Warning: Failed to remove build error file: %v", err)
		}
	} else {
		t.Logf("✓ Removed build error file")
	}

	// Reset any git changes
	cmd := exec.Command("git", "reset", "--hard", "HEAD")
	cmd.Dir = repoRoot
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Logf("Warning: Failed to reset git changes: %v, output: %s", err, string(output))
	}
}

// commitBuildError commits the build error
func commitBuildError(t *testing.T, repoRoot string) error {
	t.Helper()

	// Add the file
	cmd := exec.Command("git", "add", "cmd/kdo/build_error.go")
	cmd.Dir = repoRoot
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("adding file: %w, output: %s", err, string(output))
	}

	// Commit the file
	cmd = exec.Command("git", "commit", "-m", "test: introduce build error for binary build failure test")
	cmd.Dir = repoRoot
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("committing file: %w, output: %s", err, string(output))
	}

	t.Logf("✓ Committed build error")
	return nil
}

// verifyNoGitHubRelease verifies that no GitHub Release was created
func verifyNoGitHubRelease(t *testing.T, tag string) error {
	t.Helper()

	// Try to get the GitHub release - it should not exist
	_, err := release.GetGitHubRelease(t, tag)
	if err == nil {
		return fmt.Errorf("GitHub release exists when it should not (workflow should have failed before creating release)")
	}

	// Verify the error is a 404 (not found)
	if !strings.Contains(err.Error(), "404") && !strings.Contains(err.Error(), "not found") {
		return fmt.Errorf("unexpected error when checking for release: %w", err)
	}

	t.Logf("✓ No GitHub release created (as expected)")
	return nil
}

// TestContainerBuildFailureHandling tests that the workflow fails at docker stage when there's a Docker build error
// Requirements: 1.4, 5.3, 10.3
func TestContainerBuildFailureHandling(t *testing.T) {
	if os.Getenv("KDO_INTEGRATION") == "" {
		t.Skip("KDO_INTEGRATION not set")
	}

	// Check if GITHUB_TOKEN is set (required for GitHub API access)
	if os.Getenv("GITHUB_TOKEN") == "" {
		t.Skip("GITHUB_TOKEN not set - required for release testing")
	}

	// Define test tag
	testTag := "v0.0.1-docker-fail-test"

	repoRoot := findRepoRoot(t)

	// Ensure we clean up at the end
	t.Cleanup(func() {
		// Restore the original Dockerfile
		restoreDockerError(t, repoRoot)
		// Clean up the test tag
		cleanupTestRelease(t, testTag)
	})

	// Step 1: Introduce a Docker build error
	t.Log("Step 1: Introducing Docker build error...")
	if err := introduceDockerError(t, repoRoot); err != nil {
		t.Fatalf("Failed to introduce Docker build error: %v", err)
	}

	// Step 2: Commit the Docker error
	t.Log("Step 2: Committing Docker error...")
	if err := commitDockerError(t, repoRoot); err != nil {
		t.Fatalf("Failed to commit Docker error: %v", err)
	}

	// Step 3: Push the commit
	t.Log("Step 3: Pushing commit...")
	if err := pushCommit(t, repoRoot); err != nil {
		t.Fatalf("Failed to push commit: %v", err)
	}

	// Step 4: Push test tag
	t.Log("Step 4: Creating and pushing test tag...")
	if err := createAndPushTag(t, testTag); err != nil {
		t.Fatalf("Failed to create and push tag: %v", err)
	}

	// Step 5: Wait for workflow to fail at docker stage
	t.Log("Step 5: Waiting for workflow to fail at docker stage...")
	if err := waitForWorkflowFailure(t, testTag, 15*time.Minute); err != nil {
		t.Fatalf("Workflow did not fail as expected: %v", err)
	}

	// Step 6: Verify no container images are pushed
	t.Log("Step 6: Verifying no container images are pushed...")
	if err := verifyNoContainerImages(t, testTag); err != nil {
		t.Fatalf("Unexpected container images found: %v", err)
	}

	t.Log("✓ All container build failure verification steps passed!")
}

// introduceDockerError introduces a Docker build error in the Dockerfile
func introduceDockerError(t *testing.T, repoRoot string) error {
	t.Helper()

	// Backup the original Dockerfile
	dockerfilePath := filepath.Join(repoRoot, "docker", "Dockerfile")
	backupPath := filepath.Join(repoRoot, "docker", "Dockerfile.backup")

	// Read the original Dockerfile
	originalContent, err := os.ReadFile(dockerfilePath)
	if err != nil {
		return fmt.Errorf("reading Dockerfile: %w", err)
	}

	// Save backup
	if err := os.WriteFile(backupPath, originalContent, 0644); err != nil {
		return fmt.Errorf("creating backup: %w", err)
	}

	// Create a Dockerfile with a syntax error that will cause build to fail
	// We'll use an invalid FROM instruction
	dockerErrorContent := `# This Dockerfile intentionally contains an error for testing
FROM this-image-does-not-exist:invalid-tag

# This will fail because the base image doesn't exist
RUN echo "This will never run"

WORKDIR /app
COPY . .

CMD ["echo", "This will never run"]
`

	if err := os.WriteFile(dockerfilePath, []byte(dockerErrorContent), 0644); err != nil {
		return fmt.Errorf("writing Docker error file: %w", err)
	}

	t.Logf("✓ Introduced Docker build error in Dockerfile")
	return nil
}

// restoreDockerError restores the original Dockerfile
func restoreDockerError(t *testing.T, repoRoot string) {
	t.Helper()

	dockerfilePath := filepath.Join(repoRoot, "docker", "Dockerfile")
	backupPath := filepath.Join(repoRoot, "docker", "Dockerfile.backup")

	// Check if backup exists
	if _, err := os.Stat(backupPath); err == nil {
		// Restore from backup
		backupContent, err := os.ReadFile(backupPath)
		if err != nil {
			t.Logf("Warning: Failed to read backup Dockerfile: %v", err)
		} else {
			if err := os.WriteFile(dockerfilePath, backupContent, 0644); err != nil {
				t.Logf("Warning: Failed to restore Dockerfile: %v", err)
			} else {
				t.Logf("✓ Restored original Dockerfile")
			}
		}

		// Remove backup file
		if err := os.Remove(backupPath); err != nil {
			t.Logf("Warning: Failed to remove backup file: %v", err)
		}
	}

	// Reset any git changes
	cmd := exec.Command("git", "reset", "--hard", "HEAD")
	cmd.Dir = repoRoot
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Logf("Warning: Failed to reset git changes: %v, output: %s", err, string(output))
	}
}

// commitDockerError commits the Docker error
func commitDockerError(t *testing.T, repoRoot string) error {
	t.Helper()

	// Add the file
	cmd := exec.Command("git", "add", "docker/Dockerfile")
	cmd.Dir = repoRoot
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("adding file: %w, output: %s", err, string(output))
	}

	// Commit the file
	cmd = exec.Command("git", "commit", "-m", "test: introduce Docker error for container build failure test")
	cmd.Dir = repoRoot
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("committing file: %w, output: %s", err, string(output))
	}

	t.Logf("✓ Committed Docker error")
	return nil
}

// verifyNoContainerImages verifies that no container images were pushed
func verifyNoContainerImages(t *testing.T, tag string) error {
	t.Helper()

	// Verify container images were not pushed
	imageName := fmt.Sprintf("ghcr.io/actualyze-ai/kdo:%s", tag)
	if release.ImageExists(t, imageName) {
		return fmt.Errorf("container image %s exists when it should not (workflow should have failed before pushing images)", imageName)
	}

	t.Logf("✓ No container images pushed (as expected)")
	return nil
}

// cleanupTestRelease removes the test tag and GitHub release
func cleanupTestRelease(t *testing.T, tag string) {
	t.Helper()

	t.Logf("Cleaning up test release %s...", tag)

	repoRoot := findRepoRoot(t)

	// Delete GitHub release using gh CLI
	cmd := exec.Command("gh", "release", "delete", tag, "--yes", "--cleanup-tag")
	cmd.Dir = repoRoot
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Logf("Warning: Failed to delete GitHub release: %v, output: %s", err, string(output))
	} else {
		t.Logf("✓ Deleted GitHub release %s", tag)
	}

	// Delete local tag
	cmd = exec.Command("git", "tag", "-d", tag)
	cmd.Dir = repoRoot
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Logf("Warning: Failed to delete local tag: %v, output: %s", err, string(output))
	} else {
		t.Logf("✓ Deleted local tag %s", tag)
	}

	// Delete remote tag (if it still exists)
	cmd = exec.Command("git", "push", "origin", fmt.Sprintf(":refs/tags/%s", tag))
	cmd.Dir = repoRoot
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Logf("Warning: Failed to delete remote tag: %v, output: %s", err, string(output))
	} else {
		t.Logf("✓ Deleted remote tag %s", tag)
	}

	t.Logf("✓ Cleanup complete")
}
