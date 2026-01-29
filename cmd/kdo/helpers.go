package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/actualyze-ai/kdo/internal/ui"
)

// printInfo prints an info message to stdout.
func printInfo(msg string) {
	fmt.Println(ui.StyleInfo.Render(ui.IconInfo + " " + msg))
}

// printSuccess prints a success message to stdout.
func printSuccess(msg string) {
	fmt.Println(ui.StyleSuccess.Render(ui.IconSuccess + " " + msg))
}

// printWarning prints a warning message to stderr.
func printWarning(msg string) {
	fmt.Fprintln(os.Stderr, ui.StyleWarning.Render(ui.IconWarning+" "+msg))
}

// loadConfigFileValues loads configuration values from the config file.
func loadConfigFileValues() map[string]interface{} {
	return make(map[string]interface{})
}

// maskSensitiveValue masks sensitive values like API keys.
func maskSensitiveValue(value string) string {
	if len(value) > 8 {
		return value[:4] + "****" + value[len(value)-4:]
	}
	return "****"
}

// configSource returns the source of a configuration value.
func configSource(key string, flagChanged bool, fileValues map[string]interface{}) string {
	if flagChanged {
		return "flag"
	}
	if _, ok := fileValues[key]; ok {
		return "config file"
	}
	envKey := "KDO_" + strings.ToUpper(strings.ReplaceAll(key, "-", "_"))
	if os.Getenv(envKey) != "" {
		return "environment"
	}
	return "default"
}

// executeOpenCodeCommand executes an OpenCode slash command.
// Returns an error as this functionality is not yet implemented in native mode.
func executeOpenCodeCommand(group, command string, _ []string) error {
	return fmt.Errorf("command /%s/%s not yet implemented in native mode - use 'kdo start' to run OpenCode interactively", group, command)
}
