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

// EnsureInput holds parameters for ensuring a container is running.
// All types are domain types from the entities package or primitives.
type EnsureInput struct {
	// Name is the container name (required).
	Name string

	// Image is the container image reference (required).
	Image string

	// Mode is the operational mode (prod or dev).
	Mode entities.ContainerMode

	// Mounts are volume mounts between host and container.
	Mounts []entities.MountMapping

	// Ports are port mappings between host and container.
	Ports []entities.PortMapping

	// EnvVars are environment variables to set in the container.
	EnvVars map[string]string
}

// EnsureOutput holds the result of ensuring a container is running.
type EnsureOutput struct {
	// Container is the domain entity representing the running container.
	Container *entities.Container

	// Created indicates whether a new container was created (true) or
	// an existing container was reused (false).
	Created bool
}

// EnsureUseCase handles container singleton pattern logic.
// It ensures exactly one KDO container is running - either by reusing
// an existing running container or by creating and starting a new one.
type EnsureUseCase struct {
	repo   ports.ContainerRepository
	config ports.ConfigProvider
}

// NewEnsureUseCase creates a new EnsureUseCase with the given dependencies.
// The repository handles container persistence operations, and the config
// provider supplies configuration values.
func NewEnsureUseCase(
	repo ports.ContainerRepository,
	config ports.ConfigProvider,
) *EnsureUseCase {
	return &EnsureUseCase{repo: repo, config: config}
}

// Execute ensures exactly one KDO container is running.
// If a container is already running, it returns that container.
// If no container is running, it creates and starts a new one.
//
// The method follows these steps:
// 1. Check for an existing running container
// 2. If found, return it with Created=false
// 3. Otherwise, create and start a new container
// 4. Return the new container with Created=true
//
// Returns EnsureOutput with container details, or an error if the operation fails.
func (uc *EnsureUseCase) Execute(
	ctx context.Context,
	input EnsureInput,
) (*EnsureOutput, error) {
	existing, err := uc.checkExistingContainer(ctx)
	if err != nil {
		return nil, err
	}

	if existing != nil {
		return existing, nil
	}

	return uc.createAndStartContainer(ctx, input)
}

// checkExistingContainer looks for a running KDO container.
// Returns an EnsureOutput if found, nil if no container is running.
func (uc *EnsureUseCase) checkExistingContainer(
	ctx context.Context,
) (*EnsureOutput, error) {
	existing, err := uc.repo.GetRunning(ctx)
	if err != nil {
		return nil, fmt.Errorf("checking running container: %w", err)
	}

	if existing != nil {
		return &EnsureOutput{
			Container: existing,
			Created:   false,
		}, nil
	}

	return nil, nil
}

// createAndStartContainer creates a new container and starts it.
// If starting fails, the container is removed to avoid leaving orphaned resources.
func (uc *EnsureUseCase) createAndStartContainer(
	ctx context.Context,
	input EnsureInput,
) (*EnsureOutput, error) {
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
func (uc *EnsureUseCase) createContainer(
	ctx context.Context,
	input EnsureInput,
) (string, error) {
	createInput := ports.CreateContainerInput{
		Name:    input.Name,
		Image:   input.Image,
		Mode:    input.Mode,
		EnvVars: input.EnvVars,
		Mounts:  input.Mounts,
		Ports:   input.Ports,
	}

	containerID, err := uc.repo.Create(ctx, createInput)
	if err != nil {
		return "", fmt.Errorf("creating container: %w", err)
	}

	return containerID, nil
}

// startContainer starts a container by ID.
func (uc *EnsureUseCase) startContainer(ctx context.Context, id string) error {
	if err := uc.repo.Start(ctx, id); err != nil {
		return fmt.Errorf("starting container: %w", err)
	}

	return nil
}

// cleanupFailedContainer removes a container that failed to start.
// Errors are ignored since this is a best-effort cleanup.
func (uc *EnsureUseCase) cleanupFailedContainer(ctx context.Context, id string) {
	_ = uc.repo.Remove(ctx, id, true)
}

// buildOutput retrieves the container and builds the output structure.
func (uc *EnsureUseCase) buildOutput(
	ctx context.Context,
	containerID string,
) (*EnsureOutput, error) {
	container, err := uc.repo.Get(ctx, containerID)
	if err != nil {
		return nil, fmt.Errorf("getting container: %w", err)
	}

	return &EnsureOutput{
		Container: container,
		Created:   true,
	}, nil
}
