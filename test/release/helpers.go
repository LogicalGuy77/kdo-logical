//go:build integration

package release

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

// ReleaseArtifact represents a release artifact with metadata
type ReleaseArtifact struct {
	Name     string
	URL      string
	Platform string
	Arch     string
	Format   string
}

// Platform represents a target platform for binary builds
type Platform struct {
	OS   string
	Arch string
}

// DownloadArtifact downloads a release artifact from the given URL
func DownloadArtifact(t *testing.T, url string, destPath string) error {
	t.Helper()

	client := &http.Client{
		Timeout: 5 * time.Minute,
	}

	resp, err := client.Get(url)
	if err != nil {
		return fmt.Errorf("downloading artifact: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download failed with status: %d", resp.StatusCode)
	}

	out, err := os.Create(destPath)
	if err != nil {
		return fmt.Errorf("creating destination file: %w", err)
	}
	defer out.Close()

	_, err = io.Copy(out, resp.Body)
	if err != nil {
		return fmt.Errorf("writing artifact to file: %w", err)
	}

	return nil
}

// ExtractTarGz extracts a tar.gz archive to the specified directory
func ExtractTarGz(t *testing.T, archivePath string, destDir string) error {
	t.Helper()

	file, err := os.Open(archivePath)
	if err != nil {
		return fmt.Errorf("opening archive: %w", err)
	}
	defer file.Close()

	gzr, err := gzip.NewReader(file)
	if err != nil {
		return fmt.Errorf("creating gzip reader: %w", err)
	}
	defer gzr.Close()

	tr := tar.NewReader(gzr)

	for {
		header, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("reading tar header: %w", err)
		}

		target := filepath.Join(destDir, header.Name)

		switch header.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(target, 0755); err != nil {
				return fmt.Errorf("creating directory: %w", err)
			}
		case tar.TypeReg:
			if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
				return fmt.Errorf("creating parent directory: %w", err)
			}

			outFile, err := os.OpenFile(target, os.O_CREATE|os.O_RDWR, os.FileMode(header.Mode))
			if err != nil {
				return fmt.Errorf("creating file: %w", err)
			}

			if _, err := io.Copy(outFile, tr); err != nil {
				outFile.Close()
				return fmt.Errorf("writing file: %w", err)
			}
			outFile.Close()
		}
	}

	return nil
}

// ExtractZip extracts a zip archive to the specified directory
func ExtractZip(t *testing.T, archivePath string, destDir string) error {
	t.Helper()

	r, err := zip.OpenReader(archivePath)
	if err != nil {
		return fmt.Errorf("opening zip archive: %w", err)
	}
	defer r.Close()

	for _, f := range r.File {
		fpath := filepath.Join(destDir, f.Name)

		if f.FileInfo().IsDir() {
			if err := os.MkdirAll(fpath, os.ModePerm); err != nil {
				return fmt.Errorf("creating directory: %w", err)
			}
			continue
		}

		if err := os.MkdirAll(filepath.Dir(fpath), os.ModePerm); err != nil {
			return fmt.Errorf("creating parent directory: %w", err)
		}

		outFile, err := os.OpenFile(fpath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, f.Mode())
		if err != nil {
			return fmt.Errorf("creating file: %w", err)
		}

		rc, err := f.Open()
		if err != nil {
			outFile.Close()
			return fmt.Errorf("opening file in archive: %w", err)
		}

		_, err = io.Copy(outFile, rc)
		rc.Close()
		outFile.Close()

		if err != nil {
			return fmt.Errorf("writing file: %w", err)
		}
	}

	return nil
}

// ExtractArchive extracts an archive based on its format
func ExtractArchive(t *testing.T, archivePath string, destDir string) error {
	t.Helper()

	if strings.HasSuffix(archivePath, ".tar.gz") {
		return ExtractTarGz(t, archivePath, destDir)
	} else if strings.HasSuffix(archivePath, ".zip") {
		return ExtractZip(t, archivePath, destDir)
	}

	return fmt.Errorf("unsupported archive format: %s", archivePath)
}

// RunBinary executes a binary with the given arguments and returns the output
func RunBinary(t *testing.T, binaryPath string, args ...string) (string, error) {
	t.Helper()

	// Make binary executable on Unix systems
	if err := os.Chmod(binaryPath, 0755); err != nil {
		return "", fmt.Errorf("making binary executable: %w", err)
	}

	cmd := exec.Command(binaryPath, args...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return string(output), fmt.Errorf("running binary: %w", err)
	}

	return string(output), nil
}

// ComputeSHA256 computes the SHA256 checksum of a file
func ComputeSHA256(t *testing.T, filePath string) (string, error) {
	t.Helper()

	file, err := os.Open(filePath)
	if err != nil {
		return "", fmt.Errorf("opening file: %w", err)
	}
	defer file.Close()

	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		return "", fmt.Errorf("computing hash: %w", err)
	}

	return hex.EncodeToString(hash.Sum(nil)), nil
}

// ParseChecksums parses a checksums.txt file and returns a map of filename to checksum
func ParseChecksums(t *testing.T, checksumsPath string) (map[string]string, error) {
	t.Helper()

	content, err := os.ReadFile(checksumsPath)
	if err != nil {
		return nil, fmt.Errorf("reading checksums file: %w", err)
	}

	checksums := make(map[string]string)
	lines := strings.Split(string(content), "\n")

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		parts := strings.Fields(line)
		if len(parts) != 2 {
			continue
		}

		checksum := parts[0]
		filename := parts[1]

		checksums[filename] = checksum
	}

	return checksums, nil
}

// ImageExists checks if a container image exists and is accessible
func ImageExists(t *testing.T, imageName string) bool {
	t.Helper()

	cmd := exec.Command("docker", "manifest", "inspect", imageName)
	err := cmd.Run()
	return err == nil
}

// PullImage pulls a container image
func PullImage(t *testing.T, imageName string) error {
	t.Helper()

	cmd := exec.Command("docker", "pull", imageName)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("pulling image: %w, output: %s", err, string(output))
	}

	return nil
}

// RunContainer runs a container with the given image and command
func RunContainer(t *testing.T, imageName string, args ...string) (string, error) {
	t.Helper()

	cmdArgs := append([]string{"run", "--rm", imageName}, args...)
	cmd := exec.Command("docker", cmdArgs...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return string(output), fmt.Errorf("running container: %w", err)
	}

	return string(output), nil
}

// GetImagePlatforms returns the platforms supported by a multi-arch image
func GetImagePlatforms(t *testing.T, imageName string) ([]string, error) {
	t.Helper()

	cmd := exec.Command("docker", "manifest", "inspect", imageName)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("inspecting manifest: %w", err)
	}

	// Parse the manifest to extract platforms
	// This is a simplified version - in production you'd parse the JSON properly
	platforms := []string{}
	lines := strings.Split(string(output), "\n")
	for _, line := range lines {
		if strings.Contains(line, "\"platform\"") {
			// Extract platform info from JSON
			// For now, we'll just check if common platforms are mentioned
			if strings.Contains(string(output), "linux/amd64") && !contains(platforms, "linux/amd64") {
				platforms = append(platforms, "linux/amd64")
			}
			if strings.Contains(string(output), "linux/arm64") && !contains(platforms, "linux/arm64") {
				platforms = append(platforms, "linux/arm64")
			}
		}
	}

	return platforms, nil
}

// contains checks if a string slice contains a specific string
func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

// CreateTempDir creates a temporary directory for testing
func CreateTempDir(t *testing.T) string {
	t.Helper()

	dir, err := os.MkdirTemp("", "kdo-release-test-*")
	if err != nil {
		t.Fatalf("creating temp dir: %v", err)
	}

	t.Cleanup(func() {
		os.RemoveAll(dir)
	})

	return dir
}

// GitHubRelease represents a GitHub Release
type GitHubRelease struct {
	Name        string
	TagName     string
	Draft       bool
	Prerelease  bool
	CreatedAt   string
	PublishedAt string
	Assets      []GitHubAsset
}

// GitHubAsset represents a release asset
type GitHubAsset struct {
	Name        string
	URL         string
	Size        int64
	ContentType string
}

// GetGitHubRelease fetches release information from GitHub API
func GetGitHubRelease(t *testing.T, tag string) (*GitHubRelease, error) {
	t.Helper()

	// Get GitHub token from environment
	token := os.Getenv("GITHUB_TOKEN")
	if token == "" {
		return nil, fmt.Errorf("GITHUB_TOKEN not set")
	}

	// Construct API URL
	// Format: https://api.github.com/repos/{owner}/{repo}/releases/tags/{tag}
	owner := "actualyze-ai"
	repo := "kdo"
	url := fmt.Sprintf("https://api.github.com/repos/%s/%s/releases/tags/%s", owner, repo, tag)

	// Create HTTP client
	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	// Create request
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}

	// Add authentication header
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", token))
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")

	// Execute request
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("executing request: %w", err)
	}
	defer resp.Body.Close()

	// Check status code
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("GitHub API returned status %d: %s", resp.StatusCode, string(body))
	}

	// Read response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading response: %w", err)
	}

	// Parse JSON response manually (simple parsing without external dependencies)
	release := &GitHubRelease{}

	// Extract name
	if nameStart := strings.Index(string(body), `"name":`); nameStart != -1 {
		nameStart += 8 // Skip `"name":"`
		nameEnd := strings.Index(string(body[nameStart:]), `"`)
		if nameEnd != -1 {
			release.Name = string(body[nameStart : nameStart+nameEnd])
		}
	}

	// Extract tag_name
	if tagStart := strings.Index(string(body), `"tag_name":`); tagStart != -1 {
		tagStart += 12 // Skip `"tag_name":"`
		tagEnd := strings.Index(string(body[tagStart:]), `"`)
		if tagEnd != -1 {
			release.TagName = string(body[tagStart : tagStart+tagEnd])
		}
	}

	// Extract draft
	if strings.Contains(string(body), `"draft":true`) {
		release.Draft = true
	}

	// Extract prerelease
	if strings.Contains(string(body), `"prerelease":true`) {
		release.Prerelease = true
	}

	// Extract created_at
	if createdStart := strings.Index(string(body), `"created_at":`); createdStart != -1 {
		createdStart += 14 // Skip `"created_at":"`
		createdEnd := strings.Index(string(body[createdStart:]), `"`)
		if createdEnd != -1 {
			release.CreatedAt = string(body[createdStart : createdStart+createdEnd])
		}
	}

	// Extract published_at
	if publishedStart := strings.Index(string(body), `"published_at":`); publishedStart != -1 {
		publishedStart += 16 // Skip `"published_at":"`
		publishedEnd := strings.Index(string(body[publishedStart:]), `"`)
		if publishedEnd != -1 {
			release.PublishedAt = string(body[publishedStart : publishedStart+publishedEnd])
		}
	}

	// Extract assets (simplified - just count and get names)
	assetsStart := strings.Index(string(body), `"assets":[`)
	if assetsStart != -1 {
		assetsSection := string(body[assetsStart:])

		// Count assets by counting "name" fields within assets array
		assetCount := 0
		searchPos := 0
		for {
			namePos := strings.Index(assetsSection[searchPos:], `"name":"`)
			if namePos == -1 {
				break
			}

			// Check if we're still in the assets array
			assetsEndPos := strings.Index(assetsSection, `]`)
			if assetsEndPos != -1 && searchPos+namePos > assetsEndPos {
				break
			}

			namePos += searchPos + 8 // Skip `"name":"`
			nameEnd := strings.Index(assetsSection[namePos:], `"`)
			if nameEnd != -1 {
				assetName := assetsSection[namePos : namePos+nameEnd]
				release.Assets = append(release.Assets, GitHubAsset{
					Name: assetName,
				})
				assetCount++
			}

			searchPos = namePos + nameEnd + 1
		}
	}

	return release, nil
}

// ListGitHubReleaseAssets lists all assets for a GitHub Release
func ListGitHubReleaseAssets(t *testing.T, tag string) ([]string, error) {
	t.Helper()

	release, err := GetGitHubRelease(t, tag)
	if err != nil {
		return nil, err
	}

	assetNames := make([]string, len(release.Assets))
	for i, asset := range release.Assets {
		assetNames[i] = asset.Name
	}

	return assetNames, nil
}
