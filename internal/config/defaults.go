package config

import "github.com/spf13/viper"

// SetDefaults registers default configuration values with Viper.
func SetDefaults() {
	viper.SetDefault("default-mode", "prod")
	viper.SetDefault("image", "ghcr.io/actualyze-ai/kdo")
	viper.SetDefault("image-tag", "latest")
	viper.SetDefault("container-name", "kdo")
	viper.SetDefault("stop-timeout", 10)
	viper.SetDefault("verbose", false)
	viper.SetDefault("quiet", false)
	viper.SetDefault("no-color", false)
}
