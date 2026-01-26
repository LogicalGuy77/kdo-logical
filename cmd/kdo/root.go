package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/actualyze-ai/kdo/internal/config"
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
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		exitCode := 1
		if isUsageError(err) {
			exitCode = 2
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

	config.SetDefaults()
}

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
