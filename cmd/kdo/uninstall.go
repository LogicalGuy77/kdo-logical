package main

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	configadapter "github.com/actualyze-ai/kdo/internal/adapters/config"
	dockeradapter "github.com/actualyze-ai/kdo/internal/adapters/docker"
	internalErrors "github.com/actualyze-ai/kdo/internal/errors"
	"github.com/spf13/cobra"
)

var (
	uninstallForce  bool
	uninstallDryRun bool
	uninstallKeep   []string
)

var uninstallCmd = &cobra.Command{
	Use:   "uninstall",
	Short: "Completely remove KodeOps from the system",
	Long: `Remove all KodeOps artifacts including containers, images, and data directories.

This command will:
  - Stop and remove all running KDO containers
  - Remove all KDO Docker images
  - Delete ~/.kdo configuration directory
  - Delete ~/.local/state/kdo session data

Examples:
  kdo uninstall
  kdo uninstall --dry-run
  kdo uninstall --force
  kdo uninstall --keep config`,
	RunE: func(cmd *cobra.Command, args []string) error {
		keepSet := make(map[string]bool)
		for _, k := range uninstallKeep {
			keepSet[strings.ToLower(k)] = true
		}

		if !uninstallForce && !uninstallDryRun {
			reader := bufio.NewReader(os.Stdin)
			ok, err := confirmPrompt(reader, "This will remove all KDO data. Continue?")
			if err != nil {
				return err
			}
			if !ok {
				return internalErrors.NewUsageError("uninstall canceled")
			}
		}

		return runUninstall(keepSet)
	},
}

func init() {
	uninstallCmd.Flags().BoolVar(&uninstallForce, "force", false, "skip confirmation prompts")
	uninstallCmd.Flags().BoolVar(&uninstallDryRun, "dry-run", false, "show what would be removed")
	uninstallCmd.Flags().StringSliceVar(&uninstallKeep, "keep", nil,
		"components to keep: config, sessions, images, containers")
}

func runUninstall(keepSet map[string]bool) error {
	var reclaimedBytes int64

	// Step 1: Stop and remove containers
	if !keepSet["containers"] {
		bytes, err := uninstallContainers()
		if err != nil {
			return err
		}
		reclaimedBytes += bytes
	} else {
		printInfo("Keeping containers (--keep containers)")
	}

	// Step 2: Remove images
	if !keepSet["images"] {
		bytes, err := uninstallImages()
		if err != nil {
			return err
		}
		reclaimedBytes += bytes
	} else {
		printInfo("Keeping images (--keep images)")
	}

	// Step 3: Remove directories
	if err := uninstallDirectories(keepSet); err != nil {
		return err
	}

	printUninstallSummary(reclaimedBytes)
	return nil
}

func uninstallDirectories(keepSet map[string]bool) error {
	if !keepSet["config"] {
		if err := uninstallConfigDir(); err != nil {
			return err
		}
	} else {
		printInfo("Keeping config (--keep config)")
	}

	if !keepSet["sessions"] {
		if err := uninstallSessionData(); err != nil {
			return err
		}
	} else {
		printInfo("Keeping sessions (--keep sessions)")
	}

	return nil
}

func printUninstallSummary(reclaimedBytes int64) {
	if uninstallDryRun {
		printInfo(fmt.Sprintf("Dry run complete. Would reclaim: %s", formatBytesHuman(reclaimedBytes)))
	} else {
		printSuccess("KodeOps uninstalled successfully")
		printInfo(fmt.Sprintf("Disk space reclaimed: %s", formatBytesHuman(reclaimedBytes)))
		printInfo("To reinstall, run: kdo install")
	}
}

func uninstallContainers() (int64, error) {
	client, err := dockeradapter.NewCompatClient()
	if err != nil {
		printWarning("Docker not available, skipping container cleanup")
		return 0, nil
	}
	defer func() { _ = client.Close() }()

	ctx := context.Background()
	containers, err := client.ListKDOContainers(ctx, true)
	if err != nil {
		return 0, err
	}

	if len(containers) == 0 {
		printInfo("No KDO containers found")
		return 0, nil
	}

	for i := range containers {
		ctr := &containers[i]
		if uninstallDryRun {
			printInfo(fmt.Sprintf("Would remove container: %s (%s)", ctr.Name, ctr.State))
			continue
		}

		removeContainer(ctx, client, ctr)
	}

	return 0, nil
}

func removeContainer(ctx context.Context, client *dockeradapter.Client, ctr *dockeradapter.ContainerInfo) {
	if ctr.State == "running" {
		if err := client.StopContainer(ctx, ctr.ID, 10); err != nil {
			printWarning(fmt.Sprintf("Failed to stop container %s: %v", ctr.Name, err))
		}
	}

	if err := client.RemoveContainer(ctx, ctr.ID, true); err != nil {
		printWarning(fmt.Sprintf("Failed to remove container %s: %v", ctr.Name, err))
	} else {
		printSuccess(fmt.Sprintf("Removed container %s", ctr.Name))
	}
}

func uninstallImages() (int64, error) {
	client, err := dockeradapter.NewCompatClient()
	if err != nil {
		printWarning("Docker not available, skipping image cleanup")
		return 0, nil
	}
	defer func() { _ = client.Close() }()

	ctx := context.Background()
	images, err := client.ListKDOImages(ctx)
	if err != nil {
		return 0, err
	}

	if len(images) == 0 {
		printInfo("No KDO images found")
		return 0, nil
	}

	return removeImages(ctx, client, images), nil
}

func removeImages(ctx context.Context, client *dockeradapter.Client, images []dockeradapter.ImageInfo) int64 {
	var reclaimedBytes int64

	for i := range images {
		img := &images[i]
		tag := firstTag(img.Tags)
		if tag == "" {
			continue
		}

		if uninstallDryRun {
			printInfo(fmt.Sprintf("Would remove image: %s (%s)",
				strings.Join(img.Tags, ", "), formatBytesHuman(img.SizeBytes)))
			reclaimedBytes += img.SizeBytes
			continue
		}

		if err := client.RemoveImage(ctx, tag, true); err != nil {
			printWarning(fmt.Sprintf("Failed to remove image %s: %v", tag, err))
		} else {
			printSuccess(fmt.Sprintf("Removed image %s", strings.Join(img.Tags, ", ")))
			reclaimedBytes += img.SizeBytes
		}
	}

	return reclaimedBytes
}

func uninstallConfigDir() error {
	configDir := configadapter.Dir()

	if _, err := os.Stat(configDir); os.IsNotExist(err) {
		printInfo("Config directory not found, skipping")
		return nil
	}

	if uninstallDryRun {
		printInfo(fmt.Sprintf("Would remove directory: %s", configDir))
		return nil
	}

	if err := os.RemoveAll(configDir); err != nil {
		return fmt.Errorf("failed to remove config directory: %w", err)
	}

	printSuccess(fmt.Sprintf("Removed %s", configDir))
	return nil
}

func uninstallSessionData() error {
	stateDir := os.Getenv("XDG_STATE_HOME")
	if stateDir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return err
		}
		stateDir = filepath.Join(home, ".local", "state")
	}

	kdoStateDir := filepath.Join(stateDir, "kdo")

	if _, err := os.Stat(kdoStateDir); os.IsNotExist(err) {
		printInfo("Session data directory not found, skipping")
		return nil
	}

	if uninstallDryRun {
		printInfo(fmt.Sprintf("Would remove directory: %s", kdoStateDir))
		return nil
	}

	if err := os.RemoveAll(kdoStateDir); err != nil {
		return fmt.Errorf("failed to remove session data: %w", err)
	}

	printSuccess(fmt.Sprintf("Removed %s", kdoStateDir))
	return nil
}
