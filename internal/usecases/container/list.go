// Package container provides use cases for container lifecycle management.
// Use cases orchestrate domain entities and port interfaces to implement
// application-specific business logic, following CLEAN architecture principles.
package container

import (
	"context"
	"fmt"

	"github.com/actualyze-ai/kdo/internal/usecases/ports"
)

// ListInput is an alias for ports.ContainerListInput for backward compatibility.
type ListInput = ports.ContainerListInput

// ListOutput is an alias for ports.ContainerListOutput for backward compatibility.
type ListOutput = ports.ContainerListOutput

// ListUseCase handles container listing logic.
// It retrieves containers from the repository based on the filter criteria.
type ListUseCase struct {
	repo ports.ContainerRepository
}

// NewListUseCase creates a new ListUseCase with the given dependencies.
// The repository handles container persistence operations.
func NewListUseCase(repo ports.ContainerRepository) *ListUseCase {
	return &ListUseCase{repo: repo}
}

// Execute lists containers based on the input parameters.
// If All is true, all containers are returned including stopped ones.
// Otherwise, only running containers are returned.
//
// Returns ListOutput with container list, or an error if the operation fails.
func (uc *ListUseCase) Execute(
	ctx context.Context,
	input ListInput,
) (*ListOutput, error) {
	containers, err := uc.repo.List(ctx, input.All)
	if err != nil {
		return nil, fmt.Errorf("listing containers: %w", err)
	}

	return &ListOutput{
		Containers: containers,
	}, nil
}
