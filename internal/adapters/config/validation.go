// Package config provides configuration adapter implementations for the ConfigProvider port.
// This file contains configuration validation functions.
package config

import (
	"fmt"
	"strings"

	"github.com/spf13/viper"
)

// ValidateConfig validates a single configuration key-value pair.
// Used when setting configuration values via CLI.
func ValidateConfig(key, value string) error {
	switch key {
	case KeyDefaultMode:
		if value != "dev" && value != "prod" {
			return fmt.Errorf("default-mode must be 'dev' or 'prod'")
		}
	case KeyStopTimeout:
		var timeout int
		if _, err := fmt.Sscanf(value, "%d", &timeout); err != nil || timeout < 0 {
			return fmt.Errorf("stop-timeout must be a positive integer")
		}
	case KeyImage:
		if value == "" {
			return fmt.Errorf("image cannot be empty")
		}
	}
	return nil
}

// ValidateAllConfig validates all configuration at startup.
// This implements fail-fast behavior per 12-Factor App principles.
func ValidateAllConfig() error {
	mode := viper.GetString(KeyDefaultMode)
	if mode != "prod" && mode != "dev" {
		return fmt.Errorf("invalid %s: must be 'prod' or 'dev', got '%s'", KeyDefaultMode, mode)
	}

	timeout := viper.GetInt(KeyStopTimeout)
	if timeout < 0 {
		return fmt.Errorf("invalid %s: must be non-negative, got %d", KeyStopTimeout, timeout)
	}

	image := viper.GetString(KeyImage)
	if image == "" {
		return fmt.Errorf("invalid %s: cannot be empty", KeyImage)
	}

	return nil
}

// IsSensitiveKey returns true if the key contains sensitive data.
// Used to mask values in output.
func IsSensitiveKey(key string) bool {
	sensitiveKeys := []string{
		KeyAPIKey,
		KeyGitHubToken,
		KeyTavilyAPIKey,
	}
	keyLower := strings.ToLower(key)
	for _, sensitive := range sensitiveKeys {
		if strings.Contains(keyLower, sensitive) {
			return true
		}
	}
	return false
}
