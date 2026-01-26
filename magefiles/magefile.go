//go:build mage

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/magefile/mage/mg"
	"github.com/magefile/mage/sh"
)

const (
	golangciLintVersion = "v2.8.0"
	goreleaserVersion   = "v2.5.1"
)

// Default target when running `mage` without arguments.
var Default = Build.Binary

// ============================================================================
// Build Namespace - Binary compilation targets
// ============================================================================

type Build mg.Namespace

// Binary compiles the kdo binary for the current OS/architecture.
func (Build) Binary() error {
	fmt.Println("Building kdo for", runtime.GOOS, runtime.GOARCH)
	return buildBinary(runtime.GOOS, runtime.GOARCH)
}

// All compiles kdo for all supported platforms (linux/darwin/windows, amd64/arm64).
func (Build) All() error {
	platforms := []struct{ os, arch string }{
		{"linux", "amd64"},
		{"linux", "arm64"},
		{"darwin", "amd64"},
		{"darwin", "arm64"},
		{"windows", "amd64"},
	}
	for _, p := range platforms {
		fmt.Printf("Building kdo for %s/%s\n", p.os, p.arch)
		if err := buildBinary(p.os, p.arch); err != nil {
			return err
		}
	}
	return nil
}

// Clean removes build artifacts (bin/, coverage files).
func (Build) Clean() error {
	fmt.Println("Cleaning build artifacts...")

	if err := os.RemoveAll("bin"); err != nil {
		return fmt.Errorf("removing bin directory: %w", err)
	}

	for _, f := range []string{"coverage.out", "coverage.html", "coverage-mage.out"} {
		if err := os.Remove(f); err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("removing %s: %w", f, err)
		}
	}

	fmt.Println("Clean complete")
	return nil
}

// ============================================================================
// Test Namespace - Testing targets
// ============================================================================

type Test mg.Namespace

// Unit runs unit tests with race detection (includes magefiles tests).
func (Test) Unit() error {
	fmt.Println("Running unit tests with race detection...")
	args := append([]string{"test"}, raceFlag()...)
	args = append(args, "-v", "./...")
	if err := sh.RunWith(goEnv(), "go", args...); err != nil {
		return err
	}
	fmt.Println("Running magefiles tests...")
	args = append([]string{"test"}, raceFlag()...)
	args = append(args, "-v", "-tags=mage", "./magefiles/...")
	return sh.RunWith(goEnv(), "go", args...)
}

// Integration runs integration tests (requires KDO_INTEGRATION=1).
func (Test) Integration() error {
	if os.Getenv("KDO_INTEGRATION") == "" {
		fmt.Println("KDO_INTEGRATION not set; skipping integration tests.")
		return nil
	}
	fmt.Println("Running integration tests...")
	args := append([]string{"test"}, raceFlag()...)
	args = append(args, "-tags=integration", "-v", "./test/integration/...")
	return sh.RunWith(goEnv(), "go", args...)
}

// Property runs property-based tests using gopter.
func (Test) Property() error {
	fmt.Println("Running property-based tests...")
	args := append([]string{"test"}, raceFlag()...)
	args = append(args, "-tags=property", "-v", "./...")
	if err := sh.RunWith(goEnv(), "go", args...); err != nil {
		return err
	}
	args = append([]string{"test"}, raceFlag()...)
	args = append(args, "-tags=mage,property", "-v", "./magefiles/...")
	return sh.RunWith(goEnv(), "go", args...)
}

// Coverage runs tests and generates HTML coverage report.
func (Test) Coverage() error {
	fmt.Println("Running tests with coverage...")
	args := append([]string{"test"}, raceFlag()...)
	args = append(args, "-coverprofile=coverage.out", "./...")
	if err := sh.RunWith(goEnv(), "go", args...); err != nil {
		return err
	}
	args = append([]string{"test"}, raceFlag()...)
	args = append(args, "-coverprofile=coverage-mage.out", "-tags=mage", "./magefiles/...")
	if err := sh.RunWith(goEnv(), "go", args...); err != nil {
		return err
	}
	fmt.Println("Generating HTML coverage report...")
	return sh.RunWith(goEnv(), "go", "tool", "cover", "-html=coverage.out", "-o", "coverage.html")
}

// All runs all test types: unit, integration, and property-based tests.
func (Test) All() error {
	fmt.Println("Running all tests...")
	mg.SerialDeps(Test.Unit, Test.Integration, Test.Property)
	fmt.Println("All tests complete")
	return nil
}

// Container runs container command tests (requires OPENROUTER_API_KEY).
func (Test) Container() error {
	if os.Getenv("KDO_INTEGRATION") == "" {
		return fmt.Errorf("KDO_INTEGRATION required for container tests")
	}
	if os.Getenv("OPENROUTER_API_KEY") == "" {
		return fmt.Errorf("OPENROUTER_API_KEY required for container tests")
	}
	fmt.Println("Running container command tests...")
	mg.Deps(Docker.BuildProd)
	return sh.RunWith(goEnv(), "go", "test", "-v", "-tags=integration", "-timeout=30m",
		"-run=TestContainerCommands", "./test/integration/...")
}

// ============================================================================
// Lint Namespace - Code quality targets
// ============================================================================

type Lint mg.Namespace

// Check runs golangci-lint on all Go files.
func (Lint) Check() error {
	if _, err := exec.LookPath("golangci-lint"); err != nil {
		return fmt.Errorf("golangci-lint not found. Run 'mage setup' first")
	}
	fmt.Println("Running linter...")
	return sh.RunWith(goEnv(), "golangci-lint", "run", "--timeout", "5m", "./...")
}

// Fmt formats all Go source files.
func (Lint) Fmt() error {
	fmt.Println("Formatting Go source files...")
	return sh.RunWith(goEnv(), "go", "fmt", "./...")
}

// Sanity runs fmt, lint, and unit tests for quick validation.
func (Lint) Sanity() error {
	fmt.Println("Running sanity checks...")
	mg.SerialDeps(Lint.Fmt, Lint.Check, Test.Unit)
	fmt.Println("Sanity checks complete")
	return nil
}

// ============================================================================
// Docker Namespace - Container image targets
// ============================================================================

type Docker mg.Namespace

// BuildProd builds the production Docker image.
// Uses --no-cache to ensure defaults/ changes are always included.
func (Docker) BuildProd() error {
	mg.Deps(Build.Binary)
	tag := getDockerTag()
	fmt.Printf("Building production Docker image with tag: %s\n", tag)
	return sh.RunV("docker", "build", "--no-cache", "-f", "docker/Dockerfile", "-t",
		fmt.Sprintf("ghcr.io/actualyze-ai/kdo:%s", tag), ".")
}

// BuildDev builds the development Docker image.
// Uses --no-cache to ensure defaults/ changes are always included.
func (Docker) BuildDev() error {
	tag := getDockerTag()
	fmt.Printf("Building development Docker image with tag: %s\n", tag)
	return sh.RunV("docker", "build", "--no-cache", "-f", "docker/Dockerfile.dev", "-t",
		fmt.Sprintf("ghcr.io/actualyze-ai/kdo-dev:%s", tag), ".")
}

// Build builds both production and development Docker images.
func (Docker) Build() error {
	mg.SerialDeps(Docker.BuildProd, Docker.BuildDev)
	return nil
}

// Push pushes the production image to GitHub Container Registry.
func (Docker) Push() error {
	tag := getDockerTag()
	fmt.Printf("Pushing production image with tag: %s\n", tag)
	return sh.RunV("docker", "push", fmt.Sprintf("ghcr.io/actualyze-ai/kdo:%s", tag))
}

// Multiarch builds and pushes multi-arch production images.
func (Docker) Multiarch() error {
	mg.Deps(Build.Binary)
	tag := getDockerTag()
	fmt.Printf("Building multi-arch images with tag: %s\n", tag)
	return sh.RunV("docker", "buildx", "build",
		"--platform", "linux/amd64,linux/arm64",
		"-f", "docker/Dockerfile",
		"-t", fmt.Sprintf("ghcr.io/actualyze-ai/kdo:%s", tag),
		"--push", ".")
}

// ============================================================================
// Dev Namespace - Development workflow targets
// ============================================================================

type Dev mg.Namespace

// Start launches an interactive development container.
func (Dev) Start() error {
	mg.Deps(Docker.BuildDev)

	homeDir, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("getting home directory: %w", err)
	}

	cwd, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("getting current directory: %w", err)
	}

	// Ensure ~/.kdo directory exists before mounting
	kdoDir := filepath.Join(homeDir, ".kdo")
	if err := os.MkdirAll(kdoDir, 0o755); err != nil {
		return fmt.Errorf("creating %s: %w", kdoDir, err)
	}

	fmt.Println("Starting development container...")

	args := []string{
		"run", "-it", "--rm",
		"-v", fmt.Sprintf("%s/defaults:/root/.opencode", cwd),
		"-v", fmt.Sprintf("%s/cmd:/app/cmd", cwd),
		"-v", fmt.Sprintf("%s/internal:/app/internal", cwd),
		"-v", fmt.Sprintf("%s/go.mod:/app/go.mod", cwd),
		"-v", fmt.Sprintf("%s/go.sum:/app/go.sum", cwd),
		"-v", fmt.Sprintf("%s:/workspace", cwd),
		"-v", fmt.Sprintf("%s/.kdo:/root/.kdo", kdoDir),
		"-v", fmt.Sprintf("%s/.ssh:/root/.ssh:ro", homeDir),
		"-w", "/workspace",
		"-e", "OPENROUTER_API_KEY",
		"-e", "OPENROUTER_MODEL",
		"-e", "GITHUB_TOKEN",
		"-e", "TAVILY_API_KEY",
		fmt.Sprintf("ghcr.io/actualyze-ai/kdo-dev:%s", getDockerTag()),
	}

	return sh.RunV("docker", args...)
}

// Rebuild removes the dev image and rebuilds from scratch.
func (Dev) Rebuild() error {
	tag := getDockerTag()
	sh.Run("docker", "rmi", fmt.Sprintf("ghcr.io/actualyze-ai/kdo-dev:%s", tag))
	return Dev.Start(Dev{})
}

// ============================================================================
// Release Namespace - Release management targets
// ============================================================================

type Release mg.Namespace

// Check validates the goreleaser configuration.
func (Release) Check() error {
	if _, err := exec.LookPath("goreleaser"); err != nil {
		return fmt.Errorf("goreleaser not found. Run 'mage setup' first")
	}
	fmt.Println("Checking goreleaser configuration...")
	return sh.RunV("goreleaser", "check")
}

// Dry performs a dry-run release build locally without publishing.
func (Release) Dry() error {
	if _, err := exec.LookPath("goreleaser"); err != nil {
		return fmt.Errorf("goreleaser not found. Run 'mage setup' first")
	}
	fmt.Println("Running release dry-run...")
	return sh.RunV("goreleaser", "release", "--snapshot", "--clean", "--skip=publish")
}

// Local builds release artifacts locally without publishing.
func (Release) Local() error {
	if _, err := exec.LookPath("goreleaser"); err != nil {
		return fmt.Errorf("goreleaser not found. Run 'mage setup' first")
	}
	fmt.Println("Building release artifacts locally...")
	return sh.RunV("goreleaser", "release", "--clean", "--skip=publish", "--skip=validate")
}

// Full builds all release artifacts locally (binaries + containers).
func (Release) Full() error {
	fmt.Println("Building full release artifacts locally...")
	mg.SerialDeps(Release.Local, Docker.Build)
	fmt.Println("Full release build complete")
	return nil
}

// Publish creates a git tag and pushes to trigger GitHub Actions release.
func (Release) Publish(version string) error {
	if !strings.HasPrefix(version, "v") {
		version = "v" + version
	}

	fmt.Printf("Publishing release %s\n", version)
	fmt.Println()
	fmt.Println("This will:")
	fmt.Println("  1. Create git tag:", version)
	fmt.Println("  2. Push tag to GitHub")
	fmt.Println("  3. Trigger GitHub Actions release workflow")
	fmt.Println()

	if err := sh.RunV("git", "tag", version); err != nil {
		return fmt.Errorf("creating tag: %w", err)
	}

	if err := sh.RunV("git", "push", "origin", version); err != nil {
		return fmt.Errorf("pushing tag: %w", err)
	}

	fmt.Println()
	fmt.Printf("✓ Release %s tag pushed successfully!\n", version)
	fmt.Println()
	fmt.Println("Monitor at: https://github.com/actualyze-ai/kdo/actions/workflows/release.yml")
	return nil
}

// E2E performs end-to-end release validation.
func (Release) E2E() error {
	testTag := os.Getenv("TEST_TAG")
	if testTag == "" {
		testTag = "v0.0.1-test"
	}
	testVersion := strings.TrimPrefix(testTag, "v")

	fmt.Println("=== KDO Release Pipeline E2E Validation ===")
	fmt.Println()

	fmt.Println("Checking prerequisites...")
	if err := checkE2EPrerequisites(); err != nil {
		return err
	}
	fmt.Println("✓ All prerequisites met")
	fmt.Println()

	fmt.Println("Cleaning up any existing test release...")
	cleanupTestRelease(testTag)
	fmt.Println("✓ Cleanup complete")
	fmt.Println()

	fmt.Printf("Creating test tag: %s\n", testTag)
	if err := sh.RunV("git", "tag", "-a", testTag, "-m", fmt.Sprintf("Test release %s", testTag)); err != nil {
		return fmt.Errorf("creating tag: %w", err)
	}
	if err := sh.RunV("git", "push", "origin", testTag); err != nil {
		cleanupTestRelease(testTag)
		return fmt.Errorf("pushing tag: %w", err)
	}
	fmt.Println("✓ Tag created and pushed")
	fmt.Println()

	fmt.Println("Monitoring workflow execution (up to 30 minutes)...")
	if err := waitForWorkflow(testTag); err != nil {
		cleanupTestRelease(testTag)
		return err
	}
	fmt.Println("✓ Workflow completed successfully")
	fmt.Println()

	fmt.Println("Verifying GitHub Release...")
	if err := verifyGitHubRelease(testTag, testVersion); err != nil {
		cleanupTestRelease(testTag)
		return err
	}
	fmt.Println()

	fmt.Println("Testing binary download and execution...")
	if err := verifyBinaryExecution(testTag, testVersion); err != nil {
		cleanupTestRelease(testTag)
		return err
	}
	fmt.Println()

	fmt.Println("Verifying container images...")
	if err := verifyContainerImages(testTag, testVersion); err != nil {
		cleanupTestRelease(testTag)
		return err
	}
	fmt.Println()

	fmt.Println("Verifying checksums...")
	if err := verifyChecksums(testTag, testVersion); err != nil {
		cleanupTestRelease(testTag)
		return err
	}
	fmt.Println()

	fmt.Println("=== All validations passed! ===")
	fmt.Println()

	fmt.Println("Cleaning up test release...")
	cleanupTestRelease(testTag)
	fmt.Println()
	fmt.Println("✓ End-to-end validation completed successfully!")
	return nil
}

// ============================================================================
// Setup - One-time development environment setup
// ============================================================================

// Setup installs development dependencies (golangci-lint, goreleaser).
func Setup() error {
	fmt.Println("Setting up development environment...")
	fmt.Println()

	if _, err := exec.LookPath("go"); err != nil {
		return fmt.Errorf("go is not installed. Please install Go 1.24+")
	}

	fmt.Printf("Installing golangci-lint %s...\n", golangciLintVersion)
	if err := sh.RunWith(goEnv(), "go", "install",
		fmt.Sprintf("github.com/golangci/golangci-lint/v2/cmd/golangci-lint@%s", golangciLintVersion)); err != nil {
		return fmt.Errorf("installing golangci-lint: %w", err)
	}

	fmt.Printf("Installing goreleaser %s...\n", goreleaserVersion)
	if err := sh.RunWith(goEnv(), "go", "install",
		fmt.Sprintf("github.com/goreleaser/goreleaser/v2@%s", goreleaserVersion)); err != nil {
		return fmt.Errorf("installing goreleaser: %w", err)
	}

	fmt.Println()
	fmt.Println("Setup complete! Run 'mage -l' to see available targets.")
	return nil
}

// CI runs the full CI pipeline: lint, test, build.
func CI() error {
	fmt.Println("Running CI pipeline...")
	mg.SerialDeps(Lint.Check, Test.Unit, Build.Binary)
	fmt.Println("CI pipeline complete")
	return nil
}

// ============================================================================
// Helper Functions
// ============================================================================

func buildBinary(goos, goarch string) error {
	version := getVersion()
	commit := getCommit()
	buildDate := time.Now().UTC().Format(time.RFC3339)
	ldflags := fmt.Sprintf(
		"-s -w -X github.com/actualyze-ai/kdo/internal/version.Version=%s -X github.com/actualyze-ai/kdo/internal/version.Commit=%s -X github.com/actualyze-ai/kdo/internal/version.BuildDate=%s",
		version, commit, buildDate,
	)

	env := map[string]string{
		"CGO_ENABLED": "0",
		"GOOS":        goos,
		"GOARCH":      goarch,
	}
	env = mergeEnv(env, goEnv())

	output := fmt.Sprintf("bin/kdo-%s-%s", goos, goarch)
	if goos == "windows" {
		output += ".exe"
	}
	if goos == runtime.GOOS && goarch == runtime.GOARCH {
		output = "bin/kdo"
		if goos == "windows" {
			output += ".exe"
		}
	}

	if err := os.MkdirAll("bin", 0755); err != nil {
		return fmt.Errorf("creating bin directory: %w", err)
	}

	return sh.RunWith(env, "go", "build", "-ldflags", ldflags, "-o", output, "./cmd/kdo")
}

func getVersion() string {
	if v := os.Getenv("TAG"); v != "" {
		return strings.TrimSpace(v)
	}
	if out, err := sh.Output("git", "describe", "--tags", "--always"); err == nil && out != "" {
		return strings.TrimSpace(out)
	}
	return "dev"
}

func getCommit() string {
	if out, err := sh.Output("git", "rev-parse", "--short", "HEAD"); err == nil && out != "" {
		return strings.TrimSpace(out)
	}
	return "unknown"
}

func getDockerTag() string {
	if tag := os.Getenv("TAG"); tag != "" {
		return tag
	}
	return getVersion()
}

func goEnv() map[string]string {
	toolchain := readToolchain()
	env := map[string]string{"GOROOT": ""}
	// Only enable CGO if a C compiler is available
	if cgoAvailable() {
		env["CGO_ENABLED"] = "1"
	} else {
		env["CGO_ENABLED"] = "0"
	}
	if toolchain == "" {
		return env
	}
	if local := localGoToolchain(); local != "" && local == toolchain {
		env["GOTOOLCHAIN"] = "local"
		return env
	}
	env["GOTOOLCHAIN"] = toolchain
	return env
}

// cgoAvailable checks if a C compiler is available for CGO.
func cgoAvailable() bool {
	// Check for common C compilers
	for _, cc := range []string{"cc", "gcc", "clang"} {
		if _, err := exec.LookPath(cc); err == nil {
			return true
		}
	}
	return false
}

// raceFlag returns "-race" if CGO is available, empty slice otherwise.
func raceFlag() []string {
	if cgoAvailable() {
		return []string{"-race"}
	}
	fmt.Println("Warning: CGO not available, skipping race detection")
	return []string{}
}

func readToolchain() string {
	data, err := os.ReadFile("go.mod")
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "toolchain ") {
			parts := strings.Fields(line)
			if len(parts) >= 2 {
				return parts[1]
			}
		}
		if strings.HasPrefix(line, "go ") {
			parts := strings.Fields(line)
			if len(parts) >= 2 {
				return "go" + parts[1]
			}
		}
	}
	return ""
}

func localGoToolchain() string {
	out, err := sh.OutputWith(map[string]string{
		"GOROOT":      "",
		"GOTOOLCHAIN": "local",
	}, "go", "version")
	if err != nil {
		return ""
	}
	parts := strings.Fields(out)
	if len(parts) >= 3 {
		return parts[2]
	}
	return ""
}

func mergeEnv(base, extra map[string]string) map[string]string {
	if base == nil {
		base = map[string]string{}
	}
	for k, v := range extra {
		base[k] = v
	}
	return base
}

// E2E helper functions

func checkE2EPrerequisites() error {
	if _, err := exec.LookPath("git"); err != nil {
		return fmt.Errorf("git not found")
	}
	if _, err := exec.LookPath("gh"); err != nil {
		return fmt.Errorf("GitHub CLI (gh) not found")
	}
	if _, err := exec.LookPath("docker"); err != nil {
		return fmt.Errorf("docker not found")
	}
	if _, err := exec.LookPath("sha256sum"); err != nil {
		if _, err := exec.LookPath("shasum"); err != nil {
			return fmt.Errorf("sha256sum or shasum not found")
		}
	}
	if err := sh.Run("gh", "auth", "status"); err != nil {
		return fmt.Errorf("GitHub CLI not authenticated")
	}
	if err := sh.Run("docker", "info"); err != nil {
		return fmt.Errorf("Docker daemon not running")
	}
	return nil
}

func cleanupTestRelease(testTag string) {
	sh.Run("gh", "release", "delete", testTag, "--yes")
	sh.Run("git", "tag", "-d", testTag)
	sh.Run("git", "push", "origin", "--delete", testTag)
}

func waitForWorkflow(testTag string) error {
	time.Sleep(10 * time.Second)
	timeout := 30 * time.Minute
	start := time.Now()

	for {
		elapsed := time.Since(start)
		if elapsed > timeout {
			return fmt.Errorf("workflow timeout exceeded")
		}

		output, err := sh.Output("gh", "run", "list", "--workflow=release.yml", "--json", "status,conclusion", "--limit", "1")
		if err != nil {
			time.Sleep(30 * time.Second)
			continue
		}

		if strings.Contains(output, `"status":"completed"`) {
			if strings.Contains(output, `"conclusion":"success"`) {
				return nil
			}
			return fmt.Errorf("workflow failed")
		}

		fmt.Printf("\rWorkflow running... (%dm elapsed)   ", int(elapsed.Minutes()))
		time.Sleep(30 * time.Second)
	}
}

func verifyGitHubRelease(testTag, testVersion string) error {
	if err := sh.Run("gh", "release", "view", testTag); err != nil {
		return fmt.Errorf("GitHub Release not found")
	}

	output, err := sh.Output("gh", "release", "view", testTag, "--json", "assets", "-q", ".assets[].name")
	if err != nil {
		return fmt.Errorf("getting release assets: %w", err)
	}

	expectedAssets := []string{
		fmt.Sprintf("kdo_%s_linux_amd64.tar.gz", testVersion),
		fmt.Sprintf("kdo_%s_linux_arm64.tar.gz", testVersion),
		fmt.Sprintf("kdo_%s_darwin_amd64.tar.gz", testVersion),
		fmt.Sprintf("kdo_%s_darwin_arm64.tar.gz", testVersion),
		fmt.Sprintf("kdo_%s_windows_amd64.zip", testVersion),
		"checksums.txt",
	}

	for _, asset := range expectedAssets {
		if !strings.Contains(output, asset) {
			return fmt.Errorf("asset missing: %s", asset)
		}
		fmt.Printf("✓ Asset found: %s\n", asset)
	}
	return nil
}

func verifyBinaryExecution(testTag, testVersion string) error {
	tempDir, err := os.MkdirTemp("", "kdo-e2e-*")
	if err != nil {
		return fmt.Errorf("creating temp dir: %w", err)
	}
	defer os.RemoveAll(tempDir)

	var archiveName string
	switch runtime.GOOS {
	case "darwin":
		archiveName = fmt.Sprintf("kdo_%s_darwin_%s.tar.gz", testVersion, runtime.GOARCH)
	case "linux":
		archiveName = fmt.Sprintf("kdo_%s_linux_%s.tar.gz", testVersion, runtime.GOARCH)
	default:
		archiveName = fmt.Sprintf("kdo_%s_linux_amd64.tar.gz", testVersion)
	}

	if err := sh.Run("gh", "release", "download", testTag, "-p", archiveName, "-D", tempDir); err != nil {
		return fmt.Errorf("downloading archive: %w", err)
	}

	archivePath := fmt.Sprintf("%s/%s", tempDir, archiveName)
	if err := sh.Run("tar", "-xzf", archivePath, "-C", tempDir); err != nil {
		return fmt.Errorf("extracting archive: %w", err)
	}

	binaryPath := fmt.Sprintf("%s/kdo", tempDir)
	if err := os.Chmod(binaryPath, 0755); err != nil {
		return fmt.Errorf("chmod binary: %w", err)
	}

	output, err := sh.Output(binaryPath, "version")
	if err != nil {
		return fmt.Errorf("running binary: %w", err)
	}

	if !strings.Contains(output, testVersion) {
		return fmt.Errorf("binary version mismatch")
	}
	fmt.Println("✓ Binary version verified")
	return nil
}

func verifyContainerImages(testTag, testVersion string) error {
	imageTag := fmt.Sprintf("ghcr.io/actualyze-ai/kdo:%s", testTag)

	if err := sh.Run("docker", "pull", imageTag); err != nil {
		return fmt.Errorf("failed to pull container image")
	}
	fmt.Println("✓ Container image pulled")

	output, err := sh.Output("docker", "run", "--rm", imageTag, "version")
	if err != nil {
		return fmt.Errorf("running container: %w", err)
	}

	if !strings.Contains(output, testVersion) {
		return fmt.Errorf("container version mismatch")
	}
	fmt.Println("✓ Container version verified")
	return nil
}

func verifyChecksums(testTag, testVersion string) error {
	tempDir, err := os.MkdirTemp("", "kdo-checksum-*")
	if err != nil {
		return fmt.Errorf("creating temp dir: %w", err)
	}
	defer os.RemoveAll(tempDir)

	if err := sh.Run("gh", "release", "download", testTag, "-p", "checksums.txt", "-D", tempDir); err != nil {
		return fmt.Errorf("downloading checksums: %w", err)
	}

	archiveName := fmt.Sprintf("kdo_%s_linux_amd64.tar.gz", testVersion)
	if err := sh.Run("gh", "release", "download", testTag, "-p", archiveName, "-D", tempDir); err != nil {
		return fmt.Errorf("downloading archive: %w", err)
	}

	checksumCmd := "sha256sum"
	if _, err := exec.LookPath("sha256sum"); err != nil {
		checksumCmd = "shasum"
	}

	var verifyErr error
	if checksumCmd == "sha256sum" {
		verifyErr = sh.Run("sh", "-c", fmt.Sprintf("cd %s && sha256sum -c checksums.txt --ignore-missing 2>&1 | grep -q OK", tempDir))
	} else {
		verifyErr = sh.Run("sh", "-c", fmt.Sprintf("cd %s && shasum -a 256 -c checksums.txt 2>&1 | grep -q OK", tempDir))
	}

	if verifyErr != nil {
		return fmt.Errorf("checksum verification failed")
	}
	fmt.Println("✓ Checksums verified")
	return nil
}
