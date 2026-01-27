package main

import (
	"context"

	dockeradapter "github.com/actualyze-ai/kdo/internal/adapters/docker"
	internalErrors "github.com/actualyze-ai/kdo/internal/errors"
	"github.com/spf13/cobra"
)

var attachName string

var attachCmd = &cobra.Command{
	Use:   "attach",
	Short: "Attach to a running container",
	Long: `Attach to the primary process of a running KodeOps container.

Examples:
  kdo attach
  kdo attach --name my-kdo`,
	RunE: func(cmd *cobra.Command, args []string) error {
		client, err := ensureDocker()
		if err != nil {
			return err
		}
		defer func() {
			_ = client.Close()
		}()

		ctx := context.Background()
		containers, err := client.ListKDOContainers(ctx, false)
		if err != nil {
			return err
		}
		if len(containers) == 0 {
			return internalErrors.ErrContainerNotRunning
		}

		var target *dockeradapter.ContainerInfo
		if attachName != "" {
			if ctr, ok := selectContainerByName(containers, attachName); ok {
				target = ctr
			} else {
				return internalErrors.ErrContainerNotRunning
			}
		} else {
			target = &containers[0]
		}

		printInfo("Detaching will leave the container running (Ctrl+P then Ctrl+Q).")
		resp, err := client.AttachContainer(ctx, target.ID)
		if err != nil {
			return err
		}
		return streamWithResize(ctx, target.ID, resp, true)
	},
}

func init() {
	attachCmd.Flags().StringVar(&attachName, "name", "", "container name")
	registerContainerNameCompletion(attachCmd)
}
