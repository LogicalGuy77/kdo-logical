package main

import (
	"context"
	"fmt"
	"os"

	dockeradapter "github.com/actualyze-ai/kdo/internal/adapters/docker"
	internalErrors "github.com/actualyze-ai/kdo/internal/errors"
	"github.com/actualyze-ai/kdo/internal/ui"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var (
	installDev     bool
	installVersion string
	installForce   bool
	installQuiet   bool
)

var installCmd = &cobra.Command{
	Use:   "install",
	Short: "Install the KodeOps container image",
	Long: `Pull the KodeOps container image so it is ready to run.

Examples:
  kdo install
  kdo install --dev
  kdo install --version v1.2.3
  kdo install --force`,
	RunE: func(cmd *cobra.Command, args []string) error {
		client, err := ensureDocker()
		if err != nil {
			return err
		}
		defer func() {
			_ = client.Close()
		}()

		imageName := resolveImageName(installDev, installVersion)
		ctx := context.Background()

		exists, err := client.ImageExists(ctx, imageName)
		if err != nil {
			return err
		}

		if exists && !installForce {
			printInfo(fmt.Sprintf("Image %s already exists. Use --force to pull latest.", imageName))
			return nil
		}

		suppressProgress := installQuiet || quiet || viper.GetBool("quiet")
		if !suppressProgress {
			printInfo(ui.RenderInfo(fmt.Sprintf("Pulling image %s", imageName)))
		}

		progressFn := func(progress dockeradapter.PullProgress) {
			if suppressProgress {
				return
			}
			line := ui.RenderPullProgress(progress)
			if line != "" {
				_, _ = fmt.Fprintln(os.Stdout, line)
			}
		}

		if pullErr := client.PullImage(ctx, imageName, progressFn); pullErr != nil {
			return fmt.Errorf("failed to pull image: %w", pullErr)
		}

		info, err := client.GetImageInfo(ctx, imageName)
		if err != nil {
			return err
		}

		if info == nil {
			return fmt.Errorf("%w: %s", internalErrors.ErrImageNotFound, imageName)
		}

		printSuccess(fmt.Sprintf("Installed %s (%s)", imageName, info.Size))
		return nil
	},
}

func init() {
	installCmd.Flags().BoolVar(&installDev, "dev", false, "install development image")
	installCmd.Flags().StringVar(&installVersion, "version", "", "install specific image version tag")
	installCmd.Flags().BoolVar(&installForce, "force", false, "pull image even if it exists locally")
	installCmd.Flags().BoolVar(&installQuiet, "quiet", false, "suppress progress output")
}
