// Package opencode provides functionality for managing OpenCode binary lifecycle,
// configuration, and process management.
package opencode

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

// Platform represents an OS and architecture combination.
type Platform struct {
	OS   string // darwin, linux, windows
	Arch string // amd64, arm64
}

// SupportedPlatforms lists all platforms supported by OpenCode.
var SupportedPlatforms = []Platform{
	{OS: "darwin", Arch: "amd64"},
	{OS: "darwin", Arch: "arm64"},
	{OS: "linux", Arch: "amd64"},
	{OS: "linux", Arch: "arm64"},
	{OS: "windows", Arch: "amd64"},
}

// DetectPlatform returns the current platform based on runtime detection.
func DetectPlatform() Platform {
	return Platform{
		OS:   runtime.GOOS,
		Arch: runtime.GOARCH,
	}
}

// IsSupported returns true if the platform is in the supported platforms list.
func (p Platform) IsSupported() bool {
	for _, supported := range SupportedPlatforms {
		if p.OS == supported.OS && p.Arch == supported.Arch {
			return true
		}
	}
	return false
}

// String returns a human-readable representation of the platform.
func (p Platform) String() string {
	return fmt.Sprintf("%s/%s", p.OS, p.Arch)
}

// AssetName returns the expected asset name for downloading OpenCode binary.
// Format: opencode_{version}_{os}_{arch} with .exe suffix for Windows.
func (p Platform) AssetName(version string) string {
	ext := p.binaryExtension()
	return fmt.Sprintf("opencode_%s_%s_%s%s", version, p.OS, p.Arch, ext)
}

// binaryExtension returns the platform-specific binary extension.
func (p Platform) binaryExtension() string {
	if p.OS == "windows" {
		return ".exe"
	}
	return ""
}

// BinaryPath returns the platform-appropriate installation path for OpenCode.
// Unix: ~/.opencode/bin/opencode (OpenCode's standard location)
// Windows: %APPDATA%\opencode\bin\opencode.exe
func (p Platform) BinaryPath() (string, error) {
	baseDir, err := p.opencodeBinaryDir()
	if err != nil {
		return "", fmt.Errorf("determining base directory: %w", err)
	}

	binaryName := "opencode" + p.binaryExtension()
	return filepath.Join(baseDir, "bin", binaryName), nil
}

// opencodeBinaryDir returns the directory where OpenCode installs itself.
// This is separate from kdo's config directory.
func (p Platform) opencodeBinaryDir() (string, error) {
	if p.OS == "windows" {
		appData := os.Getenv("APPDATA")
		if appData == "" {
			return "", fmt.Errorf("APPDATA environment variable not set")
		}
		return filepath.Join(appData, "opencode"), nil
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("getting home directory: %w", err)
	}
	return filepath.Join(home, ".opencode"), nil
}

// baseBinaryDir returns the platform-appropriate base directory for kdo files.
func (p Platform) baseBinaryDir() (string, error) {
	if p.OS == "windows" {
		return p.windowsBaseDir()
	}
	return p.unixBaseDir()
}

// unixBaseDir returns the base directory for Unix systems (~/.kdo).
func (p Platform) unixBaseDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("getting home directory: %w", err)
	}
	return filepath.Join(home, ".kdo"), nil
}

// windowsBaseDir returns the base directory for Windows (%APPDATA%\kdo).
func (p Platform) windowsBaseDir() (string, error) {
	appData := os.Getenv("APPDATA")
	if appData == "" {
		return "", fmt.Errorf("APPDATA environment variable not set")
	}
	return filepath.Join(appData, "kdo"), nil
}

// BinaryDir returns the directory where the OpenCode binary should be installed.
func (p Platform) BinaryDir() (string, error) {
	baseDir, err := p.opencodeBinaryDir()
	if err != nil {
		return "", fmt.Errorf("determining base directory: %w", err)
	}
	return filepath.Join(baseDir, "bin"), nil
}

// ConfigDir returns the platform-appropriate configuration directory.
// This is the same as the base directory (~/.kdo or %APPDATA%\kdo).
func (p Platform) ConfigDir() (string, error) {
	return p.baseBinaryDir()
}
