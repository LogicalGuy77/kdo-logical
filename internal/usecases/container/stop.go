// Package container provides use cases for container lifecycle management.
// Use cases orchestrate domain entities and port interfaces to implement
// application-specific business logic, following CLEAN architecture principles.
package container

import (
	"context"
	"fmt"

	"github.com/actualyze-ai/kdo/internal/entities"
	"github.com/actualyze-ai/kdo/internal/usecases/ports"
)

// StopInput is an alias for ports.ContainerStopInput for backward compatibility.
type StopInput = ports.ContainerStopInput

// StopOutput is an alias for ports.ContainerStopOutput for backward compatibility.
type StopOutput = ports.ContainerStopOutput

// StopUseCase handles container stop logic.
// It orchestrates the container lifecycle by stopping running containers
// with configurable timeout and force options.
type StopUseCase struct {
	repo ports.ContainerRepository
}

// NewStopUseCase creates a new StopUseCase with the given dependencies.
// The repository handles container persistence operations.
func NewStopUseCase(repo ports.ContainerRepository) *StopUseCase {
	return &StopUseCase{repo: repo}
}

// Execute stops a container based on the input parameters.
// If Force is true, the container is killed immediately.
// Otherwise, a graceful stop is attempted with the specified timeout.
//
// The method follows these steps:
// 1. Validate the input
// 2. Verify the container exists
// 3. Stop the container with the specified timeout
// 4. Retrieve the updated container state
//
// Returns StopOutput with container details, or an error if the operation fails.
func (uc *StopUseCase) Execute(
	ctx context.Context,
	input StopInput,
) (*StopOutput, error) {
	if err := uc.validateInput(input); err != nil {
		return nil, err
	}

	if err := uc.verifyContainerExists(ctx, input.ID); err != nil {
		return nil, err
	}

	if err := uc.stopContainer(ctx, input); err != nil {
		return nil, err
	}

	return uc.buildOutput(ctx, input.ID)
}

// validateInput validates the stop input parameters.
func (uc *StopUseCase) validateInput(input StopInput) error {
	if input.ID == "" {
		return &entities.ValidationError{
			Field:   "id",
			Message: "cannot be empty",
		}
	}

	return nil
}

// verifyContainerExists checks that the container exists.
func (uc *StopUseCase) verifyContainerExists(
	ctx context.Context,
	id string,
) error {
	container, err := uc.repo.Get(ctx, id)
	if err != nil {
		return fmt.Errorf("checking container: %w", err)
	}

	if container == nil {
		return &entities.NotFoundError{Title: id}
	}

	return nil
}

// stopContainer stops the container with the specified timeout.
func (uc *StopUseCase) stopContainer(
	ctx context.Context,
	input StopInput,
) error {
	timeout := input.Timeout
	if input.Force {
		timeout = 0
	}

	if err := uc.repo.Stop(ctx, input.ID, timeout); err != nil {
		return fmt.Errorf("stopping container: %w", err)
	}

	return nil
}

// buildOutput retrieves the container and builds the output structure.
func (uc *StopUseCase) buildOutput(
	ctx context.Context,
	containerID string,
) (*StopOutput, error) {
	container, err := uc.repo.Get(ctx, containerID)
	if err != nil {
		return nil, fmt.Errorf("getting container: %w", err)
	}

	return &StopOutput{
		Stopped:   true,
		Container: container,
	}, nil
}
