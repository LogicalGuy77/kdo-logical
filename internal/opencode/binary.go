package opencode

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Error types for binary management.
var (
	ErrBinaryNotInstalled  = errors.New("opencode binary not installed")
	ErrUnsupportedPlatform = errors.New("unsupported platform")
)

// BinaryManager handles OpenCode binary detection.
type BinaryManager interface {
	GetInstalledVersion() (string, error)
	GetBinaryPath() (string, error)
}

// binaryManager implements BinaryManager.
type binaryManager struct {
	platform Platform
}

// NewBinaryManager creates a new BinaryManager for the current platform.
func NewBinaryManager() (BinaryManager, error) {
	platform := DetectPlatform()
	if !platform.IsSupported() {
		return nil, fmt.Errorf("%w: %s", ErrUnsupportedPlatform, platform)
	}

	return &binaryManager{platform: platform}, nil
}

// IsBinaryInstalled checks if a binary exists and is executable.
func IsBinaryInstalled(path string) bool {
	info, err := os.Stat(path)
	if err != nil {
		return false
	}
	return !info.IsDir() && info.Mode().Perm()&0o111 != 0
}

// GetInstalledVersion returns the version of the installed binary.
// Returns an error if the binary is not installed or version cannot be determined.
func (m *binaryManager) GetInstalledVersion() (string, error) {
	binaryPath, err := m.GetBinaryPath()
	if err != nil {
		return "", err
	}

	if !IsBinaryInstalled(binaryPath) {
		return "", ErrBinaryNotInstalled
	}

	return m.extractVersionFromSidecar(binaryPath)
}

// extractVersionFromSidecar reads version from a sidecar file if it exists.
func (m *binaryManager) extractVersionFromSidecar(path string) (string, error) {
	versionFile := path + ".version"

	data, err := os.ReadFile(versionFile)
	if err != nil {
		return "", fmt.Errorf("reading version file: %w", err)
	}

	return strings.TrimSpace(string(data)), nil
}

// ErrHomeDirNotFound indicates the user's home directory could not be determined.
var ErrHomeDirNotFound = errors.New("home directory not found")

// GetBinaryPath returns the path where the OpenCode binary should be located.
// Returns an error if the home directory cannot be determined.
func (m *binaryManager) GetBinaryPath() (string, error) {
	path, err := m.platform.BinaryPath()
	if err != nil {
		// Fall back to OpenCode's standard location
		home, homeErr := os.UserHomeDir()
		if homeErr != nil {
			return "", fmt.Errorf("%w: %v", ErrHomeDirNotFound, homeErr)
		}
		return filepath.Join(home, ".opencode", "bin", "opencode"), nil
	}
	return path, nil
}
