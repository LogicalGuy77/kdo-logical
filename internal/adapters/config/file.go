// Package config provides configuration adapter implementations for the ConfigProvider port.
// This file contains file-based configuration management functions.
package config

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// Path returns the path to the config file.
func Path() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".kdo", "config.yaml")
}

// Dir returns the path to the config directory.
func Dir() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".kdo")
}

// ConfigPath is an alias for Path for backward compatibility.
//
// Deprecated: Use Path instead.
func ConfigPath() string { //nolint:revive // Deprecated function kept for backward compatibility
	return Path()
}

// ConfigDir is an alias for Dir for backward compatibility.
//
// Deprecated: Use Dir instead.
func ConfigDir() string { //nolint:revive // Deprecated function kept for backward compatibility
	return Dir()
}

// EnsureConfigDir creates the config directory if it doesn't exist.
func EnsureConfigDir() error {
	dir := Dir()
	return os.MkdirAll(dir, 0o755)
}

// SaveConfig saves a configuration value to the config file.
func SaveConfig(key, value string) error {
	if err := EnsureConfigDir(); err != nil {
		return fmt.Errorf("creating config directory: %w", err)
	}

	cfg := make(map[string]any)
	configPath := Path()

	if data, err := os.ReadFile(configPath); err == nil {
		if err := yaml.Unmarshal(data, &cfg); err != nil {
			return fmt.Errorf("parsing config file: %w", err)
		}
	}

	cfg[key] = value

	data, err := yaml.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("marshaling config: %w", err)
	}

	if err := os.WriteFile(configPath, data, 0o600); err != nil {
		return fmt.Errorf("writing config: %w", err)
	}
	_ = os.Chmod(configPath, 0o600)

	return nil
}

// RemoveConfig removes a configuration key from the config file.
func RemoveConfig(key string) error {
	cfg := make(map[string]any)
	configPath := Path()

	if data, err := os.ReadFile(configPath); err == nil {
		if err := yaml.Unmarshal(data, &cfg); err != nil {
			return fmt.Errorf("parsing config file: %w", err)
		}
	}

	delete(cfg, key)

	data, err := yaml.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("marshaling config: %w", err)
	}

	if err := os.WriteFile(configPath, data, 0o600); err != nil {
		return fmt.Errorf("writing config: %w", err)
	}
	_ = os.Chmod(configPath, 0o600)

	return nil
}

// LoadConfig loads the entire configuration from the config file.
func LoadConfig() (map[string]any, error) {
	cfg := make(map[string]any)
	configPath := Path()

	data, err := os.ReadFile(configPath)
	if err != nil {
		if os.IsNotExist(err) {
			return cfg, nil
		}
		return nil, fmt.Errorf("reading config file: %w", err)
	}

	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parsing config file: %w", err)
	}

	return cfg, nil
}
