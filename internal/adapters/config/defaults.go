// Package config provides configuration adapter implementations for the ConfigProvider port.
// This file contains configuration defaults and utility functions.
package config

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/viper"
)

// Configuration key constants for type-safe access.
const (
	// Container configuration keys.
	KeyDefaultMode   = "default-mode"
	KeyImage         = "image"
	KeyImageTag      = "image-tag"
	KeyContainerName = "container-name"
	KeyStopTimeout   = "stop-timeout"
	KeyWorkDir       = "workdir"

	// Output configuration keys.
	KeyVerbose = "verbose"
	KeyQuiet   = "quiet"
	KeyNoColor = "no-color"

	// Credential configuration keys.
	KeyAPIKey       = "api-key"
	KeyModel        = "model"
	KeyGitHubToken  = "github-token"
	KeyTavilyAPIKey = "tavily-api-key"
)

// Default values for all configuration options.
const (
	DefaultMode          = "prod"
	DefaultImage         = "ghcr.io/actualyze-ai/kdo"
	DefaultImageTag      = "latest"
	DefaultContainerName = "kdo"
	DefaultStopTimeout   = 10
	DefaultVerbose       = false
	DefaultQuiet         = false
	DefaultNoColor       = false
	DefaultModel         = "anthropic/claude-sonnet-4"
)

// SetDefaults registers default configuration values with Viper.
func SetDefaults() {
	viper.SetDefault(KeyDefaultMode, DefaultMode)
	viper.SetDefault(KeyImage, DefaultImage)
	viper.SetDefault(KeyImageTag, DefaultImageTag)
	viper.SetDefault(KeyContainerName, DefaultContainerName)
	viper.SetDefault(KeyStopTimeout, DefaultStopTimeout)
	viper.SetDefault(KeyVerbose, DefaultVerbose)
	viper.SetDefault(KeyQuiet, DefaultQuiet)
	viper.SetDefault(KeyNoColor, DefaultNoColor)
}

// GetEnvVarName returns the environment variable name for a config key.
func GetEnvVarName(key string) string {
	return "KDO_" + strings.ToUpper(strings.ReplaceAll(key, "-", "_"))
}

// GetExternalEnvVars returns a list of external service environment variables.
func GetExternalEnvVars() []string {
	return []string{
		"OPENROUTER_API_KEY",
		"OPENROUTER_MODEL",
		"GITHUB_TOKEN",
		"TAVILY_API_KEY",
		"DOCKER_HOST",
	}
}

// GetAllConfigKeys returns all configuration keys for documentation.
func GetAllConfigKeys() []string {
	return []string{
		KeyDefaultMode,
		KeyImage,
		KeyImageTag,
		KeyContainerName,
		KeyStopTimeout,
		KeyWorkDir,
		KeyVerbose,
		KeyQuiet,
		KeyNoColor,
		KeyAPIKey,
		KeyModel,
		KeyGitHubToken,
		KeyTavilyAPIKey,
	}
}

// RequireAPIKey checks that the OpenRouter API key is configured.
func RequireAPIKey() error {
	if key := os.Getenv("OPENROUTER_API_KEY"); key != "" {
		return nil
	}
	if key := viper.GetString(KeyAPIKey); key != "" {
		return nil
	}
	return fmt.Errorf("OPENROUTER_API_KEY is required but not set; " +
		"set it via environment variable or 'kdo config set api-key <key>'")
}
