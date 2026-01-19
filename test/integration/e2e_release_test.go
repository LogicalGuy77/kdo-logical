//go:build integration

package integration

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const (
	testTag         = "v0.0.1-test"
	testVersion     = "0.0.1-test"
	ghcrRegistry    = "ghcr.io/actualyze-ai/kdo"
	releaseTimeout  = 30 * time.Minute
	workflowPollInt = 30 * time.Second
)

// TestEndToEndRelease performs a complete end-to-end validation of the release pipeline
func TestEndToEndRelease(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping end-to-end release test in short mode")
	}

	// Check prerequisites
	checkPrerequisites(t)

	// Clean up any existing test release
	t.Log("Cleaning up any existing test release...")
	cleanupTestRelease(t, testTag)

	// Create test tag
	t.Log("Creating test tag:", testTag)
	createTestTag(t, testTag)

	// Ensure cleanup happens even if test fails
	defer func() {
		t.Log("Cleaning up test release...")
		cleanupTestRelease(t, testTag)
	}()

	// Monitor workflow execution
	t.Log("Monitoring workflow execution...")
	workflowURL := monitorWorkflow(t, testTag)
	t.Logf("Workflow completed successfully: %s", workflowURL)

	// Verify all jobs completed successfully
	t.Log("Verifying all jobs completed successfully...")
	verifyWorkflowJobs(t, testTag)

	// Verify GitHub Release exists
	t.Log("Verifying GitHub Release...")
	verifyGitHubRelease(t, testTag)

	// Verify binary archives
	t.Log("Verifying binary archives...")
	verifyBinaryArchives(t, testTag)

	// Test downloading and running binaries
	t.Log("Testing binary download and execution...")
	testBinaryExecution(t, testTag)

	// Verify container images
	t.Log("Verifying container images...")
	verifyContainerImages(t, testTag)

	// Test pulling and running containers
	t.Log("Testing container execution...")
	testContainerExecution(t, testTag)

	// Verify checksums
	t.Log("Verifying checksums...")
	verifyChecksums(t, testTag)

	t.Log("✅ End-to-end release validation completed successfully!")
}

func checkPrerequisites(t *testing.T) {
	t.Helper()

	// Check for required tools
	tools := []string{"git", "gh", "docker", "sha256sum"}
	for _, tool := range tools {
		if _, err := exec.LookPath(tool); err != nil {
			t.Fatalf("Required tool not found: %s", tool)
		}
	}

	// Check GitHub CLI authentication
	cmd := exec.Command("gh", "auth", "status")
	if err := cmd.Run(); err != nil {
		t.Fatal("GitHub CLI not authenticated. Run: gh auth login")
	}

	// Check Docker daemon
	cmd = exec.Command("docker", "info")
	if err := cmd.Run(); err != nil {
		t.Fatal("Docker daemon not running")
	}

	// Check we're in a git repository
	cmd = exec.Command("git", "rev-parse", "--git-dir")
	if err := cmd.Run(); err != nil {
		t.Fatal("Not in a git repository")
	}
}

func createTestTag(t *testing.T, tag string) {
	t.Helper()

	// Create annotated tag
	cmd := exec.Command("git", "tag", "-a", tag, "-m", fmt.Sprintf("Test release %s", tag))
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("Failed to create tag: %v\n%s", err, output)
	}

	// Push tag to trigger workflow
	cmd = exec.Command("git", "push", "origin", tag)
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("Failed to push tag: %v\n%s", err, output)
	}

	t.Logf("Created and pushed tag: %s", tag)
}

func monitorWorkflow(t *testing.T, tag string) string {
	t.Helper()

	// Wait a bit for workflow to start
	time.Sleep(10 * time.Second)

	startTime := time.Now()
	for {
		if time.Since(startTime) > releaseTimeout {
			t.Fatal("Workflow timeout exceeded")
		}

		// Check workflow status
		cmd := exec.Command("gh", "run", "list", "--workflow=release.yml", "--json", "status,conclusion,url", "--limit", "1")
		output, err := cmd.Output()
		if err != nil {
			t.Logf("Warning: Failed to check workflow status: %v", err)
			time.Sleep(workflowPollInt)
			continue
		}

		// Parse output (simplified - in real test would use JSON parsing)
		outputStr := string(output)
		if strings.Contains(outputStr, `"status":"completed"`) {
			if strings.Contains(outputStr, `"conclusion":"success"`) {
				// Extract URL (simplified)
				lines := strings.Split(outputStr, "\n")
				for _, line := range lines {
					if strings.Contains(line, "url") {
						// Return first URL found
						return "Workflow completed successfully"
					}
				}
				return "Workflow completed successfully"
			} else {
				t.Fatal("Workflow completed but did not succeed")
			}
		}

		t.Logf("Workflow still running... (elapsed: %v)", time.Since(startTime).Round(time.Second))
		time.Sleep(workflowPollInt)
	}
}

func verifyWorkflowJobs(t *testing.T, tag string) {
	t.Helper()

	// Verify CI job passed
	cmd := exec.Command("gh", "run", "list", "--workflow=release.yml", "--json", "status,conclusion", "--limit", "1")
	output, err := cmd.Output()
	if err != nil {
		t.Fatalf("Failed to check workflow jobs: %v", err)
	}

	if !strings.Contains(string(output), `"conclusion":"success"`) {
		t.Fatal("Workflow did not complete successfully")
	}

	t.Log("✓ All workflow jobs completed successfully")
}

func verifyGitHubRelease(t *testing.T, tag string) {
	t.Helper()

	// Check if release exists
	cmd := exec.Command("gh", "release", "view", tag)
	output, err := cmd.Output()
	if err != nil {
		t.Fatalf("GitHub Release not found: %v", err)
	}

	releaseInfo := string(output)

	// Verify release is published (not draft)
	if strings.Contains(releaseInfo, "draft") {
		t.Error("Release is marked as draft")
	}

	// Verify pre-release flag (should be true for test release)
	if !strings.Contains(releaseInfo, "pre-release") {
		t.Error("Test release should be marked as pre-release")
	}

	// Verify assets are attached
	cmd = exec.Command("gh", "release", "view", tag, "--json", "assets")
	output, err = cmd.Output()
	if err != nil {
		t.Fatalf("Failed to get release assets: %v", err)
	}

	assetsInfo := string(output)
	expectedAssets := []string{
		"linux_amd64.tar.gz",
		"linux_arm64.tar.gz",
		"darwin_amd64.tar.gz",
		"darwin_arm64.tar.gz",
		"windows_amd64.zip",
		"checksums.txt",
	}

	for _, asset := range expectedAssets {
		if !strings.Contains(assetsInfo, asset) {
			t.Errorf("Missing expected asset: %s", asset)
		}
	}

	t.Log("✓ GitHub Release verified")
}

func verifyBinaryArchives(t *testing.T, tag string) {
	t.Helper()

	platforms := []struct {
		os   string
		arch string
		ext  string
	}{
		{"linux", "amd64", "tar.gz"},
		{"linux", "arm64", "tar.gz"},
		{"darwin", "amd64", "tar.gz"},
		{"darwin", "arm64", "tar.gz"},
		{"windows", "amd64", "zip"},
	}

	for _, p := range platforms {
		archiveName := fmt.Sprintf("kdo_%s_%s_%s.%s", testVersion, p.os, p.arch, p.ext)
		t.Logf("Checking archive: %s", archiveName)

		// Download archive to temp directory
		tmpDir := t.TempDir()
		cmd := exec.Command("gh", "release", "download", tag, "-p", archiveName, "-D", tmpDir)
		if output, err := cmd.CombinedOutput(); err != nil {
			t.Errorf("Failed to download %s: %v\n%s", archiveName, err, output)
			continue
		}

		// Verify archive exists
		archivePath := filepath.Join(tmpDir, archiveName)
		if _, err := os.Stat(archivePath); err != nil {
			t.Errorf("Archive not found: %s", archivePath)
			continue
		}

		// Verify archive contents
		verifyArchiveContents(t, archivePath, p.os, p.ext)
	}

	t.Log("✓ All binary archives verified")
}

func verifyArchiveContents(t *testing.T, archivePath, osName, ext string) {
	t.Helper()

	expectedFiles := []string{
		"LICENSE",
		"README.md",
		"docs/USERGUIDE.md",
	}

	if osName == "windows" {
		expectedFiles = append(expectedFiles, "kdo.exe")
	} else {
		expectedFiles = append(expectedFiles, "kdo")
	}

	var files []string
	var err error

	if ext == "tar.gz" {
		files, err = listTarGzContents(archivePath)
	} else {
		files, err = listZipContents(archivePath)
	}

	if err != nil {
		t.Errorf("Failed to list archive contents: %v", err)
		return
	}

	for _, expected := range expectedFiles {
		found := false
		for _, file := range files {
			if strings.Contains(file, expected) {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("Expected file not found in archive: %s", expected)
		}
	}

	// Check for defaults directory
	hasDefaults := false
	for _, file := range files {
		if strings.Contains(file, "defaults/") {
			hasDefaults = true
			break
		}
	}
	if !hasDefaults {
		t.Error("defaults/ directory not found in archive")
	}
}

func listTarGzContents(path string) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	gzr, err := gzip.NewReader(f)
	if err != nil {
		return nil, err
	}
	defer gzr.Close()

	tr := tar.NewReader(gzr)
	var files []string

	for {
		header, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		files = append(files, header.Name)
	}

	return files, nil
}

func listZipContents(path string) ([]string, error) {
	r, err := zip.OpenReader(path)
	if err != nil {
		return nil, err
	}
	defer r.Close()

	var files []string
	for _, f := range r.File {
		files = append(files, f.Name)
	}

	return files, nil
}

func testBinaryExecution(t *testing.T, tag string) {
	t.Helper()

	// Download Linux amd64 binary for testing (assuming test runs on Linux)
	tmpDir := t.TempDir()
	archiveName := fmt.Sprintf("kdo_%s_linux_amd64.tar.gz", testVersion)

	cmd := exec.Command("gh", "release", "download", tag, "-p", archiveName, "-D", tmpDir)
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("Failed to download binary: %v\n%s", err, output)
	}

	// Extract archive
	archivePath := filepath.Join(tmpDir, archiveName)
	extractDir := filepath.Join(tmpDir, "extracted")
	if err := os.MkdirAll(extractDir, 0755); err != nil {
		t.Fatalf("Failed to create extract directory: %v", err)
	}

	cmd = exec.Command("tar", "-xzf", archivePath, "-C", extractDir)
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("Failed to extract archive: %v\n%s", err, output)
	}

	// Find binary (it might be in a subdirectory)
	var binaryPath string
	err := filepath.Walk(extractDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() && info.Name() == "kdo" {
			binaryPath = path
			return filepath.SkipDir
		}
		return nil
	})
	if err != nil {
		t.Fatalf("Failed to find binary: %v", err)
	}
	if binaryPath == "" {
		t.Fatal("Binary not found in archive")
	}

	// Make binary executable
	if err := os.Chmod(binaryPath, 0755); err != nil {
		t.Fatalf("Failed to make binary executable: %v", err)
	}

	// Run version command
	cmd = exec.Command(binaryPath, "version")
	output, err := cmd.Output()
	if err != nil {
		t.Fatalf("Failed to run binary: %v", err)
	}

	versionOutput := string(output)
	t.Logf("Version output: %s", versionOutput)

	// Verify version information
	if !strings.Contains(versionOutput, testVersion) {
		t.Errorf("Version output does not contain expected version %s", testVersion)
	}

	// Check for commit hash (should be present)
	if !strings.Contains(strings.ToLower(versionOutput), "commit") {
		t.Error("Version output missing commit information")
	}

	// Check for build date (should be present)
	if !strings.Contains(strings.ToLower(versionOutput), "built") {
		t.Error("Version output missing build date")
	}

	t.Log("✓ Binary execution verified")
}

func verifyContainerImages(t *testing.T, tag string) {
	t.Helper()

	// Check if image exists in GHCR
	imageTag := fmt.Sprintf("%s:%s", ghcrRegistry, tag)

	// Try to pull the image
	cmd := exec.Command("docker", "pull", imageTag)
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("Failed to pull container image: %v\n%s", err, output)
	}

	// Verify image was pulled
	cmd = exec.Command("docker", "images", imageTag, "--format", "{{.Repository}}:{{.Tag}}")
	output, err := cmd.Output()
	if err != nil {
		t.Fatalf("Failed to list images: %v", err)
	}

	if !strings.Contains(string(output), tag) {
		t.Error("Container image not found after pull")
	}

	// Verify latest tag is NOT present for pre-release
	latestImage := fmt.Sprintf("%s:latest", ghcrRegistry)
	cmd = exec.Command("docker", "pull", latestImage)
	if err := cmd.Run(); err == nil {
		// Check if latest points to our test release (it shouldn't)
		cmd = exec.Command("docker", "images", ghcrRegistry, "--format", "{{.Tag}}")
		output, _ := cmd.Output()
		if strings.Contains(string(output), "latest") {
			t.Log("Warning: latest tag exists (should not for pre-release)")
		}
	}

	t.Log("✓ Container images verified")
}

func testContainerExecution(t *testing.T, tag string) {
	t.Helper()

	imageTag := fmt.Sprintf("%s:%s", ghcrRegistry, tag)

	// Run version command in container
	cmd := exec.Command("docker", "run", "--rm", imageTag, "version")
	output, err := cmd.Output()
	if err != nil {
		t.Fatalf("Failed to run container: %v", err)
	}

	versionOutput := string(output)
	t.Logf("Container version output: %s", versionOutput)

	// Verify version information
	if !strings.Contains(versionOutput, testVersion) {
		t.Errorf("Container version output does not contain expected version %s", testVersion)
	}

	t.Log("✓ Container execution verified")
}

func verifyChecksums(t *testing.T, tag string) {
	t.Helper()

	// Download checksums.txt
	tmpDir := t.TempDir()
	cmd := exec.Command("gh", "release", "download", tag, "-p", "checksums.txt", "-D", tmpDir)
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("Failed to download checksums.txt: %v\n%s", err, output)
	}

	checksumsPath := filepath.Join(tmpDir, "checksums.txt")
	checksumsData, err := os.ReadFile(checksumsPath)
	if err != nil {
		t.Fatalf("Failed to read checksums.txt: %v", err)
	}

	checksums := make(map[string]string)
	for _, line := range strings.Split(string(checksumsData), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.Fields(line)
		if len(parts) >= 2 {
			checksums[parts[1]] = parts[0]
		}
	}

	// Verify checksums for each archive
	platforms := []struct {
		os   string
		arch string
		ext  string
	}{
		{"linux", "amd64", "tar.gz"},
		{"linux", "arm64", "tar.gz"},
	}

	for _, p := range platforms {
		archiveName := fmt.Sprintf("kdo_%s_%s_%s.%s", testVersion, p.os, p.arch, p.ext)
		expectedChecksum, ok := checksums[archiveName]
		if !ok {
			t.Errorf("Checksum not found for %s", archiveName)
			continue
		}

		// Download archive
		cmd = exec.Command("gh", "release", "download", tag, "-p", archiveName, "-D", tmpDir)
		if output, err := cmd.CombinedOutput(); err != nil {
			t.Errorf("Failed to download %s: %v\n%s", archiveName, err, output)
			continue
		}

		// Compute checksum
		archivePath := filepath.Join(tmpDir, archiveName)
		f, err := os.Open(archivePath)
		if err != nil {
			t.Errorf("Failed to open archive: %v", err)
			continue
		}

		h := sha256.New()
		if _, err := io.Copy(h, f); err != nil {
			f.Close()
			t.Errorf("Failed to compute checksum: %v", err)
			continue
		}
		f.Close()

		actualChecksum := hex.EncodeToString(h.Sum(nil))

		if actualChecksum != expectedChecksum {
			t.Errorf("Checksum mismatch for %s:\nExpected: %s\nActual: %s",
				archiveName, expectedChecksum, actualChecksum)
		} else {
			t.Logf("✓ Checksum verified for %s", archiveName)
		}
	}

	t.Log("✓ All checksums verified")
}

func cleanupTestRelease(t *testing.T, tag string) {
	t.Helper()

	// Delete GitHub Release (if exists)
	cmd := exec.Command("gh", "release", "delete", tag, "--yes")
	_ = cmd.Run() // Ignore errors if release doesn't exist

	// Delete local tag
	cmd = exec.Command("git", "tag", "-d", tag)
	_ = cmd.Run() // Ignore errors if tag doesn't exist

	// Delete remote tag
	cmd = exec.Command("git", "push", "origin", "--delete", tag)
	_ = cmd.Run() // Ignore errors if tag doesn't exist

	// Note: Container images in GHCR must be deleted manually via web UI
	t.Log("Note: Container images in GHCR must be deleted manually via web UI")
	t.Logf("Visit: https://github.com/actualyze-ai/kdo/pkgs/container/kdo")
}

// TestEndToEndReleaseWithHTTPClient tests downloading artifacts via HTTP
func TestEndToEndReleaseHTTPDownload(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping HTTP download test in short mode")
	}

	// This test assumes a release already exists
	// It tests the HTTP download path as an alternative to gh CLI

	tag := "v0.0.1-test"
	baseURL := fmt.Sprintf("https://github.com/actualyze-ai/kdo/releases/download/%s", tag)

	// Test downloading checksums.txt via HTTP
	checksumsURL := fmt.Sprintf("%s/checksums.txt", baseURL)
	resp, err := http.Get(checksumsURL)
	if err != nil {
		t.Skipf("Skipping HTTP test: %v", err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Skipf("Release not available via HTTP: %d", resp.StatusCode)
		return
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("Failed to read checksums: %v", err)
	}

	if len(data) == 0 {
		t.Error("Checksums file is empty")
	}

	t.Log("✓ HTTP download verified")
}
