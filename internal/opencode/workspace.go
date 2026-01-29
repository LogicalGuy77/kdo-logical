package opencode

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// Error types for workspace validation.
var (
	ErrWorkspaceNotFound    = errors.New("workspace directory not found")
	ErrWorkspaceNotDir      = errors.New("workspace path is not a directory")
	ErrWorkspaceNotReadable = errors.New("workspace directory not readable")
)

// ValidateWorkspace checks if the given path is a valid workspace directory.
func ValidateWorkspace(path string) error {
	if path == "" {
		return fmt.Errorf("%w: path is empty", ErrWorkspaceNotFound)
	}

	info, err := os.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("%w: %s", ErrWorkspaceNotFound, path)
		}
		return fmt.Errorf("checking workspace: %w", err)
	}

	if !info.IsDir() {
		return fmt.Errorf("%w: %s", ErrWorkspaceNotDir, path)
	}

	return checkReadable(path)
}

// checkReadable verifies the directory is readable.
func checkReadable(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("%w: %s", ErrWorkspaceNotReadable, path)
	}
	_ = f.Close()
	return nil
}

// ResolveWorkspace resolves the workspace path.
// If path is empty, returns the current working directory.
func ResolveWorkspace(path string) (string, error) {
	if path == "" {
		return os.Getwd()
	}

	absPath, err := filepath.Abs(path)
	if err != nil {
		return "", fmt.Errorf("resolving workspace path: %w", err)
	}

	return absPath, nil
}

// HasWorkspaceConfig checks if the workspace has a .kdo directory.
func HasWorkspaceConfig(workspacePath string) bool {
	configPath := filepath.Join(workspacePath, ".kdo")
	info, err := os.Stat(configPath)
	if err != nil {
		return false
	}
	return info.IsDir()
}

// HasDotenvFile checks if the workspace has a .env file.
func HasDotenvFile(workspacePath string) bool {
	envPath := filepath.Join(workspacePath, ".env")
	_, err := os.Stat(envPath)
	return err == nil
}

// WorkspaceInfo contains information about a workspace.
type WorkspaceInfo struct {
	Path         string
	HasConfig    bool
	HasDotenv    bool
	ConfigPath   string
	AbsolutePath string
}

// GetWorkspaceInfo returns information about the workspace.
func GetWorkspaceInfo(path string) (*WorkspaceInfo, error) {
	absPath, err := ResolveWorkspace(path)
	if err != nil {
		return nil, err
	}

	if err := ValidateWorkspace(absPath); err != nil {
		return nil, err
	}

	return &WorkspaceInfo{
		Path:         path,
		AbsolutePath: absPath,
		HasConfig:    HasWorkspaceConfig(absPath),
		HasDotenv:    HasDotenvFile(absPath),
		ConfigPath:   filepath.Join(absPath, ".kdo"),
	}, nil
}
