// Package cli provides CLI adapter implementations for command handlers.
// CLI handlers are thin translation layers that delegate to use cases,
// following CLEAN architecture principles.
package cli

import (
	"context"

	"github.com/actualyze-ai/kdo/internal/usecases/ports"
)

// StopArgs holds CLI arguments for the stop command.
type StopArgs struct {
	ID      string
	Timeout int
	Force   bool
}

// StopResult holds the formatted result for CLI output.
type StopResult struct {
	ContainerID   string
	ContainerName string
	Stopped       bool
}

// StopUIAdapter defines the interface for stop command UI output operations.
type StopUIAdapter interface {
	RenderStopSuccess(result StopResult) error
	RenderError(err error) error
}

// StopHandler handles the stop command.
type StopHandler struct {
	useCase ports.ContainerStopUseCase
	ui      StopUIAdapter
}

// NewStopHandler creates a new StopHandler with the given dependencies.
func NewStopHandler(uc ports.ContainerStopUseCase, ui StopUIAdapter) *StopHandler {
	return &StopHandler{useCase: uc, ui: ui}
}

// Handle executes the stop command.
// This method is kept under 20 lines per Uncle Bob's clean code principles.
func (h *StopHandler) Handle(ctx context.Context, args StopArgs) error {
	input := h.mapArgsToInput(args)

	output, err := h.useCase.Execute(ctx, input)
	if err != nil {
		return h.ui.RenderError(err)
	}

	return h.ui.RenderStopSuccess(h.mapOutputToResult(output))
}

// mapArgsToInput converts CLI args to use case input.
func (h *StopHandler) mapArgsToInput(args StopArgs) ports.ContainerStopInput {
	return ports.ContainerStopInput{
		ID:      args.ID,
		Timeout: args.Timeout,
		Force:   args.Force,
	}
}

// mapOutputToResult converts use case output to CLI result.
func (h *StopHandler) mapOutputToResult(output *ports.ContainerStopOutput) StopResult {
	result := StopResult{
		Stopped: output.Stopped,
	}

	if output.Container != nil {
		result.ContainerID = output.Container.ID
		result.ContainerName = output.Container.Name
	}

	return result
}
