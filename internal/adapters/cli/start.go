// Package cli provides CLI adapter implementations for command handlers.
// CLI handlers are thin translation layers that delegate to use cases,
// following CLEAN architecture principles.
package cli

import (
	"context"

	"github.com/actualyze-ai/kdo/internal/entities"
	"github.com/actualyze-ai/kdo/internal/usecases/ports"
)

// StartArgs holds CLI arguments for the start command.
type StartArgs struct {
	Name     string
	Image    string
	Mode     entities.ContainerMode
	Detached bool
	WorkDir  string
	EnvVars  map[string]string
	Mounts   []entities.MountMapping
	Ports    []entities.PortMapping
	User     string
	UID      int
	GID      int
}

// StartResult holds the formatted result for CLI output.
type StartResult struct {
	ContainerID   string
	ContainerName string
	IsNew         bool
	IsRunning     bool
}

// UIAdapter defines the interface for UI output operations.
type UIAdapter interface {
	RenderStartSuccess(result StartResult) error
	RenderError(err error) error
}

// StartHandler handles the start command.
type StartHandler struct {
	useCase ports.ContainerStartUseCase
	ui      UIAdapter
}

// NewStartHandler creates a new StartHandler with the given dependencies.
func NewStartHandler(uc ports.ContainerStartUseCase, ui UIAdapter) *StartHandler {
	return &StartHandler{useCase: uc, ui: ui}
}

// Handle executes the start command.
// This method is kept under 20 lines per Uncle Bob's clean code principles.
func (h *StartHandler) Handle(ctx context.Context, args StartArgs) error {
	input := h.mapArgsToInput(args)

	output, err := h.useCase.Execute(ctx, input)
	if err != nil {
		return h.ui.RenderError(err)
	}

	return h.ui.RenderStartSuccess(h.mapOutputToResult(output))
}

// mapArgsToInput converts CLI args to use case input.
func (h *StartHandler) mapArgsToInput(args StartArgs) ports.ContainerStartInput {
	return ports.ContainerStartInput{
		Name:     args.Name,
		Image:    args.Image,
		Mode:     args.Mode,
		Detached: args.Detached,
		WorkDir:  args.WorkDir,
		EnvVars:  args.EnvVars,
		Mounts:   args.Mounts,
		Ports:    args.Ports,
		User:     args.User,
		UID:      args.UID,
		GID:      args.GID,
	}
}

// mapOutputToResult converts use case output to CLI result.
func (h *StartHandler) mapOutputToResult(output *ports.ContainerStartOutput) StartResult {
	result := StartResult{
		ContainerID: output.ContainerID,
		IsNew:       output.IsNew,
	}

	if output.Container != nil {
		result.ContainerName = output.Container.Name
		result.IsRunning = output.Container.IsRunning()
	}

	return result
}
