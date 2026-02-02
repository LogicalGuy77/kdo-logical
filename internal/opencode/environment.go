package opencode

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/joho/godotenv"
)

// Error types for environment handling.
var (
	ErrMissingAPIKey = errors.New("required API key not set")
)

// RequiredEnvVars are environment variables that must be set.
var RequiredEnvVars = []string{
	"OPENROUTER_API_KEY",
}

// OptionalEnvVars are passed through if present.
var OptionalEnvVars = []string{
	"GITHUB_TOKEN",
	"EXA_API_KEY",
	"TAVILY_API_KEY",
	"OPENROUTER_MODEL",
}

// KDOEnvVars are kdo-specific configuration variables.
var KDOEnvVars = []string{
	"KDO_VERBOSE",
	"KDO_QUIET",
	"KDO_NO_COLOR",
	"KDO_SESSION_ID",
	"KDO_ENABLE_TAVILY",
}

// LoadDotenvIfExists loads .env file from workspace if it exists.
// Uses godotenv library - no custom parsing needed.
func LoadDotenvIfExists(workspacePath string) error {
	envPath := filepath.Join(workspacePath, ".env")

	if _, err := os.Stat(envPath); os.IsNotExist(err) {
		return nil // No .env file, that's fine
	}

	if err := godotenv.Load(envPath); err != nil {
		return fmt.Errorf("loading .env file: %w", err)
	}

	return nil
}

// ValidateRequiredEnvVars checks that all required env vars are set.
func ValidateRequiredEnvVars() error {
	for _, key := range RequiredEnvVars {
		if os.Getenv(key) == "" {
			return fmt.Errorf("%w: %s", ErrMissingAPIKey, key)
		}
	}
	return nil
}

// BuildOpenCodeEnv prepares environment variables for OpenCode subprocess.
func BuildOpenCodeEnv(globalConfigPath string) []string {
	env := os.Environ()

	// Add OPENCODE_CONFIG_DIR to point OpenCode to our config
	env = append(env, fmt.Sprintf("OPENCODE_CONFIG_DIR=%s", globalConfigPath))

	return env
}

// GetEnvWithDefault returns the environment variable value or a default.
func GetEnvWithDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// IsEnvSet returns true if the environment variable is set and non-empty.
func IsEnvSet(key string) bool {
	return os.Getenv(key) != ""
}

// GetRequiredEnv returns the value of a required environment variable.
// Returns an error if the variable is not set.
func GetRequiredEnv(key string) (string, error) {
	value := os.Getenv(key)
	if value == "" {
		return "", fmt.Errorf("%w: %s", ErrMissingAPIKey, key)
	}
	return value, nil
}

// CollectEnvVars collects specified environment variables into a map.
// Only includes variables that are set.
func CollectEnvVars(keys []string) map[string]string {
	result := make(map[string]string)

	for _, key := range keys {
		if value := os.Getenv(key); value != "" {
			result[key] = value
		}
	}

	return result
}

// MergeEnvMaps merges multiple environment variable maps.
// Later maps override earlier ones.
func MergeEnvMaps(maps ...map[string]string) map[string]string {
	result := make(map[string]string)

	for _, m := range maps {
		for k, v := range m {
			result[k] = v
		}
	}

	return result
}

// EnvMapToSlice converts a map of environment variables to a slice.
// Format: KEY=VALUE
func EnvMapToSlice(env map[string]string) []string {
	result := make([]string, 0, len(env))

	for k, v := range env {
		result = append(result, fmt.Sprintf("%s=%s", k, v))
	}

	return result
}
