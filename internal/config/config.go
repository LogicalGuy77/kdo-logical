package config

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// Config represents the KDO configuration.
type Config struct {
	// API Keys (sensitive - prefer env vars)
	APIKey       string `yaml:"api-key,omitempty" mapstructure:"api-key"`
	Model        string `yaml:"model,omitempty" mapstructure:"model"`
	GitHubToken  string `yaml:"github-token,omitempty" mapstructure:"github-token"`
	TavilyAPIKey string `yaml:"tavily-api-key,omitempty" mapstructure:"tavily-api-key"`

	// Container settings
	DefaultMode   string `yaml:"default-mode" mapstructure:"default-mode"`
	Image         string `yaml:"image" mapstructure:"image"`
	ImageTag      string `yaml:"image-tag" mapstructure:"image-tag"`
	WorkDir       string `yaml:"workdir,omitempty" mapstructure:"workdir"`
	ContainerName string `yaml:"container-name" mapstructure:"container-name"`

	// Behavior settings
	Verbose bool `yaml:"verbose" mapstructure:"verbose"`
	Quiet   bool `yaml:"quiet" mapstructure:"quiet"`
	NoColor bool `yaml:"no-color" mapstructure:"no-color"`

	// Timeouts
	StopTimeout int `yaml:"stop-timeout" mapstructure:"stop-timeout"`
}

// ConfigPath returns the path to the config file.
//
//nolint:revive // ConfigPath matches CLI documentation and config terminology.
func ConfigPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".kdo", "config.yaml")
}

// ConfigDir returns the path to the config directory.
//
//nolint:revive // ConfigDir matches CLI documentation and config terminology.
func ConfigDir() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".kdo")
}

// EnsureConfigDir creates the config directory if it doesn't exist.
func EnsureConfigDir() error {
	dir := ConfigDir()
	return os.MkdirAll(dir, 0o755)
}

// SaveConfig saves a configuration value to the config file.
func SaveConfig(key, value string) error {
	if err := EnsureConfigDir(); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}

	// Load existing config.
	cfg := make(map[string]interface{})
	configPath := ConfigPath()

	if data, err := os.ReadFile(configPath); err == nil {
		if err := yaml.Unmarshal(data, &cfg); err != nil {
			return err
		}
	}

	// Update value.
	cfg[key] = value

	// Write back.
	data, err := yaml.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	if err := os.WriteFile(configPath, data, 0o600); err != nil {
		return fmt.Errorf("failed to write config: %w", err)
	}
	_ = os.Chmod(configPath, 0o600)

	return nil
}

// RemoveConfig removes a configuration key from the config file.
func RemoveConfig(key string) error {
	cfg := make(map[string]interface{})
	configPath := ConfigPath()

	if data, err := os.ReadFile(configPath); err == nil {
		if err := yaml.Unmarshal(data, &cfg); err != nil {
			return err
		}
	}

	delete(cfg, key)

	data, err := yaml.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	if err := os.WriteFile(configPath, data, 0o600); err != nil {
		return err
	}
	_ = os.Chmod(configPath, 0o600)
	return nil
}
