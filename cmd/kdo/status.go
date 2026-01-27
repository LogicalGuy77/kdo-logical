package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/actualyze-ai/kdo/internal/adapters/cli"
	dockeradapter "github.com/actualyze-ai/kdo/internal/adapters/docker"
	"github.com/actualyze-ai/kdo/internal/ui"
	containeruc "github.com/actualyze-ai/kdo/internal/usecases/container"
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
	RunE: runStatus,
}

func init() {
	statusCmd.Flags().BoolVar(&statusJSON, "json", false, "output status as JSON")
	statusCmd.Flags().BoolVar(&statusAll, "all", false, "include stopped containers")
	statusCmd.Flags().BoolVarP(&statusWatch, "watch", "w", false, "watch status updates")
}

// runStatus executes the status command by wiring dependencies and delegating to the handler.
func runStatus(cmd *cobra.Command, _ []string) error {
	ctx := cmd.Context()

	dockerClient, containerRepo, err := createStatusDockerDependencies()
	if err != nil {
		return err
	}
	defer func() { _ = dockerClient.Close() }()

	if statusWatch {
		return runStatusWatch(ctx, dockerClient, containerRepo)
	}

	return renderStatusOnce(ctx, dockerClient, containerRepo)
}

// createStatusDockerDependencies creates the Docker client and container repository.
func createStatusDockerDependencies() (*dockeradapter.Client, *dockeradapter.ContainerAdapter, error) {
	dockerClient, err := ensureDocker()
	if err != nil {
		return nil, nil, err
	}
	containerRepo := dockeradapter.NewContainerAdapter(dockerClient.Client())
	return dockerClient, containerRepo, nil
}

// renderStatusOnce renders the status output once.
func renderStatusOnce(
	ctx context.Context,
	dockerClient *dockeradapter.Client,
	containerRepo *dockeradapter.ContainerAdapter,
) error {
	uiAdapter := &statusUIAdapter{dockerClient: dockerClient, ctx: ctx}
	result, err := executeStatusHandler(ctx, containerRepo, uiAdapter)
	if err != nil {
		return err
	}

	return renderStatusResult(result)
}

// runStatusWatch runs the status command in watch mode.
func runStatusWatch(
	ctx context.Context,
	dockerClient *dockeradapter.Client,
	containerRepo *dockeradapter.ContainerAdapter,
) error {
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	for {
		if ui.ColorEnabled() {
			_, _ = fmt.Fprint(os.Stdout, "\033[H\033[2J")
		}

		if err := renderStatusOnce(ctx, dockerClient, containerRepo); err != nil {
			return err
		}

		<-ticker.C
	}
}

// executeStatusHandler creates and executes the status handler.
func executeStatusHandler(
	ctx context.Context,
	repo *dockeradapter.ContainerAdapter,
	uiAdapter *statusUIAdapter,
) (*cli.StatusResult, error) {
	useCase := containeruc.NewListUseCase(repo)
	handler := cli.NewStatusHandler(useCase, uiAdapter)

	args := cli.StatusArgs{All: statusAll}
	if err := handler.Handle(ctx, args); err != nil {
		return nil, err
	}

	return uiAdapter.lastResult, nil
}

// renderStatusResult renders the status result to output.
func renderStatusResult(result *cli.StatusResult) error {
	if result == nil || len(result.Containers) == 0 {
		printInfo("No KodeOps containers found. Run 'kdo install' and 'kdo start'.")
		return nil
	}

	if statusJSON {
		return renderStatusJSON(result)
	}

	return renderStatusTable(result)
}

// renderStatusJSON renders the status result as JSON.
func renderStatusJSON(result *cli.StatusResult) error {
	data, err := json.MarshalIndent(result.Containers, "", "  ")
	if err != nil {
		return fmt.Errorf("marshaling status: %w", err)
	}
	_, _ = fmt.Fprintln(os.Stdout, string(data))
	return nil
}

// renderStatusTable renders the status result as a table.
func renderStatusTable(result *cli.StatusResult) error {
	table := ui.NewTable("Name", "ID", "Image", "Status", "Uptime", "Ports", "Mode", "CPU", "Memory")

	for i := range result.Containers {
		ctr := &result.Containers[i]
		table.AddRow(
			ctr.Name,
			shortID(ctr.ID),
			ctr.Image,
			ui.RenderStatusBadge(ctr.State),
			ctr.Uptime,
			ctr.Ports,
			ui.RenderModeBadge(ctr.Mode),
			ctr.CPUUsage,
			ctr.MemUsage,
		)
	}

	_, _ = fmt.Fprintln(os.Stdout, table.Render())
	return nil
}

// statusUIAdapter implements cli.StatusUIAdapter for the status command.
type statusUIAdapter struct {
	dockerClient *dockeradapter.Client
	ctx          context.Context
	lastResult   *cli.StatusResult
	lastError    error
}

// RenderStatusSuccess enriches the result with stats and stores it.
func (a *statusUIAdapter) RenderStatusSuccess(result cli.StatusResult) error {
	a.enrichWithStats(&result)
	a.lastResult = &result
	return nil
}

// RenderError stores the error for later processing.
func (a *statusUIAdapter) RenderError(err error) error {
	a.lastError = err
	return err
}

// enrichWithStats adds CPU/memory stats and uptime to running containers.
func (a *statusUIAdapter) enrichWithStats(result *cli.StatusResult) {
	for i := range result.Containers {
		ctr := &result.Containers[i]
		if ctr.IsRunning {
			a.addContainerStats(ctr)
		}
		ctr.Uptime = deriveUptimeFromState(ctr)
	}
}

// addContainerStats fetches and adds CPU/memory stats to a container.
func (a *statusUIAdapter) addContainerStats(ctr *cli.ContainerInfo) {
	cpu, mem, err := a.dockerClient.ContainerStats(a.ctx, ctr.ID)
	if err == nil {
		ctr.CPUUsage = cpu
		ctr.MemUsage = mem
	}
}

// deriveUptimeFromState calculates uptime for a container.
func deriveUptimeFromState(ctr *cli.ContainerInfo) string {
	if !ctr.IsRunning {
		return ctr.Status
	}

	if ctr.CreatedAt.IsZero() {
		return ""
	}

	duration := time.Since(ctr.CreatedAt).Round(time.Second)
	return duration.String()
}

func shortID(id string) string {
	if len(id) > 12 {
		return id[:12]
	}
	return id
}
