package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/actualyze-ai/kdo/internal/docker"
	"github.com/actualyze-ai/kdo/internal/ui"
	"github.com/spf13/cobra"
)

var (
	statusJSON  bool
	statusAll   bool
	statusWatch bool
)

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show status of KodeOps containers",
	Long: `Display status information for KodeOps containers.

Examples:
  kdo status
  kdo status --all
  kdo status --json
  kdo status --watch`,
	RunE: func(cmd *cobra.Command, args []string) error {
		client, err := ensureDocker()
		if err != nil {
			return err
		}
		defer func() {
			_ = client.Close()
		}()

		ctx := context.Background()
		render := func() error {
			containers, err := client.ListKDOContainers(ctx, statusAll)
			if err != nil {
				return err
			}

			if len(containers) == 0 {
				printInfo("No KodeOps containers found. Run 'kdo install' and 'kdo start'.")
				return nil
			}

			for i := range containers {
				if containers[i].State == "running" {
					cpu, mem, err := client.ContainerStats(ctx, containers[i].ID)
					if err == nil {
						containers[i].CPUUsage = cpu
						containers[i].MemUsage = mem
					}
				}
			}

			if statusJSON {
				data, err := json.MarshalIndent(containers, "", "  ")
				if err != nil {
					return err
				}
				_, _ = fmt.Fprintln(os.Stdout, string(data))
				return nil
			}

			table := ui.NewTable("Name", "ID", "Image", "Status", "Uptime", "Ports", "Mode", "CPU", "Memory")
			for _, ctr := range containers {
				uptime := deriveUptime(ctr)
				table.AddRow(
					ctr.Name,
					shortID(ctr.ID),
					ctr.Image,
					ui.RenderStatusBadge(ctr.State),
					uptime,
					ctr.Ports,
					ui.RenderModeBadge(ctr.Mode),
					ctr.CPUUsage,
					ctr.MemUsage,
				)
			}

			_, _ = fmt.Fprintln(os.Stdout, table.Render())
			return nil
		}

		if !statusWatch {
			return render()
		}

		ticker := time.NewTicker(2 * time.Second)
		defer ticker.Stop()

		for {
			if ui.ColorEnabled() {
				_, _ = fmt.Fprint(os.Stdout, "\033[H\033[2J")
			}
			if err := render(); err != nil {
				return err
			}
			<-ticker.C
		}
	},
}

func init() {
	statusCmd.Flags().BoolVar(&statusJSON, "json", false, "output status as JSON")
	statusCmd.Flags().BoolVar(&statusAll, "all", false, "include stopped containers")
	statusCmd.Flags().BoolVarP(&statusWatch, "watch", "w", false, "watch status updates")
}

func deriveUptime(ctr docker.ContainerInfo) string {
	if ctr.State == "running" {
		if parsed, err := time.Parse(time.RFC3339, ctr.Created); err == nil {
			duration := time.Since(parsed).Round(time.Second)
			return duration.String()
		}
	}
	return ctr.Status
}

func shortID(id string) string {
	if len(id) > 12 {
		return id[:12]
	}
	return id
}
