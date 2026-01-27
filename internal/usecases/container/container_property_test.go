//go:build property

// Package container provides use cases for container lifecycle management.
// This file contains property-based tests for container use case orchestration.
package container

import (
	"context"
	"reflect"
	"testing"
	"time"

	"github.com/actualyze-ai/kdo/internal/entities"
	"github.com/actualyze-ai/kdo/internal/usecases/ports"
	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

// Feature: clean-12factor-refactor, Property 3: Use Case Orchestration Correctness
// Use cases correctly orchestrate domain operations:
// - StartUseCase creates container when none exists
// - StartUseCase reuses container when one exists
// - StopUseCase stops running containers
// - EnsureUseCase implements singleton pattern correctly
//
// **Validates: Requirements 2.3, 2.7**

// propertyMockContainerRepository is a configurable mock for property testing.
// Named with "property" prefix to avoid conflicts with unit test mocks.
type propertyMockContainerRepository struct {
	// Behavior configuration
	existingContainer *entities.Container
	createError       error
	startError        error
	stopError         error
	getError          error
	listContainers    []entities.Container

	// Call tracking
	getRunningCalled bool
	createCalled     bool
	createInput      ports.CreateContainerInput
	startCalled      bool
	startID          string
	stopCalled       bool
	stopID           string
	stopTimeout      int
	getCalled        bool
	getID            string
	listCalled       bool
	listAll          bool
	removeCalled     bool
	removeID         string
	removeForce      bool
}

func (m *propertyMockContainerRepository) Create(
	_ context.Context,
	cfg ports.CreateContainerInput,
) (string, error) {
	m.createCalled = true
	m.createInput = cfg

	if m.createError != nil {
		return "", m.createError
	}

	return "new-container-id", nil
}

func (m *propertyMockContainerRepository) Start(_ context.Context, id string) error {
	m.startCalled = true
	m.startID = id

	return m.startError
}

func (m *propertyMockContainerRepository) Stop(
	_ context.Context,
	id string,
	timeout int,
) error {
	m.stopCalled = true
	m.stopID = id
	m.stopTimeout = timeout

	return m.stopError
}

func (m *propertyMockContainerRepository) Remove(
	_ context.Context,
	id string,
	force bool,
) error {
	m.removeCalled = true
	m.removeID = id
	m.removeForce = force

	return nil
}

func (m *propertyMockContainerRepository) Get(
	_ context.Context,
	id string,
) (*entities.Container, error) {
	m.getCalled = true
	m.getID = id

	if m.getError != nil {
		return nil, m.getError
	}

	// Return existing container if ID matches
	if m.existingContainer != nil && m.existingContainer.ID == id {
		return m.existingContainer, nil
	}

	// Return a new container for newly created containers
	return &entities.Container{
		ID:        id,
		Name:      "kdo-container",
		Image:     "ghcr.io/actualyze-ai/kdo:latest",
		State:     entities.ContainerStateRunning,
		Mode:      entities.ContainerModeProd,
		CreatedAt: time.Now(),
	}, nil
}

func (m *propertyMockContainerRepository) List(
	_ context.Context,
	all bool,
) ([]entities.Container, error) {
	m.listCalled = true
	m.listAll = all

	if all {
		return m.listContainers, nil
	}

	// Filter to only running containers
	var running []entities.Container
	for _, c := range m.listContainers {
		if c.IsRunning() {
			running = append(running, c)
		}
	}

	return running, nil
}

func (m *propertyMockContainerRepository) GetRunning(
	_ context.Context,
) (*entities.Container, error) {
	m.getRunningCalled = true

	return m.existingContainer, nil
}

// propertyMockConfigProvider is a simple mock for property testing.
type propertyMockConfigProvider struct{}

func (m *propertyMockConfigProvider) GetString(_ string) string { return "" }
func (m *propertyMockConfigProvider) GetInt(_ string) int       { return 0 }
func (m *propertyMockConfigProvider) GetBool(_ string) bool     { return false }
func (m *propertyMockConfigProvider) IsSet(_ string) bool       { return false }

// TestStartUseCaseOrchestrationProperty tests that StartUseCase correctly
// orchestrates container operations.
func TestStartUseCaseOrchestrationProperty(t *testing.T) {
	t.Parallel()

	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	// Feature: clean-12factor-refactor, Property 3: Use Case Orchestration Correctness
	// Property: StartUseCase creates container when none exists
	properties.Property("creates container when none exists", prop.ForAll(
		func(input StartInput) bool {
			if input.Name == "" || input.Image == "" {
				return true // Skip invalid inputs
			}

			repo := &propertyMockContainerRepository{
				existingContainer: nil, // No existing container
			}
			config := &propertyMockConfigProvider{}
			uc := NewStartUseCase(repo, config)

			output, err := uc.Execute(context.Background(), input)

			// Should succeed
			if err != nil {
				return false
			}

			// Should have called GetRunning to check for existing
			if !repo.getRunningCalled {
				return false
			}

			// Should have created a new container
			if !repo.createCalled {
				return false
			}

			// Should have started the container
			if !repo.startCalled {
				return false
			}

			// Output should indicate new container
			if output == nil || !output.IsNew {
				return false
			}

			return true
		},
		genStartInput(),
	))

	// Feature: clean-12factor-refactor, Property 3: Use Case Orchestration Correctness
	// Property: StartUseCase reuses container when one exists with same image
	properties.Property("reuses container when one exists with same image", prop.ForAll(
		func(input StartInput) bool {
			if input.Name == "" || input.Image == "" {
				return true // Skip invalid inputs
			}

			existingContainer := &entities.Container{
				ID:        "existing-container-id",
				Name:      "kdo-container",
				Image:     input.Image, // Same image as input
				State:     entities.ContainerStateRunning,
				Mode:      entities.ContainerModeProd,
				CreatedAt: time.Now(),
			}

			repo := &propertyMockContainerRepository{
				existingContainer: existingContainer,
			}
			config := &propertyMockConfigProvider{}
			uc := NewStartUseCase(repo, config)

			output, err := uc.Execute(context.Background(), input)

			// Should succeed
			if err != nil {
				return false
			}

			// Should have called GetRunning
			if !repo.getRunningCalled {
				return false
			}

			// Should NOT have created a new container
			if repo.createCalled {
				return false
			}

			// Should NOT have started a container
			if repo.startCalled {
				return false
			}

			// Output should indicate reused container
			if output == nil || output.IsNew {
				return false
			}

			// Should return the existing container
			if output.ContainerID != existingContainer.ID {
				return false
			}

			return true
		},
		genStartInput(),
	))

	// Feature: clean-12factor-refactor, Property 3: Use Case Orchestration Correctness
	// Property: StartUseCase returns domain entities in output
	properties.Property("returns domain entities in output", prop.ForAll(
		func(input StartInput) bool {
			if input.Name == "" || input.Image == "" {
				return true // Skip invalid inputs
			}

			repo := &propertyMockContainerRepository{
				existingContainer: nil,
			}
			config := &propertyMockConfigProvider{}
			uc := NewStartUseCase(repo, config)

			output, err := uc.Execute(context.Background(), input)

			if err != nil {
				return false
			}

			// Output must contain a Container entity
			if output == nil || output.Container == nil {
				return false
			}

			// Container must have required fields
			if output.Container.ID == "" {
				return false
			}

			return true
		},
		genStartInput(),
	))

	properties.TestingRun(t)
}

// TestStopUseCaseOrchestrationProperty tests that StopUseCase correctly
// orchestrates container stop operations.
func TestStopUseCaseOrchestrationProperty(t *testing.T) {
	t.Parallel()

	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	// Feature: clean-12factor-refactor, Property 3: Use Case Orchestration Correctness
	// Property: StopUseCase stops running containers
	properties.Property("stops running containers", prop.ForAll(
		func(containerID string, timeout int, force bool) bool {
			if containerID == "" {
				return true // Skip empty IDs
			}

			existingContainer := &entities.Container{
				ID:        containerID,
				Name:      "kdo-container",
				Image:     "ghcr.io/actualyze-ai/kdo:latest",
				State:     entities.ContainerStateRunning,
				Mode:      entities.ContainerModeProd,
				CreatedAt: time.Now(),
			}

			repo := &propertyMockContainerRepository{
				existingContainer: existingContainer,
			}
			uc := NewStopUseCase(repo)

			input := StopInput{
				ID:      containerID,
				Timeout: timeout,
				Force:   force,
			}

			output, err := uc.Execute(context.Background(), input)

			// Should succeed
			if err != nil {
				return false
			}

			// Should have called Get to verify container exists
			if !repo.getCalled {
				return false
			}

			// Should have called Stop
			if !repo.stopCalled {
				return false
			}

			// Should have stopped the correct container
			if repo.stopID != containerID {
				return false
			}

			// Output should indicate success
			if output == nil || !output.Stopped {
				return false
			}

			return true
		},
		genNonEmptyString(),
		gen.IntRange(0, 60),
		gen.Bool(),
	))

	// Feature: clean-12factor-refactor, Property 3: Use Case Orchestration Correctness
	// Property: StopUseCase validates input ID
	properties.Property("validates input ID is not empty", prop.ForAll(
		func(timeout int) bool {
			repo := &propertyMockContainerRepository{}
			uc := NewStopUseCase(repo)

			input := StopInput{
				ID:      "", // Empty ID
				Timeout: timeout,
			}

			_, err := uc.Execute(context.Background(), input)

			// Should fail with ValidationError
			if err == nil {
				return false
			}

			valErr, ok := err.(*entities.ValidationError)
			if !ok {
				return false
			}

			return valErr.Field == "id"
		},
		gen.IntRange(0, 60),
	))

	// Feature: clean-12factor-refactor, Property 3: Use Case Orchestration Correctness
	// Property: StopUseCase returns NotFoundError for non-existent containers
	properties.Property("returns NotFoundError for non-existent containers", prop.ForAll(
		func(containerID string) bool {
			if containerID == "" {
				return true // Skip empty IDs
			}

			// Create a mock that returns nil for Get (container not found)
			repo := &propertyMockRepoWithNilGet{}
			uc := NewStopUseCase(repo)

			input := StopInput{
				ID: containerID,
			}

			_, err := uc.Execute(context.Background(), input)

			// Should fail with NotFoundError
			if err == nil {
				return false
			}

			_, ok := err.(*entities.NotFoundError)

			return ok
		},
		genNonEmptyString(),
	))

	// Feature: clean-12factor-refactor, Property 3: Use Case Orchestration Correctness
	// Property: StopUseCase uses timeout=0 when Force is true
	properties.Property("uses timeout=0 when Force is true", prop.ForAll(
		func(containerID string, timeout int) bool {
			if containerID == "" {
				return true // Skip empty IDs
			}

			existingContainer := &entities.Container{
				ID:        containerID,
				Name:      "kdo-container",
				Image:     "ghcr.io/actualyze-ai/kdo:latest",
				State:     entities.ContainerStateRunning,
				Mode:      entities.ContainerModeProd,
				CreatedAt: time.Now(),
			}

			repo := &propertyMockContainerRepository{
				existingContainer: existingContainer,
			}
			uc := NewStopUseCase(repo)

			input := StopInput{
				ID:      containerID,
				Timeout: timeout,
				Force:   true, // Force stop
			}

			_, err := uc.Execute(context.Background(), input)

			if err != nil {
				return false
			}

			// When Force is true, timeout should be 0
			return repo.stopTimeout == 0
		},
		genNonEmptyString(),
		gen.IntRange(1, 60), // Non-zero timeout
	))

	properties.TestingRun(t)
}

// propertyMockRepoWithNilGet returns nil for Get calls (container not found).
type propertyMockRepoWithNilGet struct {
	propertyMockContainerRepository
}

func (m *propertyMockRepoWithNilGet) Get(
	_ context.Context,
	_ string,
) (*entities.Container, error) {
	return nil, nil
}

// TestEnsureUseCaseOrchestrationProperty tests that EnsureUseCase correctly
// implements the singleton pattern.
func TestEnsureUseCaseOrchestrationProperty(t *testing.T) {
	t.Parallel()

	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	// Feature: clean-12factor-refactor, Property 3: Use Case Orchestration Correctness
	// Property: EnsureUseCase returns exactly one container (singleton pattern)
	properties.Property("returns exactly one container", prop.ForAll(
		func(input EnsureInput) bool {
			if input.Name == "" || input.Image == "" {
				return true // Skip invalid inputs
			}

			repo := &propertyMockContainerRepository{
				existingContainer: nil,
			}
			config := &propertyMockConfigProvider{}
			uc := NewEnsureUseCase(repo, config)

			output, err := uc.Execute(context.Background(), input)

			if err != nil {
				return false
			}

			// Must return exactly one container
			if output == nil || output.Container == nil {
				return false
			}

			// Container must have an ID
			if output.Container.ID == "" {
				return false
			}

			return true
		},
		genEnsureInput(),
	))

	// Feature: clean-12factor-refactor, Property 3: Use Case Orchestration Correctness
	// Property: EnsureUseCase reuses existing container when one is running
	properties.Property("reuses existing container when one is running", prop.ForAll(
		func(input EnsureInput) bool {
			if input.Name == "" || input.Image == "" {
				return true // Skip invalid inputs
			}

			existingContainer := &entities.Container{
				ID:        "existing-singleton-id",
				Name:      "kdo-container",
				Image:     "ghcr.io/actualyze-ai/kdo:latest",
				State:     entities.ContainerStateRunning,
				Mode:      entities.ContainerModeProd,
				CreatedAt: time.Now(),
			}

			repo := &propertyMockContainerRepository{
				existingContainer: existingContainer,
			}
			config := &propertyMockConfigProvider{}
			uc := NewEnsureUseCase(repo, config)

			output, err := uc.Execute(context.Background(), input)

			if err != nil {
				return false
			}

			// Should have called GetRunning
			if !repo.getRunningCalled {
				return false
			}

			// Should NOT have created a new container
			if repo.createCalled {
				return false
			}

			// Output should indicate not created
			if output == nil || output.Created {
				return false
			}

			// Should return the existing container
			if output.Container.ID != existingContainer.ID {
				return false
			}

			return true
		},
		genEnsureInput(),
	))

	// Feature: clean-12factor-refactor, Property 3: Use Case Orchestration Correctness
	// Property: EnsureUseCase creates container when none exists
	properties.Property("creates container when none exists", prop.ForAll(
		func(input EnsureInput) bool {
			if input.Name == "" || input.Image == "" {
				return true // Skip invalid inputs
			}

			repo := &propertyMockContainerRepository{
				existingContainer: nil, // No existing container
			}
			config := &propertyMockConfigProvider{}
			uc := NewEnsureUseCase(repo, config)

			output, err := uc.Execute(context.Background(), input)

			if err != nil {
				return false
			}

			// Should have called GetRunning
			if !repo.getRunningCalled {
				return false
			}

			// Should have created a new container
			if !repo.createCalled {
				return false
			}

			// Should have started the container
			if !repo.startCalled {
				return false
			}

			// Output should indicate created
			if output == nil || !output.Created {
				return false
			}

			return true
		},
		genEnsureInput(),
	))

	properties.TestingRun(t)
}

// TestListUseCaseOrchestrationProperty tests that ListUseCase correctly
// filters containers based on the All flag.
func TestListUseCaseOrchestrationProperty(t *testing.T) {
	t.Parallel()

	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	// Feature: clean-12factor-refactor, Property 3: Use Case Orchestration Correctness
	// Property: ListUseCase returns all containers when All=true
	properties.Property("returns all containers when All=true", prop.ForAll(
		func(containers []entities.Container) bool {
			repo := &propertyMockContainerRepository{
				listContainers: containers,
			}
			uc := NewListUseCase(repo)

			input := ListInput{All: true}
			output, err := uc.Execute(context.Background(), input)

			if err != nil {
				return false
			}

			// Should have called List with all=true
			if !repo.listCalled || !repo.listAll {
				return false
			}

			// Should return all containers
			if output == nil {
				return false
			}

			return len(output.Containers) == len(containers)
		},
		genContainerSlice(),
	))

	// Feature: clean-12factor-refactor, Property 3: Use Case Orchestration Correctness
	// Property: ListUseCase returns only running containers when All=false
	properties.Property("returns only running containers when All=false", prop.ForAll(
		func(containers []entities.Container) bool {
			repo := &propertyMockContainerRepository{
				listContainers: containers,
			}
			uc := NewListUseCase(repo)

			input := ListInput{All: false}
			output, err := uc.Execute(context.Background(), input)

			if err != nil {
				return false
			}

			// Should have called List with all=false
			if !repo.listCalled || repo.listAll {
				return false
			}

			// Count expected running containers
			expectedRunning := 0
			for _, c := range containers {
				if c.IsRunning() {
					expectedRunning++
				}
			}

			// Should return only running containers
			if output == nil {
				return false
			}

			return len(output.Containers) == expectedRunning
		},
		genContainerSlice(),
	))

	// Feature: clean-12factor-refactor, Property 3: Use Case Orchestration Correctness
	// Property: ListUseCase returns domain entities
	properties.Property("returns domain entities", prop.ForAll(
		func(all bool) bool {
			containers := []entities.Container{
				{
					ID:        "container-1",
					Name:      "kdo-1",
					Image:     "image:v1",
					State:     entities.ContainerStateRunning,
					Mode:      entities.ContainerModeProd,
					CreatedAt: time.Now(),
				},
			}

			repo := &propertyMockContainerRepository{
				listContainers: containers,
			}
			uc := NewListUseCase(repo)

			input := ListInput{All: all}
			output, err := uc.Execute(context.Background(), input)

			if err != nil {
				return false
			}

			if output == nil {
				return false
			}

			// All returned items must be valid Container entities
			for _, c := range output.Containers {
				if c.ID == "" || c.Name == "" || c.Image == "" {
					return false
				}
			}

			return true
		},
		gen.Bool(),
	))

	properties.TestingRun(t)
}

// Generator functions for property-based testing

// genStartInput generates random StartInput instances.
func genStartInput() gopter.Gen {
	return gopter.CombineGens(
		genNonEmptyString(), // Name
		genNonEmptyString(), // Image
		genContainerMode(),  // Mode
		gen.Bool(),          // Detached
		gen.AnyString(),     // WorkDir
		gen.MapOf(gen.Identifier(), gen.Identifier()), // EnvVars
	).Map(func(vals []interface{}) StartInput {
		envVars := vals[5].(map[string]string)
		if envVars == nil {
			envVars = make(map[string]string)
		}

		return StartInput{
			Name:     vals[0].(string),
			Image:    vals[1].(string),
			Mode:     vals[2].(entities.ContainerMode),
			Detached: vals[3].(bool),
			WorkDir:  vals[4].(string),
			EnvVars:  envVars,
		}
	})
}

// genEnsureInput generates random EnsureInput instances.
func genEnsureInput() gopter.Gen {
	return gopter.CombineGens(
		genNonEmptyString(),                           // Name
		genNonEmptyString(),                           // Image
		genContainerMode(),                            // Mode
		gen.MapOf(gen.Identifier(), gen.Identifier()), // EnvVars
	).Map(func(vals []interface{}) EnsureInput {
		envVars := vals[3].(map[string]string)
		if envVars == nil {
			envVars = make(map[string]string)
		}

		return EnsureInput{
			Name:    vals[0].(string),
			Image:   vals[1].(string),
			Mode:    vals[2].(entities.ContainerMode),
			EnvVars: envVars,
		}
	})
}

// genContainerMode generates random ContainerMode values.
func genContainerMode() gopter.Gen {
	return gen.OneConstOf(
		entities.ContainerModeProd,
		entities.ContainerModeDev,
	)
}

// genNonEmptyString generates non-empty strings.
func genNonEmptyString() gopter.Gen {
	return gen.IntRange(1, 50).FlatMap(func(length interface{}) gopter.Gen {
		return gen.SliceOfN(length.(int), gen.AlphaNumChar()).Map(func(chars []rune) string {
			return string(chars)
		})
	}, reflect.TypeOf(""))
}

// genContainerSlice generates slices of Container entities.
func genContainerSlice() gopter.Gen {
	return gen.SliceOfN(5, genContainer())
}

// genContainer generates random Container instances.
func genContainer() gopter.Gen {
	return gopter.CombineGens(
		genNonEmptyString(), // ID
		genNonEmptyString(), // Name
		genNonEmptyString(), // Image
		genContainerState(), // State
		genContainerMode(),  // Mode
	).Map(func(vals []interface{}) entities.Container {
		return entities.Container{
			ID:        vals[0].(string),
			Name:      vals[1].(string),
			Image:     vals[2].(string),
			State:     vals[3].(entities.ContainerState),
			Mode:      vals[4].(entities.ContainerMode),
			CreatedAt: time.Now(),
		}
	})
}

// genContainerState generates random ContainerState values.
func genContainerState() gopter.Gen {
	return gen.OneConstOf(
		entities.ContainerStateCreated,
		entities.ContainerStateRunning,
		entities.ContainerStatePaused,
		entities.ContainerStateStopped,
		entities.ContainerStateExited,
		entities.ContainerStateRemoving,
	)
}
