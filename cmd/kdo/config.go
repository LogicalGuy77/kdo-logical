package main

import (
	"fmt"
	"os"
	"strings"

	configadapter "github.com/actualyze-ai/kdo/internal/adapters/config"
	internalErrors "github.com/actualyze-ai/kdo/internal/errors"
	"github.com/actualyze-ai/kdo/internal/opencode"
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

var configMigrateCmd = &cobra.Command{
	Use:   "migrate",
	Short: "Interactive migration helper for search providers",
	Long: `Guide users through migrating from TAVILY to EXA search provider.

Examples:
  kdo config migrate`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return runMigrationHelper()
	},
}

func runMigrationHelper() error {
	// Load .env file if it exists in current workspace
	cwd, _ := os.Getwd()
	_ = opencode.LoadDotenvIfExists(cwd)

	hasTavily := os.Getenv("TAVILY_API_KEY") != ""
	hasEXA := os.Getenv("EXA_API_KEY") != ""
	enableTavily := strings.ToLower(os.Getenv("KDO_ENABLE_TAVILY")) == "true"

	// Print header
	fmt.Println()
	fmt.Println("═══════════════════════════════════════════════")
	fmt.Println("  KodeOps v0.2.0 Migration Helper")
	fmt.Println("═══════════════════════════════════════════════")
	fmt.Println()

	// Check current state
	if !hasTavily && hasEXA {
		printSuccess("You're already using the recommended EXA search provider!")
		fmt.Println()
		fmt.Println("No migration needed. EXA_API_KEY is configured.")
		return nil
	}

	if !hasTavily && !hasEXA {
		printInfo("No search provider configured.")
		fmt.Println()
		fmt.Println("To enable web search, set one of:")
		fmt.Println("  • EXA_API_KEY (recommended) - Get key at: https://exa.ai/api")
		fmt.Println("  • TAVILY_API_KEY (legacy) - Set KDO_ENABLE_TAVILY=true")
		return nil
	}

	// TAVILY detected
	if hasTavily {
		return handleTavilyMigration(hasEXA, enableTavily)
	}

	return nil
}

func handleTavilyMigration(hasEXA, enableTavily bool) error {
	tavilyValue := os.Getenv("TAVILY_API_KEY")
	maskedTavily := maskSensitiveValue(tavilyValue)

	fmt.Println("TAVILY MCP detected in your configuration.")
	fmt.Println("We recommend migrating to OpenCode's native EXA integration for:")
	fmt.Println("  ✓ Better performance (native vs MCP)")
	fmt.Println("  ✓ Simplified configuration")
	fmt.Println("  ✓ Reduced container overhead")
	fmt.Println()
	fmt.Printf("Current: TAVILY_API_KEY=%s\n", maskedTavily)
	fmt.Println()

	showMigrationOptions()

	// Get user choice
	fmt.Print("Choice [1]: ")
	var choice string
	if _, err := fmt.Scanln(&choice); err != nil && choice == "" {
		choice = "1"
	}

	if choice == "" {
		choice = "1"
	}

	handleMigrationChoice(choice, hasEXA, enableTavily, maskedTavily)

	fmt.Println()
	return nil
}

func showMigrationOptions() {
	fmt.Println("[1] Migrate to EXA (recommended)")
	fmt.Println("    - Get EXA API key at: https://exa.ai/api")
	fmt.Println("    - More powerful search with AI-native features")
	fmt.Println("    - Native OpenCode integration")
	fmt.Println()
	fmt.Println("[2] Keep TAVILY (legacy mode)")
	fmt.Println("    - Set KDO_ENABLE_TAVILY=true")
	fmt.Println("    - TAVILY MCP will be installed on demand")
	fmt.Println("    - Not recommended for new projects")
	fmt.Println()
	fmt.Println("[3] Skip migration")
	fmt.Println()
}

func handleMigrationChoice(choice string, hasEXA, enableTavily bool, maskedTavily string) {
	switch choice {
	case "1":
		fmt.Println()
		if hasEXA {
			printSuccess("EXA_API_KEY already configured!")
			fmt.Println()
			fmt.Println("To complete migration:")
			fmt.Println("  1. Remove TAVILY_API_KEY from your environment")
			fmt.Println("  2. Restart kdo")
		} else {
			fmt.Println("To complete migration:")
			fmt.Println("  1. Get your EXA API key from: https://exa.ai/api")
			fmt.Println("  2. Set: export EXA_API_KEY=your-key-here")
			fmt.Println("  3. Remove: unset TAVILY_API_KEY")
			fmt.Println("  4. Restart kdo")
		}

	case "2":
		fmt.Println()
		if enableTavily {
			printInfo("TAVILY is already enabled (KDO_ENABLE_TAVILY=true)")
		} else {
			fmt.Println("To keep using TAVILY:")
			fmt.Println("  1. Add to your environment: export KDO_ENABLE_TAVILY=true")
			fmt.Println("  2. Keep: TAVILY_API_KEY=" + maskedTavily)
			fmt.Println("  3. Restart kdo")
		}

	case "3":
		fmt.Println()
		fmt.Println("Migration skipped. You can run 'kdo config migrate' again later.")

	default:
		fmt.Println()
		printWarning("Invalid choice. Migration canceled.")
	}
}

func init() {
	configCmd.AddCommand(configListCmd)
	configCmd.AddCommand(configGetCmd)
	configCmd.AddCommand(configSetCmd)
	configCmd.AddCommand(configUnsetCmd)
	configCmd.AddCommand(configInitCmd)
	configCmd.AddCommand(configPathCmd)
	configCmd.AddCommand(configMigrateCmd)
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
