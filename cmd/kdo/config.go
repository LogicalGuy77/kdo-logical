package main

import (
	"fmt"
	"os"
	"strings"

	configadapter "github.com/actualyze-ai/kdo/internal/adapters/config"
	internalErrors "github.com/actualyze-ai/kdo/internal/errors"
	"github.com/actualyze-ai/kdo/internal/ui"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var configCmd = &cobra.Command{
	Use:   "config",
	Short: "Manage kdo configuration",
	Long: `View and update kdo configuration settings.

Examples:
  kdo config list
  kdo config get image
  kdo config set default-mode dev
  kdo config unset image`,
}

var configListCmd = &cobra.Command{
	Use:   "list",
	Short: "List configuration values",
	Long: `List all configuration values with their sources.

Examples:
  kdo config list`,
	RunE: func(cmd *cobra.Command, args []string) error {
		keys := configKeys()
		fileValues := loadConfigFileValues()

		flagChanged := map[string]bool{
			"verbose":  rootCmd.PersistentFlags().Changed("verbose"),
			"quiet":    rootCmd.PersistentFlags().Changed("quiet"),
			"no-color": rootCmd.PersistentFlags().Changed("no-color"),
		}

		table := ui.NewTable("Key", "Value", "Source")
		for _, key := range keys {
			value := fmt.Sprintf("%v", viper.Get(key))
			if configadapter.IsSensitiveKey(key) {
				value = maskSensitiveValue(value)
			}
			source := configSource(key, flagChanged[key], fileValues)
			table.AddRow(key, value, source)
		}

		fmt.Println(table.Render())
		return nil
	},
}

var configGetCmd = &cobra.Command{
	Use:   "get <key>",
	Short: "Get a configuration value",
	Long: `Get a specific configuration value.

Examples:
  kdo config get image`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		key := args[0]
		fileValues := loadConfigFileValues()
		flagChanged := rootCmd.PersistentFlags().Changed(key)
		value := fmt.Sprintf("%v", viper.Get(key))
		if configadapter.IsSensitiveKey(key) {
			value = maskSensitiveValue(value)
		}
		source := configSource(key, flagChanged, fileValues)
		printInfo(fmt.Sprintf("%s = %s (%s)", key, value, source))
		return nil
	},
}

var configSetCmd = &cobra.Command{
	Use:   "set <key> <value>",
	Short: "Set a configuration value",
	Long: `Set a configuration value in the config file.

Examples:
  kdo config set image ghcr.io/actualyze-ai/kdo
  kdo config set default-mode dev`,
	Args: cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		key := args[0]
		value := args[1]
		if err := configadapter.ValidateConfig(key, value); err != nil {
			return &internalErrors.ConfigError{Key: key, Value: value, Message: err.Error()}
		}
		if configadapter.IsSensitiveKey(key) {
			printWarning("Storing sensitive values in config files is not recommended. Prefer environment variables.")
		}
		if err := configadapter.SaveConfig(key, value); err != nil {
			return err
		}
		printSuccess(fmt.Sprintf("Set %s", key))
		return nil
	},
}

var configUnsetCmd = &cobra.Command{
	Use:   "unset <key>",
	Short: "Unset a configuration value",
	Long: `Remove a configuration key from the config file.

Examples:
  kdo config unset image`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		key := args[0]
		if err := configadapter.RemoveConfig(key); err != nil {
			return err
		}
		printSuccess(fmt.Sprintf("Removed %s", key))
		return nil
	},
}

var configInitCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize a default config file",
	Long: `Create a default config file with commented examples.

Examples:
  kdo config init`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := configadapter.EnsureConfigDir(); err != nil {
			return err
		}
		path := configadapter.Path()
		if _, err := os.Stat(path); err == nil {
			printInfo(fmt.Sprintf("Config already exists at %s", path))
			return nil
		}

		content := strings.Join([]string{
			"# KodeOps CLI configuration",
			"# Prefer environment variables for sensitive values.",
			"",
			"# api-key: sk-or-v1-xxxxx",
			"# model: anthropic/claude-sonnet-4",
			"# github-token: ghp_xxxxx",
			"# tavily-api-key: tvly-xxxxx",
			"",
			"default-mode: prod",
			"image: ghcr.io/actualyze-ai/kdo",
			"image-tag: latest",
			"container-name: kdo",
			"# workdir: /path/to/workspace",
			"# stop-timeout: 10",
			"# verbose: false",
			"# quiet: false",
			"# no-color: false",
		}, "\n") + "\n"

		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			return err
		}
		printSuccess(fmt.Sprintf("Created config at %s", path))
		return nil
	},
}

var configPathCmd = &cobra.Command{
	Use:   "path",
	Short: "Show the config file path",
	Long: `Display the current configuration file path.

Examples:
  kdo config path`,
	RunE: func(cmd *cobra.Command, args []string) error {
		path := viper.ConfigFileUsed()
		if path == "" {
			path = configadapter.Path()
		}
		if _, err := os.Stat(path); err == nil {
			printInfo(fmt.Sprintf("%s (exists)", path))
			return nil
		}
		printInfo(fmt.Sprintf("%s (not found)", path))
		return nil
	},
}

func init() {
	configCmd.AddCommand(configListCmd)
	configCmd.AddCommand(configGetCmd)
	configCmd.AddCommand(configSetCmd)
	configCmd.AddCommand(configUnsetCmd)
	configCmd.AddCommand(configInitCmd)
	configCmd.AddCommand(configPathCmd)
}

func configKeys() []string {
	return []string{
		"api-key",
		"model",
		"github-token",
		"tavily-api-key",
		"default-mode",
		"image",
		"image-tag",
		"workdir",
		"container-name",
		"verbose",
		"quiet",
		"no-color",
		"stop-timeout",
	}
}
