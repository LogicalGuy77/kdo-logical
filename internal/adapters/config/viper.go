// Package config provides configuration adapter implementations for the ConfigProvider port.
// This package handles all Viper interactions and follows 12-Factor App principles
// by reading configuration from environment variables.
package config

import (
	"github.com/actualyze-ai/kdo/internal/usecases/ports"
	"github.com/spf13/viper"
)

// ViperAdapter implements ports.ConfigProvider using Viper.
// It delegates all configuration operations to the viper package,
// which handles environment variables, config files, and defaults.
type ViperAdapter struct{}

// NewViperAdapter creates a new ViperAdapter.
func NewViperAdapter() *ViperAdapter {
	return &ViperAdapter{}
}

// GetString returns a string configuration value for the given key.
// Returns an empty string if the key is not set.
func (a *ViperAdapter) GetString(key string) string {
	return viper.GetString(key)
}

// GetInt returns an integer configuration value for the given key.
// Returns 0 if the key is not set or cannot be parsed as an integer.
func (a *ViperAdapter) GetInt(key string) int {
	return viper.GetInt(key)
}

// GetBool returns a boolean configuration value for the given key.
// Returns false if the key is not set or cannot be parsed as a boolean.
func (a *ViperAdapter) GetBool(key string) bool {
	return viper.GetBool(key)
}

// IsSet returns true if the key has a value configured.
// This allows distinguishing between an unset key and a key set to a zero value.
func (a *ViperAdapter) IsSet(key string) bool {
	return viper.IsSet(key)
}

// Ensure interface compliance at compile time.
var _ ports.ConfigProvider = (*ViperAdapter)(nil)
