// Package cli provides CLI adapter implementations for command handlers.
// CLI handlers are thin translation layers that delegate to use cases,
// following CLEAN architecture principles.
package cli

import (
	"context"
	"strings"
	"time"

	"github.com/actualyze-ai/kdo/internal/entities"
	"github.com/actualyze-ai/kdo/internal/usecases/ports"
)

// StatusArgs holds CLI arguments for the status command.
type StatusArgs struct {
	All bool
}

// StatusResult holds the formatted result for CLI output.
type StatusResult struct {
	Containers []ContainerInfo
}

// ContainerInfo holds formatted container information for display.
type ContainerInfo struct {
	ID        string
	Name      string
	Image     string
	State     string
	Status    string
	Mode      string
	Ports     string
	IsRunning bool
	CreatedAt time.Time

	// Stats fields - populated by UI adapter after handler returns
	CPUUsage string
	MemUsage string
	Uptime   string
}

// StatusUIAdapter defines the interface for status command UI output operations.
type StatusUIAdapter interface {
	RenderStatusSuccess(result StatusResult) error
	RenderError(err error) error
}

// StatusHandler handles the status command.
type StatusHandler struct {
	useCase ports.ContainerListUseCase
	ui      StatusUIAdapter
}

// NewStatusHandler creates a new StatusHandler with the given dependencies.
func NewStatusHandler(uc ports.ContainerListUseCase, ui StatusUIAdapter) *StatusHandler {
	return &StatusHandler{useCase: uc, ui: ui}
}

// Handle executes the status command.
// This method is kept under 20 lines per Uncle Bob's clean code principles.
func (h *StatusHandler) Handle(ctx context.Context, args StatusArgs) error {
	input := h.mapArgsToInput(args)

	output, err := h.useCase.Execute(ctx, input)
	if err != nil {
		return h.ui.RenderError(err)
	}

	return h.ui.RenderStatusSuccess(h.mapOutputToResult(output))
}

// mapArgsToInput converts CLI args to use case input.
func (h *StatusHandler) mapArgsToInput(args StatusArgs) ports.ContainerListInput {
	return ports.ContainerListInput{
		All: args.All,
	}
}

// mapOutputToResult converts use case output to CLI result.
func (h *StatusHandler) mapOutputToResult(output *ports.ContainerListOutput) StatusResult {
	containers := make([]ContainerInfo, len(output.Containers))
	for i := range output.Containers {
		containers[i] = h.mapContainerToInfo(&output.Containers[i])
	}
	return StatusResult{Containers: containers}
}

// mapContainerToInfo converts a domain container to display info.
func (h *StatusHandler) mapContainerToInfo(c *entities.Container) ContainerInfo {
	return ContainerInfo{
		ID:        c.ID,
		Name:      c.Name,
		Image:     c.Image,
		State:     string(c.State),
		Mode:      string(c.Mode),
		Ports:     formatPorts(c.Ports),
		IsRunning: c.IsRunning(),
		CreatedAt: c.CreatedAt,
	}
}

// formatPorts converts port mappings to a display string.
func formatPorts(portMappings []entities.PortMapping) string {
	if len(portMappings) == 0 {
		return ""
	}

	parts := make([]string, len(portMappings))
	for i, p := range portMappings {
		parts[i] = p.HostPort + ":" + p.ContainerPort
	}
	return strings.Join(parts, ", ")
}
