// Package container provides use cases for container lifecycle management.
// Use cases orchestrate domain entities and port interfaces to implement
// application-specific business logic, following CLEAN architecture principles.
package container

import (
	"context"
	"fmt"

	"github.com/actualyze-ai/kdo/internal/usecases/ports"
)

// StartInput is an alias for ports.ContainerStartInput for backward compatibility.
type StartInput = ports.ContainerStartInput

// StartOutput is an alias for ports.ContainerStartOutput for backward compatibility.
type StartOutput = ports.ContainerStartOutput

// StartUseCase handles container start logic.
// It orchestrates the container lifecycle by checking for existing containers
// and either reusing them or creating new ones as needed.
type StartUseCase struct {
	repo   ports.ContainerRepository
	config ports.ConfigProvider
}

// NewStartUseCase creates a new StartUseCase with the given dependencies.
// The repository handles container persistence operations, and the config
// provider supplies configuration values.
func NewStartUseCase(
	repo ports.ContainerRepository,
	config ports.ConfigProvider,
) *StartUseCase {
	return &StartUseCase{repo: repo, config: config}
}

// Execute starts or reuses a container based on the input parameters.
// If a container with the same image is already running, it is reused.
// Otherwise, a new container is created and started.
//
// The method follows these steps:
// 1. Check for an existing running container
// 2. If found with matching image, reuse it
// 3. Otherwise, create a new container
// 4. Start the new container
// 5. Clean up on failure
//
// Returns StartOutput with container details, or an error if the operation fails.
func (uc *StartUseCase) Execute(
	ctx context.Context,
	input StartInput,
) (*StartOutput, error) {
	existing, err := uc.checkExistingContainer(ctx, input.Image)
	if err != nil {
		return nil, err
	}

	if existing != nil {
		return existing, nil
	}

	return uc.createAndStartContainer(ctx, input)
}

// checkExistingContainer looks for a running container with the same image.
// Returns a StartOutput if found, nil if no matching container exists.
func (uc *StartUseCase) checkExistingContainer(
	ctx context.Context,
	image string,
) (*StartOutput, error) {
	existing, err := uc.repo.GetRunning(ctx)
	if err != nil {
		return nil, fmt.Errorf("checking running container: %w", err)
	}

	if existing != nil && existing.Image == image {
		return &StartOutput{
			ContainerID: existing.ID,
			IsNew:       false,
			Container:   existing,
		}, nil
	}

	return nil, nil
}

// createAndStartContainer creates a new container and starts it.
// If starting fails, the container is removed to avoid leaving orphaned resources.
func (uc *StartUseCase) createAndStartContainer(
	ctx context.Context,
	input StartInput,
) (*StartOutput, error) {
	containerID, err := uc.createContainer(ctx, input)
	if err != nil {
		return nil, err
	}

	if err := uc.startContainer(ctx, containerID); err != nil {
		uc.cleanupFailedContainer(ctx, containerID)
		return nil, err
	}

	return uc.buildOutput(ctx, containerID)
}

// createContainer creates a new container with the given input parameters.
func (uc *StartUseCase) createContainer(
	ctx context.Context,
	input StartInput,
) (string, error) {
	createInput := ports.CreateContainerInput{
		Name:        input.Name,
		Image:       input.Image,
		Mode:        input.Mode,
		Interactive: !input.Detached,
		Detached:    input.Detached,
		WorkDir:     input.WorkDir,
		EnvVars:     input.EnvVars,
		Mounts:      input.Mounts,
		Ports:       input.Ports,
		User:        input.User,
		UID:         input.UID,
		GID:         input.GID,
	}

	containerID, err := uc.repo.Create(ctx, createInput)
	if err != nil {
		return "", fmt.Errorf("creating container: %w", err)
	}

	return containerID, nil
}

// startContainer starts a container by ID.
func (uc *StartUseCase) startContainer(ctx context.Context, id string) error {
	if err := uc.repo.Start(ctx, id); err != nil {
		return fmt.Errorf("starting container: %w", err)
	}

	return nil
}

// cleanupFailedContainer removes a container that failed to start.
// Errors are ignored since this is a best-effort cleanup.
func (uc *StartUseCase) cleanupFailedContainer(ctx context.Context, id string) {
	_ = uc.repo.Remove(ctx, id, true)
}

// buildOutput retrieves the container and builds the output structure.
func (uc *StartUseCase) buildOutput(
	ctx context.Context,
	containerID string,
) (*StartOutput, error) {
	container, err := uc.repo.Get(ctx, containerID)
	if err != nil {
		return nil, fmt.Errorf("getting container: %w", err)
	}

	return &StartOutput{
		ContainerID: containerID,
		IsNew:       true,
		Container:   container,
	}, nil
}
