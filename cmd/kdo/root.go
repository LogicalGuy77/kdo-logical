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
	cfgFile   string
	verbose   bool
	quiet     bool
	noColor   bool
	sessionID string
)

var rootCmd = &cobra.Command{
	Use:   "kdo",
	Short: "KodeOps - AI-powered SDLC automation",
	Long: `kdo is an AI-powered SDLC automation platform built on OpenCode.

Requires OpenCode to be installed separately. Install OpenCode from:
  https://github.com/sst/opencode

Examples:
  kdo start                # Start OpenCode TUI
  kdo status               # Check installation status
  kdo doctor               # Diagnose installation issues
  kdo version              # Show version information`,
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
//   - 1: System error - API failure, I/O error, binary not found
//   - 2: User error - invalid arguments, unknown command, missing required flags
func Execute() {
	initShutdownManager()

	ctx := getShutdownContext()
	rootCmd.SetContext(ctx)

	if err := rootCmd.ExecuteContext(ctx); err != nil {
		handleExecuteError(err)
	}
}

// handleExecuteError processes errors and exits with appropriate code.
func handleExecuteError(err error) {
	if errors.Is(err, context.Canceled) {
		if verbose {
			fmt.Fprintln(os.Stderr, "Operation canceled due to shutdown")
		}
		os.Exit(0)
	}

	exitCode := 1
	if isUsageError(err) {
		exitCode = 2
	}

	if errors.Is(err, internalErrors.ErrMissingAPIKey) {
		fmt.Fprintln(os.Stderr, ui.MissingAPIKeyError())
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
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "enable verbose output")
	rootCmd.PersistentFlags().BoolVarP(&quiet, "quiet", "q", false, "suppress non-essential output")
	rootCmd.PersistentFlags().BoolVar(&noColor, "no-color", false, "disable colored output")
	rootCmd.PersistentFlags().StringVar(&sessionID, "session", "", "continue a specific OpenCode session by ID")
}

func bindFlagsToViper() {
	_ = viper.BindPFlag("verbose", rootCmd.PersistentFlags().Lookup("verbose"))
	_ = viper.BindPFlag("quiet", rootCmd.PersistentFlags().Lookup("quiet"))
	_ = viper.BindPFlag("no-color", rootCmd.PersistentFlags().Lookup("no-color"))
	_ = viper.BindPFlag("session", rootCmd.PersistentFlags().Lookup("session"))
}

func registerSubcommands() {
	rootCmd.AddCommand(startNativeCmd)
	rootCmd.AddCommand(statusNativeCmd)
	rootCmd.AddCommand(configCmd)
	rootCmd.AddCommand(versionNativeCmd)
	rootCmd.AddCommand(completionCmd)
	rootCmd.AddCommand(mcpCmd)
	rootCmd.AddCommand(lessonCmd)
	rootCmd.AddCommand(doctorNativeCmd)
}

func initConfig() {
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

	if err := configadapter.ValidateAllConfig(); err != nil {
		fmt.Fprintln(os.Stderr, ui.RenderError("Config validation error", err.Error(), []string{"Check your configuration values."}))
		os.Exit(1)
	}
}

// isUsageError determines if an error is a user/usage error (exit code 2).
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
