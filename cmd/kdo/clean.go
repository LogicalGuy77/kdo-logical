package main

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strings"

	dockeradapter "github.com/actualyze-ai/kdo/internal/adapters/docker"
	internalErrors "github.com/actualyze-ai/kdo/internal/errors"
	"github.com/spf13/cobra"
)

var (
	cleanImages bool
	cleanAll    bool
	cleanForce  bool
	cleanDryRun bool
)

var cleanCmd = &cobra.Command{
	Use:   "clean",
	Short: "Remove stopped containers and unused images",
	Long: `Clean up KodeOps containers and images to reclaim disk space.

Examples:
  kdo clean
  kdo clean --images
  kdo clean --all
  kdo clean --dry-run`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if cleanAll {
			cleanImages = true
		}
		client, err := ensureDocker()
		if err != nil {
			return err
		}
		defer func() {
			_ = client.Close()
		}()

		ctx := context.Background()
		containers, err := client.ListKDOContainers(ctx, true)
		if err != nil {
			return err
		}

		var running []dockeradapter.ContainerInfo
		var stopped []dockeradapter.ContainerInfo
		for _, ctr := range containers {
			if ctr.State == "running" {
				running = append(running, ctr)
			} else {
				stopped = append(stopped, ctr)
			}
		}

		containersToRemove := stopped
		if cleanAll {
			containersToRemove = append(containersToRemove, running...)
			if len(running) > 0 && !cleanForce {
				reader := bufio.NewReader(os.Stdin)
				ok, err := confirmPrompt(reader, "This will remove running containers. Continue?")
				if err != nil {
					return err
				}
				if !ok {
					return internalErrors.NewUsageError("clean canceled")
				}
			}
		}

		var imagesToRemove []dockeradapter.ImageInfo
		var reclaimedBytes int64
		if cleanImages {
			images, err := client.ListKDOImages(ctx)
			if err != nil {
				return err
			}
			if cleanAll {
				imagesToRemove = images
			} else {
				used := map[string]struct{}{}
				for _, ctr := range containers {
					used[ctr.Image] = struct{}{}
				}
				for _, img := range images {
					if _, ok := used[firstTag(img.Tags)]; !ok {
						imagesToRemove = append(imagesToRemove, img)
					}
				}
			}
			for _, img := range imagesToRemove {
				reclaimedBytes += img.SizeBytes
			}
		}

		if cleanDryRun {
			printInfo("Dry run - resources that would be removed:")
			for _, ctr := range containersToRemove {
				printInfo(fmt.Sprintf("  container: %s", ctr.Name))
			}
			for _, img := range imagesToRemove {
				printInfo(fmt.Sprintf("  image: %s", strings.Join(img.Tags, ", ")))
			}
			return nil
		}

		for _, ctr := range containersToRemove {
			force := cleanForce || cleanAll
			if err := client.RemoveContainer(ctx, ctr.ID, force); err != nil {
				return err
			}
			printSuccess(fmt.Sprintf("Removed container %s", ctr.Name))
		}

		if cleanImages {
			for _, img := range imagesToRemove {
				tag := firstTag(img.Tags)
				if tag == "" {
					continue
				}
				if err := client.RemoveImage(ctx, tag, true); err != nil {
					return err
				}
				printSuccess(fmt.Sprintf("Removed image %s", strings.Join(img.Tags, ", ")))
			}
		}

		printInfo(fmt.Sprintf("Disk space reclaimed: %s", formatBytesHuman(reclaimedBytes)))
		return nil
	},
}

func init() {
	cleanCmd.Flags().BoolVar(&cleanImages, "images", false, "remove unused KDO images")
	cleanCmd.Flags().BoolVar(&cleanAll, "all", false, "remove all KDO containers and images")
	cleanCmd.Flags().BoolVar(&cleanForce, "force", false, "skip confirmation prompts")
	cleanCmd.Flags().BoolVar(&cleanDryRun, "dry-run", false, "show what would be removed")
}

func firstTag(tags []string) string {
	if len(tags) == 0 {
		return ""
	}
	return tags[0]
}

func formatBytesHuman(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
}
