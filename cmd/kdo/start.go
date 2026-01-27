package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/actualyze-ai/kdo/internal/adapters/cli"
	"github.com/actualyze-ai/kdo/internal/adapters/config"
	dockeradapter "github.com/actualyze-ai/kdo/internal/adapters/docker"
	"github.com/actualyze-ai/kdo/internal/entities"
	internalErrors "github.com/actualyze-ai/kdo/internal/errors"
	containeruc "github.com/actualyze-ai/kdo/internal/usecases/container"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var (
	startDev       bool
	startDetach    bool
	startAPIKey    string
	startWorkdir   string
	startName      string
	startImageTag  string
	startSkipLocal bool
	startUser      string
	startUID       int
	startGID       int
)

var startCmd = &cobra.Command{
	Use:   "start",
	Short: "Start the KodeOps container",
	Long: `Start the KodeOps container in production or development mode.

By default, the container runs processes as the current host user (auto-detected).
This ensures files created in the workspace are owned by you, not root.
Running as root (UID 0) is not allowed for security reasons.

Examples:
  kdo start
  kdo start --dev
  kdo start --detach
  kdo start --workdir /path/to/workspace
  kdo start --name my-kdo
  kdo start --image-tag v0.1.0-alpha.1
  kdo start --uid 1000 --gid 1000`,
	RunE: runStart,
}

func init() {
	startCmd.Flags().BoolVar(&startDev, "dev", false, "start in development mode")
	startCmd.Flags().BoolVarP(&startDetach, "detach", "d", false, "run container in background")
	startCmd.Flags().StringVar(&startAPIKey, "api-key", "", "OpenRouter API key (overrides env/config)")
	startCmd.Flags().StringVar(&startWorkdir, "workdir", "", "workspace directory to mount at /workspace")
	startCmd.Flags().StringVar(&startName, "name", "", "container name")
	startCmd.Flags().StringVar(&startImageTag, "image-tag", "", "container image tag to use (e.g., v0.1.0-alpha.1)")
	startCmd.Flags().BoolVar(&startSkipLocal, "skip-local", false, "ignore .opencode directory in workspace (use only KodeOps defaults)")
	startCmd.Flags().StringVar(&startUser, "user", "", "username to run as inside container (default: auto-detect)")
	startCmd.Flags().IntVar(&startUID, "uid", -1, "user ID to run as inside container (default: auto-detect)")
	startCmd.Flags().IntVar(&startGID, "gid", -1, "group ID to run as inside container (default: auto-detect)")
	registerContainerNameCompletion(startCmd)
}

// runStart executes the start command by wiring dependencies and delegating to the handler.
func runStart(cmd *cobra.Command, _ []string) error {
	ctx := cmd.Context()

	startConfig, err := resolveStartConfig()
	if err != nil {
		return err
	}

	dockerClient, containerRepo, err := createDockerDependencies()
	if err != nil {
		return err
	}
	defer func() { _ = dockerClient.Close() }()

	if replaceErr := handleContainerReplacement(ctx, dockerClient, startConfig); replaceErr != nil {
		return replaceErr
	}

	args := buildStartArgs(startConfig)
	result, err := executeStartHandler(ctx, containerRepo, args)
	if err != nil {
		return err
	}

	return handleStartResult(ctx, dockerClient, startConfig, result)
}

// startConfiguration holds resolved configuration for the start command.
type startConfiguration struct {
	DevMode       bool
	Detached      bool
	ContainerName string
	ImageName     string
	WorkDir       string
	HomeDir       string
	RepoRoot      string
	APIKey        string
	UserInfo      *UserInfo
	SkipLocal     bool
}

// resolveStartConfig resolves all configuration needed for the start command.
func resolveStartConfig() (*startConfiguration, error) {
	devMode := startDev || viper.GetString("default-mode") == "dev"

	apiKey, err := resolveAndValidateAPIKey()
	if err != nil {
		return nil, err
	}

	containerName, imageName, err := resolveContainerIdentity(devMode)
	if err != nil {
		return nil, err
	}

	paths, err := resolvePaths()
	if err != nil {
		return nil, err
	}

	userInfo, err := resolveUserConfig(startUser, startUID, startGID)
	if err != nil {
		return nil, fmt.Errorf("resolving user config: %w", err)
	}

	return &startConfiguration{
		DevMode:       devMode,
		Detached:      startDetach,
		ContainerName: containerName,
		ImageName:     imageName,
		WorkDir:       paths.workDir,
		HomeDir:       paths.homeDir,
		RepoRoot:      paths.repoRoot,
		APIKey:        apiKey,
		UserInfo:      userInfo,
		SkipLocal:     startSkipLocal,
	}, nil
}

// resolveAndValidateAPIKey resolves and validates the API key.
func resolveAndValidateAPIKey() (string, error) {
	apiKey, source, err := requireAPIKey(startAPIKey)
	if err != nil {
		return "", err
	}
	if source == "flag" {
		printWarning("API keys passed via --api-key may be visible in your shell history and process list.")
	}
	return apiKey, nil
}

// resolveContainerIdentity resolves container name and image name.
func resolveContainerIdentity(devMode bool) (containerName, imageName string, err error) {
	containerName = resolveContainerName(devMode, startName)
	if !dockeradapter.IsValidContainerName(containerName) {
		return "", "", internalErrors.NewUsageError("invalid container name")
	}
	imageName = resolveImageName(devMode, startImageTag)
	return containerName, imageName, nil
}

// pathConfig holds resolved path configuration.
type pathConfig struct {
	workDir  string
	homeDir  string
	repoRoot string
}

// resolvePaths resolves all path-related configuration.
func resolvePaths() (*pathConfig, error) {
	workdir, err := resolveWorkDir(startWorkdir)
	if err != nil {
		return nil, err
	}
	if _, statErr := os.Stat(workdir); statErr != nil {
		return nil, fmt.Errorf("workdir not found: %s", workdir)
	}

	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}

	repoRoot, err := os.Getwd()
	if err != nil {
		return nil, err
	}

	return &pathConfig{workDir: workdir, homeDir: homeDir, repoRoot: repoRoot}, nil
}

// createDockerDependencies creates the Docker client and container repository.
func createDockerDependencies() (*dockeradapter.Client, *dockeradapter.ContainerAdapter, error) {
	dockerClient, err := ensureDocker()
	if err != nil {
		return nil, nil, err
	}
	containerRepo := dockeradapter.NewContainerAdapter(dockerClient.Client())
	return dockerClient, containerRepo, nil
}

// handleContainerReplacement checks for and handles container replacement scenarios.
func handleContainerReplacement(ctx context.Context, client *dockeradapter.Client, cfg *startConfiguration) error {
	containers, err := client.ListKDOContainers(ctx, true)
	if err != nil {
		return err
	}

	existing, ok := selectContainerByName(containers, cfg.ContainerName)
	if !ok || existing.Image == cfg.ImageName {
		return nil
	}

	return replaceContainer(ctx, client, cfg.ContainerName, existing, cfg.ImageName)
}

// replaceContainer stops and removes an existing container for replacement.
func replaceContainer(ctx context.Context, client *dockeradapter.Client, name string, existing *dockeradapter.ContainerInfo, newImage string) error {
	printInfo(fmt.Sprintf("Replacing container %s (was using %s, now using %s)", name, existing.Image, newImage))

	if existing.State == "running" {
		if err := client.StopContainer(ctx, existing.ID, 10); err != nil {
			return fmt.Errorf("stopping old container: %w", err)
		}
	}

	if err := client.RemoveContainer(ctx, existing.ID, true); err != nil {
		return fmt.Errorf("removing old container: %w", err)
	}

	return nil
}

// buildStartArgs builds the CLI handler args from configuration.
func buildStartArgs(cfg *startConfiguration) cli.StartArgs {
	mounts := buildStartMounts(cfg.DevMode, cfg.SkipLocal, cfg.RepoRoot, cfg.WorkDir, cfg.HomeDir)

	return cli.StartArgs{
		Name:     cfg.ContainerName,
		Image:    cfg.ImageName,
		Mode:     resolveMode(cfg.DevMode),
		Detached: cfg.Detached,
		WorkDir:  cfg.WorkDir,
		EnvVars:  buildEnvVars(cfg.APIKey),
		Mounts:   convertMounts(mounts),
		Ports:    []entities.PortMapping{{HostPort: "1455", ContainerPort: "1455", Protocol: "tcp"}},
		User:     cfg.UserInfo.Username,
		UID:      cfg.UserInfo.UID,
		GID:      cfg.UserInfo.GID,
	}
}

// resolveMode converts dev flag to ContainerMode.
func resolveMode(devMode bool) entities.ContainerMode {
	if devMode {
		return entities.ContainerModeDev
	}
	return entities.ContainerModeProd
}

// convertMounts converts dockeradapter.MountConfig to entities.MountMapping.
func convertMounts(mounts []dockeradapter.MountConfig) []entities.MountMapping {
	result := make([]entities.MountMapping, len(mounts))
	for i, m := range mounts {
		result[i] = entities.MountMapping{
			Source:   m.Source,
			Target:   m.Target,
			ReadOnly: m.ReadOnly,
		}
	}
	return result
}

// executeStartHandler creates and executes the start handler.
func executeStartHandler(ctx context.Context, repo *dockeradapter.ContainerAdapter, args cli.StartArgs) (*cli.StartResult, error) {
	configAdapter := config.NewViperAdapter()
	useCase := containeruc.NewStartUseCase(repo, configAdapter)
	ui := &startUIAdapter{}
	handler := cli.NewStartHandler(useCase, ui)

	if err := handler.Handle(ctx, args); err != nil {
		return nil, err
	}

	return ui.lastResult, nil
}

// handleStartResult handles the result of the start operation.
func handleStartResult(ctx context.Context, client *dockeradapter.Client, cfg *startConfiguration, result *cli.StartResult) error {
	if result == nil {
		return nil
	}

	if !result.IsNew && result.IsRunning {
		return printExistingContainerInfo(result.ContainerName)
	}

	printSuccess(fmt.Sprintf("Started container %s (%s)", result.ContainerName, result.ContainerID[:12]))

	if cfg.Detached {
		printInfo(fmt.Sprintf("Attach with: kdo attach --name %s", result.ContainerName))
		return nil
	}

	return attachToContainer(ctx, client, result.ContainerID)
}

// printExistingContainerInfo prints info about an existing running container.
func printExistingContainerInfo(name string) error {
	printInfo(fmt.Sprintf("Container %s is already running.", name))
	printInfo(fmt.Sprintf("Attach with: kdo attach --name %s", name))
	printInfo(fmt.Sprintf("Stop with:   kdo stop --name %s", name))
	return nil
}

// attachToContainer attaches to a running container for interactive mode.
func attachToContainer(ctx context.Context, client *dockeradapter.Client, containerID string) error {
	resp, err := client.AttachContainer(ctx, containerID)
	if err != nil {
		return err
	}
	return streamWithResize(ctx, containerID, resp, true)
}

// startUIAdapter implements cli.UIAdapter for the start command.
type startUIAdapter struct {
	lastResult *cli.StartResult
	lastError  error
}

// RenderStartSuccess stores the result for later processing.
func (a *startUIAdapter) RenderStartSuccess(result cli.StartResult) error {
	a.lastResult = &result
	return nil
}

// RenderError stores the error for later processing.
func (a *startUIAdapter) RenderError(err error) error {
	a.lastError = err
	return err
}

func buildStartMounts(devMode, skipLocal bool, repoRoot, workdir, homeDir string) []dockeradapter.MountConfig {
	kdoDir := ensureKdoDir(homeDir)

	mounts := []dockeradapter.MountConfig{
		{Source: workdir, Target: "/workspace", ReadOnly: false},
		{Source: kdoDir, Target: "/root/.kdo", ReadOnly: false},
	}

	mounts = appendGitConfigMount(mounts, homeDir)

	if devMode {
		mounts = appendDevMounts(mounts, repoRoot, homeDir)
	}

	if skipLocal {
		mounts = appendSkipLocalMount(mounts, workdir)
	}

	return mounts
}

func ensureKdoDir(homeDir string) string {
	kdoDir := filepath.Join(homeDir, ".kdo")
	if err := os.MkdirAll(kdoDir, 0o755); err != nil {
		printWarning(fmt.Sprintf("Failed to create %s: %v", kdoDir, err))
	}
	return kdoDir
}

func appendGitConfigMount(mounts []dockeradapter.MountConfig, homeDir string) []dockeradapter.MountConfig {
	gitConfig := filepath.Join(homeDir, ".gitconfig")
	if _, err := os.Stat(gitConfig); err == nil {
		mounts = append(mounts,
			dockeradapter.MountConfig{Source: gitConfig, Target: "/root/.gitconfig", ReadOnly: true},
		)
	}
	return mounts
}

func appendDevMounts(mounts []dockeradapter.MountConfig, repoRoot, homeDir string) []dockeradapter.MountConfig {
	return append(mounts,
		dockeradapter.MountConfig{Source: filepath.Join(repoRoot, "defaults"), Target: "/root/.opencode", ReadOnly: false},
		dockeradapter.MountConfig{Source: filepath.Join(repoRoot, "cmd"), Target: "/app/cmd", ReadOnly: false},
		dockeradapter.MountConfig{Source: filepath.Join(repoRoot, "internal"), Target: "/app/internal", ReadOnly: false},
		dockeradapter.MountConfig{Source: filepath.Join(repoRoot, "go.mod"), Target: "/app/go.mod", ReadOnly: false},
		dockeradapter.MountConfig{Source: filepath.Join(repoRoot, "go.sum"), Target: "/app/go.sum", ReadOnly: false},
		dockeradapter.MountConfig{Source: filepath.Join(homeDir, ".ssh"), Target: "/root/.ssh", ReadOnly: true},
	)
}

func appendSkipLocalMount(mounts []dockeradapter.MountConfig, workdir string) []dockeradapter.MountConfig {
	workspaceOpencode := filepath.Join(workdir, ".opencode")
	if _, err := os.Stat(workspaceOpencode); err == nil {
		mounts = append(mounts,
			dockeradapter.MountConfig{Source: "", Target: "/workspace/.opencode", ReadOnly: false, TmpFS: true},
		)
	}
	return mounts
}
