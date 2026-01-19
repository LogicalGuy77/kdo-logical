package main

import (
	"bufio"
	"context"
	"fmt"
	"os"

	"github.com/actualyze-ai/kdo/internal/docker"
	internalErrors "github.com/actualyze-ai/kdo/internal/errors"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var (
	stopForce   bool
	stopTimeout int
	stopAll     bool
	stopName    string
	stopRemove  bool
)

var stopCmd = &cobra.Command{
	Use:   "stop",
	Short: "Stop the running KodeOps container",
	Long: `Stop a running KodeOps container gracefully.

Examples:
  kdo stop
  kdo stop --force
  kdo stop --timeout 30
  kdo stop --name my-kdo
  kdo stop --all`,
	RunE: func(cmd *cobra.Command, args []string) error {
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

		var running []docker.ContainerInfo
		for _, ctr := range containers {
			if ctr.State == "running" {
				running = append(running, ctr)
			}
		}

		if len(running) == 0 {
			printInfo("No running KodeOps containers found.")
			return nil
		}

		var targets []docker.ContainerInfo
		if stopName != "" {
			ctr, ok := selectContainerByName(containers, stopName)
			if !ok {
				return internalErrors.ErrContainerNotFound
			}
			if ctr.State != "running" {
				printInfo(fmt.Sprintf("Container %s is not running.", stopName))
				return nil
			}
			targets = []docker.ContainerInfo{*ctr}
		} else if stopAll {
			targets = running
		} else if len(running) == 1 {
			targets = running
		} else {
			reader := bufio.NewReader(os.Stdin)
			selected, err := promptSelectContainer(reader, running)
			if err != nil {
				return err
			}
			targets = []docker.ContainerInfo{*selected}
		}

		timeout := viper.GetInt("stop-timeout")
		if cmd.Flags().Changed("timeout") {
			timeout = stopTimeout
		}
		if stopForce {
			timeout = 0
		}

		for _, ctr := range targets {
			if err := client.StopContainer(ctx, ctr.ID, timeout); err != nil {
				return err
			}
			if stopRemove {
				if err := client.RemoveContainer(ctx, ctr.ID, true); err != nil {
					return err
				}
			}
			printSuccess(fmt.Sprintf("Stopped container %s", ctr.Name))
		}

		return nil
	},
}

func init() {
	stopCmd.Flags().BoolVarP(&stopForce, "force", "f", false, "force stop immediately")
	stopCmd.Flags().IntVar(&stopTimeout, "timeout", -1, "seconds to wait before force stop")
	stopCmd.Flags().BoolVar(&stopAll, "all", false, "stop all running KodeOps containers")
	stopCmd.Flags().StringVar(&stopName, "name", "", "stop specific container by name")
	stopCmd.Flags().BoolVar(&stopRemove, "remove", false, "remove container after stopping")
	stopCmd.Flags().BoolVar(&stopRemove, "rm", false, "remove container after stopping")
	registerContainerNameCompletion(stopCmd)
}
