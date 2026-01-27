// Package ports defines interfaces for external dependencies.
// Port interfaces use only domain types from the entities package,
// ensuring the use cases layer remains independent of infrastructure concerns.
package ports

// ConfigProvider defines operations for reading configuration values.
// This port abstracts the underlying configuration source (environment variables,
// config files, etc.) from the use cases layer, following 12-Factor App principles.
//
// All methods use only primitive types (string, int, bool) to ensure the port
// interface remains independent of any specific configuration library.
type ConfigProvider interface {
	// GetString returns a string configuration value for the given key.
	// Returns an empty string if the key is not set.
	GetString(key string) string

	// GetInt returns an integer configuration value for the given key.
	// Returns 0 if the key is not set or cannot be parsed as an integer.
	GetInt(key string) int

	// GetBool returns a boolean configuration value for the given key.
	// Returns false if the key is not set or cannot be parsed as a boolean.
	GetBool(key string) bool

	// IsSet returns true if the key has a value configured.
	// This allows distinguishing between an unset key and a key set to a zero value.
	IsSet(key string) bool
}
