package config

import "fmt"

// ValidateConfig validates configuration values.
func ValidateConfig(key, value string) error {
	switch key {
	case "default-mode":
		if value != "dev" && value != "prod" {
			return fmt.Errorf("default-mode must be 'dev' or 'prod'")
		}
	case "stop-timeout":
		var timeout int
		if _, err := fmt.Sscanf(value, "%d", &timeout); err != nil || timeout < 0 {
			return fmt.Errorf("stop-timeout must be a positive integer")
		}
	case "image":
		if value == "" {
			return fmt.Errorf("image cannot be empty")
		}
	}
	return nil
}

// IsSensitiveKey returns true if the key contains sensitive data.
func IsSensitiveKey(key string) bool {
	sensitiveKeys := []string{"api-key", "github-token", "tavily-api-key"}
	for _, k := range sensitiveKeys {
		if k == key {
			return true
		}
	}
	return false
}
