package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/actualyze-ai/kdo/embedded"
	configadapter "github.com/actualyze-ai/kdo/internal/adapters/config"
	"github.com/actualyze-ai/kdo/internal/opencode"
	"github.com/spf13/cobra"
)

var (
	startNativeWorkdir string
)

var startNativeCmd = &cobra.Command{
	Use:   "start",
	Short: "Start OpenCode TUI",
	Long: `Start the OpenCode TUI.

This command launches OpenCode as a native subprocess.
OpenCode must be installed separately before using this command.

Install OpenCode from: https://github.com/sst/opencode

Examples:
  kdo start
  kdo start --workdir /path/to/workspace
  kdo start --verbose`,
	RunE: runStartNative,
}

func init() {
	startNativeCmd.Flags().StringVar(&startNativeWorkdir, "workdir", "", "workspace directory")
	// Note: --verbose/-v is inherited from root command's persistent flags
}

func runStartNative(cmd *cobra.Command, _ []string) error {
	ctx := cmd.Context()

	// Resolve workspace
	workspacePath, err := resolveNativeWorkspace()
	if err != nil {
		return err
	}

	// Load .env file if present
	if loadErr := opencode.LoadDotenvIfExists(workspacePath); loadErr != nil {
		printWarning(fmt.Sprintf("Failed to load .env: %v", loadErr))
	}

	// Validate required API key (checks both env var and config file)
	if apiKeyErr := configadapter.RequireAPIKey(); apiKeyErr != nil {
		return apiKeyErr
	}

	// Check if OpenCode is installed
	binaryPath, err := findOpenCodeBinary()
	if err != nil {
		return err
	}

	// Get config manager
	configMgr, err := opencode.NewConfigManager()
	if err != nil {
		return fmt.Errorf("creating config manager: %w", err)
	}

	// Ensure global config directory exists and has defaults
	if err := ensureGlobalConfigWithDefaults(configMgr); err != nil {
		return fmt.Errorf("initializing config: %w", err)
	}

	// Start OpenCode with workspace config support
	return startOpenCodeWithWorkspaceConfig(ctx, binaryPath, workspacePath, configMgr)
}

// resolveNativeWorkspace resolves the workspace path for native mode.
func resolveNativeWorkspace() (string, error) {
	path := startNativeWorkdir
	if path == "" {
		var err error
		path, err = os.Getwd()
		if err != nil {
			return "", fmt.Errorf("getting current directory: %w", err)
		}
	}

	if err := opencode.ValidateWorkspace(path); err != nil {
		return "", err
	}

	return path, nil
}

// findOpenCodeBinary locates the OpenCode binary and returns an error if not found.
func findOpenCodeBinary() (string, error) {
	bm, err := opencode.NewBinaryManager()
	if err != nil {
		return "", fmt.Errorf("creating binary manager: %w", err)
	}

	binaryPath, err := bm.GetBinaryPath()
	if err != nil {
		return "", fmt.Errorf("getting binary path: %w", err)
	}

	if !opencode.IsBinaryInstalled(binaryPath) {
		return "", fmt.Errorf("OpenCode not found at %s\n\nInstall OpenCode from: https://github.com/sst/opencode", binaryPath)
	}

	if verbose {
		printInfo(fmt.Sprintf("Using OpenCode at %s", binaryPath))
	}

	return binaryPath, nil
}

// startOpenCodeWithWorkspaceConfig starts the OpenCode TUI subprocess
// with support for workspace config (Req 3.3, 3.4, 7.5).
func startOpenCodeWithWorkspaceConfig(ctx context.Context, binaryPath, workspacePath string, configMgr opencode.ConfigManager) error {
	pm := opencode.NewProcessManager()

	// Build environment with workspace config support (Req 3.3, 7.5)
	env := buildOpenCodeEnvironment(workspacePath, configMgr)

	opts := opencode.StartOptions{
		BinaryPath:  binaryPath,
		WorkDir:     workspacePath,
		ConfigDir:   configMgr.GetGlobalConfigPath(),
		Environment: env,
	}

	if verbose {
		printInfo(fmt.Sprintf("Starting OpenCode in %s", workspacePath))
		if opencode.HasWorkspaceConfig(workspacePath) {
			printInfo(fmt.Sprintf("Using workspace config from %s/.kdo", workspacePath))
		}
	}

	err := pm.Start(ctx, opts)
	if err != nil {
		exitCode := opencode.GetExitCode(err)
		if exitCode != 0 {
			os.Exit(exitCode)
		}
		return err
	}

	return nil
}

// buildOpenCodeEnvironment builds environment variables for OpenCode
// including workspace config path (Req 3.3, 3.4, 7.5).
func buildOpenCodeEnvironment(workspacePath string, configMgr opencode.ConfigManager) map[string]string {
	env := make(map[string]string)

	// Set global config path
	env["OPENCODE_CONFIG_DIR"] = configMgr.GetGlobalConfigPath()

	// If workspace has .kdo directory, set workspace config path (Req 3.3, 7.5)
	// OpenCode will merge workspace config over global config
	if opencode.HasWorkspaceConfig(workspacePath) {
		workspaceConfigPath := configMgr.GetWorkspaceConfigPath(workspacePath)
		env["OPENCODE_WORKSPACE_CONFIG_DIR"] = workspaceConfigPath
	}

	return env
}

// ensureGlobalConfigWithDefaults ensures the global config directory exists
// and deploys default agents, commands, and skills on first run.
func ensureGlobalConfigWithDefaults(configMgr opencode.ConfigManager) error {
	globalPath := configMgr.GetGlobalConfigPath()

	// Check if defaults have already been deployed
	if defaultsAlreadyDeployed(globalPath) {
		return configMgr.EnsureGlobalConfigDir()
	}

	// First run - deploy defaults
	if verbose {
		printInfo("First run detected, deploying default agents, commands, and skills...")
	}

	if err := configMgr.EnsureGlobalConfigDir(); err != nil {
		return err
	}

	if err := embedded.ExtractDefaults(globalPath); err != nil {
		return fmt.Errorf("deploying defaults: %w", err)
	}

	if verbose {
		printInfo(fmt.Sprintf("Defaults deployed to %s", globalPath))
	}

	return nil
}

// defaultsAlreadyDeployed checks if defaults have been deployed by looking
// for the presence of key directories with content.
// Note: Even if this returns false, extractFile() will skip existing files
// to preserve user customizations.
func defaultsAlreadyDeployed(globalPath string) bool {
	// Check multiple directories - any one with content indicates deployment
	dirs := []string{"agents", "commands", "skills", "templates"}

	for _, dir := range dirs {
		dirPath := filepath.Join(globalPath, dir)
		entries, err := os.ReadDir(dirPath)
		if err == nil && len(entries) > 0 {
			return true
		}
	}

	return false
}
