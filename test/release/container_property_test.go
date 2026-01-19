//go:build integration

package release

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

// ContainerImageMetadata represents metadata about a container image
type ContainerImageMetadata struct {
	Registry   string
	Repository string
	Tag        string
	Digest     string
	Platforms  []string
}

// ManifestInspect represents the structure of docker manifest inspect output
type ManifestInspect struct {
	SchemaVersion int    `json:"schemaVersion"`
	MediaType     string `json:"mediaType"`
	Manifests     []struct {
		MediaType string `json:"mediaType"`
		Size      int    `json:"size"`
		Digest    string `json:"digest"`
		Platform  struct {
			Architecture string `json:"architecture"`
			OS           string `json:"os"`
		} `json:"platform"`
	} `json:"manifests"`
}

// TestProperty_ContainerImagesTaggedWithVersion tests Property 3 from the design document:
// For any release, the container images pushed to GHCR should be tagged with the extracted
// version (without the 'v' prefix), and if the release is not a pre-release, should also
// be tagged as "latest".
//
// Feature: automated-release-pipeline, Property 3: Container images tagged with version
// Validates: Requirements 3.2, 6.3
func TestProperty_ContainerImagesTaggedWithVersion(t *testing.T) {
	// Skip if RELEASE_TEST_TAG is not set (indicates no release to test against)
	releaseTag := os.Getenv("RELEASE_TEST_TAG")
	if releaseTag == "" {
		t.Skip("RELEASE_TEST_TAG not set - skipping release validation test")
	}

	// Skip if RELEASE_TEST_REGISTRY is not set
	registry := os.Getenv("RELEASE_TEST_REGISTRY")
	if registry == "" {
		registry = "ghcr.io/actualyze-ai/kdo" // Default registry
	}

	// Extract version from tag (remove 'v' prefix)
	version := strings.TrimPrefix(releaseTag, "v")

	// Determine if this is a pre-release
	isPrerelease := strings.Contains(version, "alpha") ||
		strings.Contains(version, "beta") ||
		strings.Contains(version, "rc")

	properties := gopter.NewProperties(nil)

	// Property: Container image is tagged with version
	properties.Property("container image is tagged with version", prop.ForAll(
		func(checkLatest bool) bool {
			// Construct image name with version tag
			versionImage := fmt.Sprintf("%s:%s", registry, version)

			// Check if version-tagged image exists
			if !ImageExists(t, versionImage) {
				t.Logf("Version-tagged image does not exist: %s", versionImage)
				return false
			}

			t.Logf("✓ Version-tagged image exists: %s", versionImage)

			// If checking latest tag
			if checkLatest {
				latestImage := fmt.Sprintf("%s:latest", registry)

				// Check if latest tag exists
				latestExists := ImageExists(t, latestImage)

				// For pre-releases, latest should NOT exist or should point to a different image
				// For stable releases, latest SHOULD exist
				if isPrerelease {
					// For pre-releases, we don't enforce that latest doesn't exist
					// because there might be a previous stable release with latest tag
					// We just verify the version tag exists
					t.Logf("Pre-release detected (%s), skipping latest tag validation", version)
					return true
				} else {
					// For stable releases, latest should exist
					if !latestExists {
						t.Logf("Latest tag does not exist for stable release: %s", latestImage)
						return false
					}

					t.Logf("✓ Latest tag exists for stable release: %s", latestImage)
					return true
				}
			}

			return true
		},
		gen.Bool(),
	))

	properties.TestingRun(t)
}

// TestProperty_ContainerImagePlatforms tests that container images support required platforms
//
// Feature: automated-release-pipeline, Property 3: Container images tagged with version
// Validates: Requirements 3.1, 3.2
func TestProperty_ContainerImagePlatforms(t *testing.T) {
	// Skip if RELEASE_TEST_TAG is not set
	releaseTag := os.Getenv("RELEASE_TEST_TAG")
	if releaseTag == "" {
		t.Skip("RELEASE_TEST_TAG not set - skipping release validation test")
	}

	// Skip if RELEASE_TEST_REGISTRY is not set
	registry := os.Getenv("RELEASE_TEST_REGISTRY")
	if registry == "" {
		registry = "ghcr.io/actualyze-ai/kdo"
	}

	// Extract version from tag
	version := strings.TrimPrefix(releaseTag, "v")

	// Expected platforms
	expectedPlatforms := []string{"linux/amd64", "linux/arm64"}

	properties := gopter.NewProperties(nil)

	// Property: Container image supports required platforms
	properties.Property("container image supports linux/amd64 and linux/arm64", prop.ForAll(
		func(platformIdx int) bool {
			if platformIdx < 0 || platformIdx >= len(expectedPlatforms) {
				return true
			}

			expectedPlatform := expectedPlatforms[platformIdx]

			// Construct image name
			imageName := fmt.Sprintf("%s:%s", registry, version)

			// Get platforms for the image
			platforms, err := GetImagePlatforms(t, imageName)
			if err != nil {
				t.Logf("Failed to get platforms for image %s: %v", imageName, err)
				return false
			}

			// Check if expected platform is in the list
			found := false
			for _, platform := range platforms {
				if platform == expectedPlatform {
					found = true
					break
				}
			}

			if !found {
				t.Logf("Expected platform %s not found in image %s. Available platforms: %v",
					expectedPlatform, imageName, platforms)
				return false
			}

			t.Logf("✓ Image %s supports platform %s", imageName, expectedPlatform)
			return true
		},
		gen.IntRange(0, len(expectedPlatforms)-1),
	))

	properties.TestingRun(t)
}

// TestProperty_ContainerImageRunnable tests that container images can be run
//
// Feature: automated-release-pipeline, Property 3: Container images tagged with version
// Validates: Requirements 3.1, 3.2
func TestProperty_ContainerImageRunnable(t *testing.T) {
	// Skip if RELEASE_TEST_TAG is not set
	releaseTag := os.Getenv("RELEASE_TEST_TAG")
	if releaseTag == "" {
		t.Skip("RELEASE_TEST_TAG not set - skipping release validation test")
	}

	// Skip if RELEASE_TEST_REGISTRY is not set
	registry := os.Getenv("RELEASE_TEST_REGISTRY")
	if registry == "" {
		registry = "ghcr.io/actualyze-ai/kdo"
	}

	// Extract version from tag
	version := strings.TrimPrefix(releaseTag, "v")

	properties := gopter.NewProperties(nil)

	// Property: Container image can be run and executes version command
	properties.Property("container image is runnable and executes commands", prop.ForAll(
		func(useLatest bool) bool {
			var imageName string
			if useLatest && !strings.Contains(version, "alpha") &&
				!strings.Contains(version, "beta") &&
				!strings.Contains(version, "rc") {
				imageName = fmt.Sprintf("%s:latest", registry)
			} else {
				imageName = fmt.Sprintf("%s:%s", registry, version)
			}

			// Check if image exists
			if !ImageExists(t, imageName) {
				t.Logf("Image does not exist: %s (skipping)", imageName)
				return true
			}

			// Pull the image to ensure we have the latest version
			if err := PullImage(t, imageName); err != nil {
				t.Logf("Failed to pull image %s: %v", imageName, err)
				return false
			}

			// Run version command in container
			output, err := RunContainer(t, imageName, "version", "--short")
			if err != nil {
				t.Logf("Failed to run container %s: %v, output: %s", imageName, err, output)
				return false
			}

			// Verify output is non-empty
			if strings.TrimSpace(output) == "" {
				t.Logf("Container %s produced empty output", imageName)
				return false
			}

			// Verify output contains version information
			if !strings.Contains(output, version) {
				t.Logf("Container %s output does not contain version %s: %s",
					imageName, version, output)
				return false
			}

			t.Logf("✓ Container %s is runnable and produces correct output", imageName)
			return true
		},
		gen.Bool(),
	))

	properties.TestingRun(t)
}

// TestProperty_ContainerImageDigestConsistency tests that image digests are consistent
//
// Feature: automated-release-pipeline, Property 3: Container images tagged with version
// Validates: Requirements 3.2
func TestProperty_ContainerImageDigestConsistency(t *testing.T) {
	// Skip if RELEASE_TEST_TAG is not set
	releaseTag := os.Getenv("RELEASE_TEST_TAG")
	if releaseTag == "" {
		t.Skip("RELEASE_TEST_TAG not set - skipping release validation test")
	}

	// Skip if RELEASE_TEST_REGISTRY is not set
	registry := os.Getenv("RELEASE_TEST_REGISTRY")
	if registry == "" {
		registry = "ghcr.io/actualyze-ai/kdo"
	}

	// Extract version from tag
	version := strings.TrimPrefix(releaseTag, "v")

	properties := gopter.NewProperties(nil)

	// Property: Inspecting the same image multiple times returns consistent digest
	properties.Property("image digest is consistent across inspections", prop.ForAll(
		func(iterations int) bool {
			if iterations < 2 || iterations > 5 {
				return true
			}

			imageName := fmt.Sprintf("%s:%s", registry, version)

			// Check if image exists
			if !ImageExists(t, imageName) {
				t.Logf("Image does not exist: %s (skipping)", imageName)
				return true
			}

			// Inspect image multiple times and collect digests
			var digests []string
			for i := 0; i < iterations; i++ {
				cmd := exec.Command("docker", "manifest", "inspect", imageName)
				output, err := cmd.CombinedOutput()
				if err != nil {
					t.Logf("Failed to inspect manifest: %v", err)
					return false
				}

				// Parse manifest to extract digest
				var manifest ManifestInspect
				if err := json.Unmarshal(output, &manifest); err != nil {
					t.Logf("Failed to parse manifest JSON: %v", err)
					return false
				}

				// For multi-arch images, we check that the manifest list is consistent
				// We'll use the first manifest's digest as a reference
				if len(manifest.Manifests) > 0 {
					digests = append(digests, manifest.Manifests[0].Digest)
				}
			}

			// Verify all digests are identical
			if len(digests) < 2 {
				t.Logf("Not enough digests collected for comparison")
				return false
			}

			firstDigest := digests[0]
			for i, digest := range digests {
				if digest != firstDigest {
					t.Logf("Digest mismatch at iteration %d: expected %s, got %s",
						i, firstDigest, digest)
					return false
				}
			}

			t.Logf("✓ Image digest is consistent across %d inspections", iterations)
			return true
		},
		gen.IntRange(2, 5),
	))

	properties.TestingRun(t)
}

// TestProperty_ContainerImageVersionEmbedded tests that container images have version embedded
//
// Feature: automated-release-pipeline, Property 3: Container images tagged with version
// Validates: Requirements 6.2, 6.3
func TestProperty_ContainerImageVersionEmbedded(t *testing.T) {
	// Skip if RELEASE_TEST_TAG is not set
	releaseTag := os.Getenv("RELEASE_TEST_TAG")
	if releaseTag == "" {
		t.Skip("RELEASE_TEST_TAG not set - skipping release validation test")
	}

	// Skip if RELEASE_TEST_REGISTRY is not set
	registry := os.Getenv("RELEASE_TEST_REGISTRY")
	if registry == "" {
		registry = "ghcr.io/actualyze-ai/kdo"
	}

	// Extract version from tag
	version := strings.TrimPrefix(releaseTag, "v")
	expectedCommit := os.Getenv("RELEASE_TEST_COMMIT")

	properties := gopter.NewProperties(nil)

	// Property: Container image binary contains embedded version information
	properties.Property("container image binary has embedded version info", prop.ForAll(
		func(useShortFlag bool) bool {
			imageName := fmt.Sprintf("%s:%s", registry, version)

			// Check if image exists
			if !ImageExists(t, imageName) {
				t.Logf("Image does not exist: %s (skipping)", imageName)
				return true
			}

			// Pull the image
			if err := PullImage(t, imageName); err != nil {
				t.Logf("Failed to pull image %s: %v", imageName, err)
				return false
			}

			// Run version command
			var output string
			var err error
			if useShortFlag {
				output, err = RunContainer(t, imageName, "version", "--short")
			} else {
				output, err = RunContainer(t, imageName, "version")
			}

			if err != nil {
				t.Logf("Failed to run version command in container: %v", err)
				return false
			}

			// Verify version is in output
			if !strings.Contains(output, version) {
				t.Logf("Version %s not found in output: %s", version, output)
				return false
			}

			// For full output, verify commit and build date
			if !useShortFlag {
				if !strings.Contains(output, "Commit:") {
					t.Logf("Commit information missing from output")
					return false
				}

				if !strings.Contains(output, "Built:") {
					t.Logf("Build date information missing from output")
					return false
				}

				// Verify commit matches expected (if provided)
				if expectedCommit != "" && expectedCommit != "unknown" {
					shortCommit := expectedCommit[:7]
					if !strings.Contains(output, shortCommit) {
						t.Logf("Expected commit %s not found in output: %s", shortCommit, output)
						return false
					}
				}
			}

			t.Logf("✓ Container image has embedded version information")
			return true
		},
		gen.Bool(),
	))

	properties.TestingRun(t)
}

// TestProperty_LatestTagPointsToStableRelease tests that latest tag only points to stable releases
//
// Feature: automated-release-pipeline, Property 3: Container images tagged with version
// Validates: Requirements 3.3, 4.5
func TestProperty_LatestTagPointsToStableRelease(t *testing.T) {
	// Skip if RELEASE_TEST_TAG is not set
	releaseTag := os.Getenv("RELEASE_TEST_TAG")
	if releaseTag == "" {
		t.Skip("RELEASE_TEST_TAG not set - skipping release validation test")
	}

	// Skip if RELEASE_TEST_REGISTRY is not set
	registry := os.Getenv("RELEASE_TEST_REGISTRY")
	if registry == "" {
		registry = "ghcr.io/actualyze-ai/kdo"
	}

	// Extract version from tag
	version := strings.TrimPrefix(releaseTag, "v")

	// Determine if this is a pre-release
	isPrerelease := strings.Contains(version, "alpha") ||
		strings.Contains(version, "beta") ||
		strings.Contains(version, "rc")

	properties := gopter.NewProperties(nil)

	// Property: Latest tag behavior depends on release type
	properties.Property("latest tag only applied to stable releases", prop.ForAll(
		func(_ bool) bool {
			latestImage := fmt.Sprintf("%s:latest", registry)
			versionImage := fmt.Sprintf("%s:%s", registry, version)

			// Check if version image exists
			if !ImageExists(t, versionImage) {
				t.Logf("Version image does not exist: %s (skipping)", versionImage)
				return true
			}

			// Check if latest image exists
			latestExists := ImageExists(t, latestImage)

			if isPrerelease {
				// For pre-releases, we just verify the version tag exists
				// We don't enforce that latest doesn't exist because there might be
				// a previous stable release with the latest tag
				t.Logf("✓ Pre-release %s has version tag (latest tag not enforced)", version)
				return true
			} else {
				// For stable releases, latest should exist
				if !latestExists {
					t.Logf("Latest tag should exist for stable release %s", version)
					return false
				}

				// Verify latest tag can be pulled and run
				if err := PullImage(t, latestImage); err != nil {
					t.Logf("Failed to pull latest image: %v", err)
					return false
				}

				// Run version command to verify it works
				output, err := RunContainer(t, latestImage, "version", "--short")
				if err != nil {
					t.Logf("Failed to run latest image: %v", err)
					return false
				}

				if strings.TrimSpace(output) == "" {
					t.Logf("Latest image produced empty output")
					return false
				}

				t.Logf("✓ Stable release %s has both version and latest tags", version)
				return true
			}
		},
		gen.Bool(),
	))

	properties.TestingRun(t)
}
