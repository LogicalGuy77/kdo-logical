package opencode

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/actualyze-ai/kdo/embedded"
)

// Error types for configuration management.
var (
	ErrConfigInvalid     = errors.New("invalid configuration")
	ErrConfigDirNotFound = errors.New("config directory not found")
)

// ConfigManager handles OpenCode configuration directory setup.
// Note: OpenCode handles its own config discovery and merging internally.
type ConfigManager interface {
	GetGlobalConfigPath() string
	GetWorkspaceConfigPath(workspacePath string) string
	EnsureGlobalConfigDir() error
	// InitializeGlobalConfig copies default KDO components to ~/.kdo/.
	// Called during first run to set up agents, commands, skills.
	// Uses embedded.ExtractDefaults() internally.
	InitializeGlobalConfig() error
	GlobalConfigExists() bool
}

// ConfigPaths holds paths for configuration directories.
type ConfigPaths struct {
	GlobalConfig    string // ~/.kdo/
	WorkspaceConfig string // .kdo/
	BinaryDir       string // ~/.kdo/bin/
}

// configManager implements ConfigManager.
type configManager struct {
	globalPath string
}

// NewConfigManager creates a new ConfigManager.
func NewConfigManager() (ConfigManager, error) {
	globalPath, err := getGlobalConfigPath()
	if err != nil {
		return nil, fmt.Errorf("getting global config path: %w", err)
	}

	return &configManager{
		globalPath: globalPath,
	}, nil
}

// getGlobalConfigPath returns the path to ~/.kdo/.
func getGlobalConfigPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("getting home directory: %w", err)
	}
	return filepath.Join(home, ".kdo"), nil
}

// GetGlobalConfigPath returns the path to Global_Config directory (~/.kdo/).
func (c *configManager) GetGlobalConfigPath() string {
	return c.globalPath
}

// GetWorkspaceConfigPath returns the path to Workspace_Config directory (.kdo/).
func (c *configManager) GetWorkspaceConfigPath(workspacePath string) string {
	return filepath.Join(workspacePath, ".kdo")
}

// EnsureGlobalConfigDir creates ~/.kdo/ directory if it doesn't exist.
func (c *configManager) EnsureGlobalConfigDir() error {
	if err := os.MkdirAll(c.globalPath, 0o755); err != nil {
		return fmt.Errorf("creating global config dir: %w", err)
	}

	if err := c.createSubdirectories(); err != nil {
		return err
	}

	return nil
}

// createSubdirectories creates the required subdirectories.
func (c *configManager) createSubdirectories() error {
	subdirs := []string{"agents", "commands", "skills", "templates"}

	for _, subdir := range subdirs {
		path := filepath.Join(c.globalPath, subdir)
		if err := os.MkdirAll(path, 0o755); err != nil {
			return fmt.Errorf("creating %s directory: %w", subdir, err)
		}
	}

	return nil
}

// InitializeGlobalConfig copies default KDO components to ~/.kdo/.
// Called during first run to set up agents, commands, skills.
// Uses embedded.ExtractDefaults() to avoid code duplication.
func (c *configManager) InitializeGlobalConfig() error {
	if err := c.EnsureGlobalConfigDir(); err != nil {
		return err
	}

	return embedded.ExtractDefaults(c.globalPath)
}

// GlobalConfigExists returns true if ~/.kdo/ exists and has been initialized.
func (c *configManager) GlobalConfigExists() bool {
	info, err := os.Stat(c.globalPath)
	if err != nil {
		return false
	}
	return info.IsDir()
}

// GetConfigPaths returns all configuration paths for the given workspace.
func GetConfigPaths(workspacePath string) (*ConfigPaths, error) {
	globalPath, err := getGlobalConfigPath()
	if err != nil {
		return nil, err
	}

	return &ConfigPaths{
		GlobalConfig:    globalPath,
		WorkspaceConfig: filepath.Join(workspacePath, ".kdo"),
		BinaryDir:       filepath.Join(globalPath, "bin"),
	}, nil
}
