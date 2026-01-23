package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/actualyze-ai/kdo/internal/docker"
	internalErrors "github.com/actualyze-ai/kdo/internal/errors"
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
	RunE: func(cmd *cobra.Command, args []string) error {
		devMode := startDev
		if !startDev && viper.GetString("default-mode") == "dev" {
			devMode = true
		}

		apiKey, source, err := requireAPIKey(startAPIKey)
		if err != nil {
			return err
		}
		if source == "flag" {
			printWarning("API keys passed via --api-key may be visible in your shell history and process list.")
		}

		client, err := ensureDocker()
		if err != nil {
			return err
		}
		defer func() {
			_ = client.Close()
		}()

		ctx := context.Background()

		containerName := resolveContainerName(devMode, startName)
		if !docker.IsValidContainerName(containerName) {
			return internalErrors.NewUsageError("invalid container name")
		}
		imageName := resolveImageName(devMode, startImageTag)

		exists, err := client.ImageExists(ctx, imageName)
		if err != nil {
			return err
		}
		if !exists {
			return fmt.Errorf("%w: %s", internalErrors.ErrImageNotFound, imageName)
		}

		containers, err := client.ListKDOContainers(ctx, true)
		if err != nil {
			return err
		}

		if existing, ok := selectContainerByName(containers, containerName); ok {
			// Check if the existing container uses a different image than requested
			existingImage := existing.Image
			if existingImage != imageName {
				// User explicitly requested a different image - replace the container
				printInfo(fmt.Sprintf("Replacing container %s (was using %s, now using %s)", containerName, existingImage, imageName))

				// Stop if running
				if existing.State == "running" {
					if err = client.StopContainer(ctx, existing.ID, 10); err != nil {
						return fmt.Errorf("stopping old container: %w", err)
					}
				}

				// Remove the old container
				if err = client.RemoveContainer(ctx, existing.ID, true); err != nil {
					return fmt.Errorf("removing old container: %w", err)
				}

				// Fall through to create new container below
			} else {
				// Same image - reuse existing container
				if existing.State == "running" {
					printInfo(fmt.Sprintf("Container %s is already running.", containerName))
					printInfo(fmt.Sprintf("Attach with: kdo attach --name %s", containerName))
					printInfo(fmt.Sprintf("Stop with:   kdo stop --name %s", containerName))
					return nil
				}

				if err = client.StartContainer(ctx, existing.ID); err != nil {
					return err
				}

				printSuccess(fmt.Sprintf("Started existing container %s", containerName))

				if !startDetach {
					resp, attachErr := client.AttachContainer(ctx, existing.ID)
					if attachErr != nil {
						return attachErr
					}
					return streamWithResize(ctx, existing.ID, resp, true)
				}
				printInfo(fmt.Sprintf("Attach with: kdo attach --name %s", containerName))
				return nil
			}
		}

		workdir, err := resolveWorkDir(startWorkdir)
		if err != nil {
			return err
		}
		if _, statErr := os.Stat(workdir); statErr != nil {
			return fmt.Errorf("workdir not found: %s", workdir)
		}

		homeDir, err := os.UserHomeDir()
		if err != nil {
			return err
		}

		repoRoot, err := os.Getwd()
		if err != nil {
			return err
		}

		// Resolve user configuration (auto-detect or use flag overrides)
		userInfo, err := resolveUserConfig(startUser, startUID, startGID)
		if err != nil {
			return fmt.Errorf("resolving user config: %w", err)
		}

		mounts := buildStartMounts(devMode, startSkipLocal, repoRoot, workdir, homeDir)

		cfg := docker.ContainerConfig{
			Name:        containerName,
			Image:       imageName,
			DevMode:     devMode,
			Detached:    startDetach,
			WorkDir:     workdir,
			EnvVars:     buildEnvVars(apiKey),
			Mounts:      mounts,
			Interactive: !startDetach,
			Ports: []docker.PortBinding{
				{HostPort: "1455", ContainerPort: "1455", Protocol: "tcp"}, // OpenCode OAuth callback
			},
			User: userInfo.Username,
			UID:  userInfo.UID,
			GID:  userInfo.GID,
		}

		containerID, err := client.CreateContainer(ctx, cfg)
		if err != nil {
			return err
		}

		if err = client.StartContainer(ctx, containerID); err != nil {
			return err
		}

		printSuccess(fmt.Sprintf("Started container %s (%s)", containerName, containerID[:12]))

		if startDetach {
			printInfo(fmt.Sprintf("Attach with: kdo attach --name %s", containerName))
			return nil
		}

		resp, err := client.AttachContainer(ctx, containerID)
		if err != nil {
			return err
		}
		return streamWithResize(ctx, containerID, resp, true)
	},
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

func buildStartMounts(devMode, skipLocal bool, repoRoot, workdir, homeDir string) []docker.MountConfig {
	kdoDir := ensureKdoDir(homeDir)

	mounts := []docker.MountConfig{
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

func appendGitConfigMount(mounts []docker.MountConfig, homeDir string) []docker.MountConfig {
	gitConfig := filepath.Join(homeDir, ".gitconfig")
	if _, err := os.Stat(gitConfig); err == nil {
		mounts = append(mounts,
			docker.MountConfig{Source: gitConfig, Target: "/root/.gitconfig", ReadOnly: true},
		)
	}
	return mounts
}

func appendDevMounts(mounts []docker.MountConfig, repoRoot, homeDir string) []docker.MountConfig {
	return append(mounts,
		docker.MountConfig{Source: filepath.Join(repoRoot, "defaults"), Target: "/root/.opencode", ReadOnly: false},
		docker.MountConfig{Source: filepath.Join(repoRoot, "cmd"), Target: "/app/cmd", ReadOnly: false},
		docker.MountConfig{Source: filepath.Join(repoRoot, "internal"), Target: "/app/internal", ReadOnly: false},
		docker.MountConfig{Source: filepath.Join(repoRoot, "go.mod"), Target: "/app/go.mod", ReadOnly: false},
		docker.MountConfig{Source: filepath.Join(repoRoot, "go.sum"), Target: "/app/go.sum", ReadOnly: false},
		docker.MountConfig{Source: filepath.Join(homeDir, ".ssh"), Target: "/root/.ssh", ReadOnly: true},
	)
}

func appendSkipLocalMount(mounts []docker.MountConfig, workdir string) []docker.MountConfig {
	workspaceOpencode := filepath.Join(workdir, ".opencode")
	if _, err := os.Stat(workspaceOpencode); err == nil {
		mounts = append(mounts,
			docker.MountConfig{Source: "", Target: "/workspace/.opencode", ReadOnly: false, TmpFS: true},
		)
	}
	return mounts
}
