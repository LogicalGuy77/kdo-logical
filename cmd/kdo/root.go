package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	configadapter "github.com/actualyze-ai/kdo/internal/adapters/config"
	internalErrors "github.com/actualyze-ai/kdo/internal/errors"
	"github.com/actualyze-ai/kdo/internal/ui"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var (
	cfgFile         string
	verbose         bool
	quiet           bool
	noColor         bool
	noStop          bool
	continueSession bool
	containerName   string
	sessionID       string
)

var rootCmd = &cobra.Command{
	Use:   "kdo",
	Short: "KodeOps Container Lifecycle Manager",
	Long: `kdo manages the complete lifecycle of the KodeOps Docker container.

KodeOps is an AI-powered SDLC automation platform built on OpenCode.
Use kdo to install, start, stop, and interact with the KodeOps container
without needing to know Docker commands.

Examples:
  kdo install              # Pull the latest KodeOps container image
  kdo start                # Start KodeOps in interactive mode
  kdo start --dev          # Start in development mode with hot-reloading
  kdo status               # Check container status
  kdo logs -f              # Follow container logs
  kdo exec bash            # Open a shell in the container
  kdo stop                 # Stop the running container`,
	SilenceUsage:  true,
	SilenceErrors: true,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		if noColor || viper.GetBool("no-color") || !ui.ColorEnabled() {
			ui.DisableColors()
		} else {
			ui.EnableColors()
		}
		return nil
	},
}

// Execute runs the root command.
// Exit codes follow 12-Factor App principles (Factor IX: Disposability):
//   - 0: Success - command completed successfully
//   - 1: System error - Docker not running, API failure, I/O error, image not found
//   - 2: User error - invalid arguments, unknown command, missing required flags
//
// Graceful shutdown is handled via SIGTERM/SIGINT signals:
//   - In-progress operations complete within DefaultShutdownTimeout (10s)
//   - All resources (Docker clients, file handles) are released
//   - Maximum shutdown time is MaxShutdownTimeout (30s)
func Execute() {
	// Initialize graceful shutdown handling per 12-Factor App Factor IX: Disposability.
	// This sets up SIGTERM/SIGINT handlers and provides a cancellable context.
	initShutdownManager()

	// Set the shutdown-aware context on the root command.
	// All subcommands will inherit this context via cmd.Context().
	ctx := getShutdownContext()
	rootCmd.SetContext(ctx)

	if err := rootCmd.ExecuteContext(ctx); err != nil {
		handleExecuteError(err)
	}
	// Success: implicit exit code 0
}

// handleExecuteError processes errors from command execution and exits with appropriate code.
func handleExecuteError(err error) {
	// Check for context cancellation (graceful shutdown)
	if errors.Is(err, context.Canceled) {
		if verbose {
			fmt.Fprintln(os.Stderr, "Operation canceled due to shutdown")
		}
		os.Exit(0) // Graceful shutdown is not an error
	}

	exitCode := 1 // Default to system error
	if isUsageError(err) {
		exitCode = 2 // User error
	}

	if errors.Is(err, internalErrors.ErrDockerNotRunning) {
		fmt.Fprintln(os.Stderr, ui.DockerNotRunningError())
		os.Exit(exitCode)
	}
	if errors.Is(err, internalErrors.ErrMissingAPIKey) {
		fmt.Fprintln(os.Stderr, ui.MissingAPIKeyError())
		os.Exit(exitCode)
	}
	if errors.Is(err, internalErrors.ErrContainerNotRunning) {
		fmt.Fprintln(os.Stderr, ui.NoContainerRunningError())
		os.Exit(exitCode)
	}
	if errors.Is(err, internalErrors.ErrImageNotFound) {
		imageName := "ghcr.io/actualyze-ai/kdo"
		if _, after, ok := strings.Cut(err.Error(), ": "); ok && after != "" {
			imageName = after
		}
		fmt.Fprintln(os.Stderr, ui.ImageNotFoundError(imageName))
		os.Exit(exitCode)
	}

	fmt.Fprintln(os.Stderr, ui.RenderError("Error", err.Error(), []string{"Run 'kdo --help' for usage."}))
	os.Exit(exitCode)
}

func init() {
	cobra.OnInitialize(initConfig)
	registerPersistentFlags()
	bindFlagsToViper()
	registerSubcommands()
}

func registerPersistentFlags() {
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is $HOME/.kdo/config.yaml)")
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "enable verbose output for debugging")
	rootCmd.PersistentFlags().BoolVarP(&quiet, "quiet", "q", false, "suppress non-essential output")
	rootCmd.PersistentFlags().BoolVar(&noColor, "no-color", false, "disable colored output")
	rootCmd.PersistentFlags().BoolVar(&noStop, "no-stop", false, "keep container running after command completion")
	rootCmd.PersistentFlags().BoolVar(&continueSession, "continue", false, "continue the most recent OpenCode session")
	rootCmd.PersistentFlags().StringVar(&containerName, "container", "", "use specified container for command execution")
	rootCmd.PersistentFlags().StringVar(&sessionID, "session", "", "continue a specific OpenCode session by ID")
}

func bindFlagsToViper() {
	_ = viper.BindPFlag("verbose", rootCmd.PersistentFlags().Lookup("verbose"))
	_ = viper.BindPFlag("quiet", rootCmd.PersistentFlags().Lookup("quiet"))
	_ = viper.BindPFlag("no-color", rootCmd.PersistentFlags().Lookup("no-color"))
	_ = viper.BindPFlag("no-stop", rootCmd.PersistentFlags().Lookup("no-stop"))
	_ = viper.BindPFlag("continue", rootCmd.PersistentFlags().Lookup("continue"))
	_ = viper.BindPFlag("container", rootCmd.PersistentFlags().Lookup("container"))
	_ = viper.BindPFlag("session", rootCmd.PersistentFlags().Lookup("session"))
}

func registerSubcommands() {
	rootCmd.AddCommand(installCmd)
	rootCmd.AddCommand(uninstallCmd)
	rootCmd.AddCommand(startCmd)
	rootCmd.AddCommand(stopCmd)
	rootCmd.AddCommand(statusCmd)
	rootCmd.AddCommand(logsCmd)
	rootCmd.AddCommand(execCmd)
	rootCmd.AddCommand(attachCmd)
	rootCmd.AddCommand(configCmd)
	rootCmd.AddCommand(versionCmd)
	rootCmd.AddCommand(cleanCmd)
	rootCmd.AddCommand(completionCmd)
	rootCmd.AddCommand(mcpCmd)
	rootCmd.AddCommand(lessonCmd)
	rootCmd.AddCommand(doctorCmd)
}

func initConfig() {
	// Set defaults first so they're available even if config file is missing.
	// This follows 12-Factor App principle III: sensible defaults for optional config.
	configadapter.SetDefaults()

	if cfgFile != "" {
		viper.SetConfigFile(cfgFile)
	} else {
		home, err := os.UserHomeDir()
		cobra.CheckErr(err)

		configDir := filepath.Join(home, ".kdo")
		viper.AddConfigPath(configDir)
		viper.SetConfigType("yaml")
		viper.SetConfigName("config")
	}

	// Enable environment variable binding with KDO_ prefix.
	// This follows 12-Factor App principle III: Store config in the environment.
	viper.SetEnvPrefix("KDO")
	viper.SetEnvKeyReplacer(strings.NewReplacer("-", "_"))
	viper.AutomaticEnv()

	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			fmt.Fprintln(os.Stderr, ui.RenderError("Config error", err.Error(), []string{"Fix the config file or pass --config."}))
			os.Exit(1)
		}
	} else if viper.GetBool("verbose") {
		fmt.Println("Using config file:", viper.ConfigFileUsed())
	}

	// Validate configuration at startup (fail-fast per 12-Factor principles).
	if err := configadapter.ValidateAllConfig(); err != nil {
		fmt.Fprintln(os.Stderr, ui.RenderError("Config validation error", err.Error(), []string{"Check your configuration values."}))
		os.Exit(1)
	}
}

// isUsageError determines if an error is a user/usage error (exit code 2)
// vs a system error (exit code 1).
//
// User errors include:
//   - Unknown command or flag
//   - Invalid arguments
//   - Missing required arguments
//   - Custom UsageError types
//
// System errors include:
//   - Docker not running
//   - Container/image not found
//   - API failures
//   - I/O errors
func isUsageError(err error) bool {
	if err == nil {
		return false
	}
	if _, ok := err.(*internalErrors.UsageError); ok {
		return true
	}
	msg := err.Error()
	usageHints := []string{"unknown command", "unknown flag", "accepts", "requires", "invalid argument", "flag needs", "unknown shorthand"}
	for _, hint := range usageHints {
		if strings.Contains(msg, hint) {
			return true
		}
	}
	return false
}
