package container

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/actualyze-ai/kdo/internal/entities"
	"github.com/actualyze-ai/kdo/internal/usecases/ports"
)

// ensureMockContainerRepository is a mock implementation of ports.ContainerRepository
// for testing the EnsureUseCase.
type ensureMockContainerRepository struct {
	// GetRunningFunc is called when GetRunning is invoked.
	GetRunningFunc func(ctx context.Context) (*entities.Container, error)

	// CreateFunc is called when Create is invoked.
	CreateFunc func(ctx context.Context, cfg ports.CreateContainerInput) (string, error)

	// StartFunc is called when Start is invoked.
	StartFunc func(ctx context.Context, id string) error

	// GetFunc is called when Get is invoked.
	GetFunc func(ctx context.Context, id string) (*entities.Container, error)

	// RemoveFunc is called when Remove is invoked.
	RemoveFunc func(ctx context.Context, id string, force bool) error

	// Track method calls for verification.
	GetRunningCalled bool
	CreateCalled     bool
	CreateInput      ports.CreateContainerInput
	StartCalled      bool
	StartID          string
	GetCalled        bool
	GetID            string
	RemoveCalled     bool
	RemoveID         string
	RemoveForce      bool
}

func (m *ensureMockContainerRepository) Create(
	ctx context.Context,
	cfg ports.CreateContainerInput,
) (string, error) {
	m.CreateCalled = true
	m.CreateInput = cfg

	if m.CreateFunc != nil {
		return m.CreateFunc(ctx, cfg)
	}

	return "new-container-id", nil
}

func (m *ensureMockContainerRepository) Start(
	ctx context.Context,
	id string,
) error {
	m.StartCalled = true
	m.StartID = id

	if m.StartFunc != nil {
		return m.StartFunc(ctx, id)
	}

	return nil
}

func (m *ensureMockContainerRepository) Stop(
	_ context.Context,
	_ string,
	_ int,
) error {
	return nil
}

func (m *ensureMockContainerRepository) Remove(
	ctx context.Context,
	id string,
	force bool,
) error {
	m.RemoveCalled = true
	m.RemoveID = id
	m.RemoveForce = force

	if m.RemoveFunc != nil {
		return m.RemoveFunc(ctx, id, force)
	}

	return nil
}

func (m *ensureMockContainerRepository) Get(
	ctx context.Context,
	id string,
) (*entities.Container, error) {
	m.GetCalled = true
	m.GetID = id

	if m.GetFunc != nil {
		return m.GetFunc(ctx, id)
	}

	return &entities.Container{
		ID:        id,
		Name:      "kdo-container",
		Image:     "ghcr.io/actualyze-ai/kdo:latest",
		State:     entities.ContainerStateRunning,
		Mode:      entities.ContainerModeProd,
		CreatedAt: time.Now(),
	}, nil
}

func (m *ensureMockContainerRepository) List(
	_ context.Context,
	_ bool,
) ([]entities.Container, error) {
	return nil, nil
}

func (m *ensureMockContainerRepository) GetRunning(
	ctx context.Context,
) (*entities.Container, error) {
	m.GetRunningCalled = true

	if m.GetRunningFunc != nil {
		return m.GetRunningFunc(ctx)
	}

	return nil, nil
}

// ensureMockConfigProvider is a mock implementation of ports.ConfigProvider
// for testing the EnsureUseCase.
type ensureMockConfigProvider struct{}

func (m *ensureMockConfigProvider) GetString(_ string) string { return "" }
func (m *ensureMockConfigProvider) GetInt(_ string) int       { return 0 }
func (m *ensureMockConfigProvider) GetBool(_ string) bool     { return false }
func (m *ensureMockConfigProvider) IsSet(_ string) bool       { return false }

func TestNewEnsureUseCase(t *testing.T) {
	t.Parallel()

	repo := &ensureMockContainerRepository{}
	config := &ensureMockConfigProvider{}
	uc := NewEnsureUseCase(repo, config)

	if uc == nil {
		t.Fatal("NewEnsureUseCase() returned nil")
	}

	if uc.repo != repo {
		t.Error("NewEnsureUseCase() did not set repo correctly")
	}

	if uc.config != config {
		t.Error("NewEnsureUseCase() did not set config correctly")
	}
}

func TestEnsureUseCase_Execute_ReusesExistingContainer(t *testing.T) {
	t.Parallel()

	existingContainer := &entities.Container{
		ID:        "existing-container-123",
		Name:      "kdo-container",
		Image:     "ghcr.io/actualyze-ai/kdo:latest",
		State:     entities.ContainerStateRunning,
		Mode:      entities.ContainerModeProd,
		CreatedAt: time.Now(),
	}

	repo := &ensureMockContainerRepository{
		GetRunningFunc: func(_ context.Context) (*entities.Container, error) {
			return existingContainer, nil
		},
	}
	config := &ensureMockConfigProvider{}
	uc := NewEnsureUseCase(repo, config)

	input := EnsureInput{
		Name:  "kdo-container",
		Image: "ghcr.io/actualyze-ai/kdo:latest",
		Mode:  entities.ContainerModeProd,
	}

	output, err := uc.Execute(context.Background(), input)

	if err != nil {
		t.Fatalf("Execute() error = %v, want nil", err)
	}

	if output == nil {
		t.Fatal("Execute() output = nil, want non-nil")
	}

	if output.Created {
		t.Error("Execute() output.Created = true, want false")
	}

	if output.Container == nil {
		t.Fatal("Execute() output.Container = nil, want non-nil")
	}

	if output.Container.ID != existingContainer.ID {
		t.Errorf("Execute() Container.ID = %q, want %q",
			output.Container.ID, existingContainer.ID)
	}

	if !repo.GetRunningCalled {
		t.Error("Execute() did not call repo.GetRunning()")
	}

	if repo.CreateCalled {
		t.Error("Execute() called repo.Create() when container already running")
	}

	if repo.StartCalled {
		t.Error("Execute() called repo.Start() when container already running")
	}
}

func TestEnsureUseCase_Execute_CreatesNewContainer(t *testing.T) {
	t.Parallel()

	newContainerID := "new-container-456"
	newContainer := &entities.Container{
		ID:        newContainerID,
		Name:      "kdo-container",
		Image:     "ghcr.io/actualyze-ai/kdo:latest",
		State:     entities.ContainerStateRunning,
		Mode:      entities.ContainerModeDev,
		CreatedAt: time.Now(),
	}

	repo := &ensureMockContainerRepository{
		GetRunningFunc: func(_ context.Context) (*entities.Container, error) {
			return nil, nil // No running container
		},
		CreateFunc: func(_ context.Context, _ ports.CreateContainerInput) (string, error) {
			return newContainerID, nil
		},
		GetFunc: func(_ context.Context, id string) (*entities.Container, error) {
			if id == newContainerID {
				return newContainer, nil
			}
			return nil, nil
		},
	}
	config := &ensureMockConfigProvider{}
	uc := NewEnsureUseCase(repo, config)

	input := EnsureInput{
		Name:    "kdo-container",
		Image:   "ghcr.io/actualyze-ai/kdo:latest",
		Mode:    entities.ContainerModeDev,
		EnvVars: map[string]string{"KEY": "value"},
		Mounts: []entities.MountMapping{
			{Source: "/host/path", Target: "/container/path", ReadOnly: false},
		},
		Ports: []entities.PortMapping{
			{HostPort: "8080", ContainerPort: "80", Protocol: "tcp"},
		},
	}

	output, err := uc.Execute(context.Background(), input)

	if err != nil {
		t.Fatalf("Execute() error = %v, want nil", err)
	}

	if output == nil {
		t.Fatal("Execute() output = nil, want non-nil")
	}

	if !output.Created {
		t.Error("Execute() output.Created = false, want true")
	}

	if output.Container == nil {
		t.Fatal("Execute() output.Container = nil, want non-nil")
	}

	if output.Container.ID != newContainerID {
		t.Errorf("Execute() Container.ID = %q, want %q",
			output.Container.ID, newContainerID)
	}

	if !repo.GetRunningCalled {
		t.Error("Execute() did not call repo.GetRunning()")
	}

	if !repo.CreateCalled {
		t.Error("Execute() did not call repo.Create()")
	}

	if !repo.StartCalled {
		t.Error("Execute() did not call repo.Start()")
	}

	if repo.StartID != newContainerID {
		t.Errorf("Execute() called Start with ID = %q, want %q",
			repo.StartID, newContainerID)
	}
}

func TestEnsureUseCase_Execute_PassesInputToCreate(t *testing.T) {
	t.Parallel()

	repo := &ensureMockContainerRepository{
		GetRunningFunc: func(_ context.Context) (*entities.Container, error) {
			return nil, nil
		},
	}
	config := &ensureMockConfigProvider{}
	uc := NewEnsureUseCase(repo, config)

	input := EnsureInput{
		Name:  "test-container",
		Image: "test-image:v1.0",
		Mode:  entities.ContainerModeDev,
		EnvVars: map[string]string{
			"ENV1": "value1",
			"ENV2": "value2",
		},
		Mounts: []entities.MountMapping{
			{Source: "/src", Target: "/dst", ReadOnly: true},
		},
		Ports: []entities.PortMapping{
			{HostPort: "3000", ContainerPort: "3000", Protocol: "tcp"},
		},
	}

	_, err := uc.Execute(context.Background(), input)
	if err != nil {
		t.Fatalf("Execute() error = %v, want nil", err)
	}

	if repo.CreateInput.Name != input.Name {
		t.Errorf("CreateInput.Name = %q, want %q",
			repo.CreateInput.Name, input.Name)
	}

	if repo.CreateInput.Image != input.Image {
		t.Errorf("CreateInput.Image = %q, want %q",
			repo.CreateInput.Image, input.Image)
	}

	if repo.CreateInput.Mode != input.Mode {
		t.Errorf("CreateInput.Mode = %q, want %q",
			repo.CreateInput.Mode, input.Mode)
	}

	if len(repo.CreateInput.EnvVars) != len(input.EnvVars) {
		t.Errorf("CreateInput.EnvVars length = %d, want %d",
			len(repo.CreateInput.EnvVars), len(input.EnvVars))
	}

	if len(repo.CreateInput.Mounts) != len(input.Mounts) {
		t.Errorf("CreateInput.Mounts length = %d, want %d",
			len(repo.CreateInput.Mounts), len(input.Mounts))
	}

	if len(repo.CreateInput.Ports) != len(input.Ports) {
		t.Errorf("CreateInput.Ports length = %d, want %d",
			len(repo.CreateInput.Ports), len(input.Ports))
	}
}

func TestEnsureUseCase_Execute_GetRunningError(t *testing.T) {
	t.Parallel()

	expectedErr := errors.New("docker daemon unavailable")

	repo := &ensureMockContainerRepository{
		GetRunningFunc: func(_ context.Context) (*entities.Container, error) {
			return nil, expectedErr
		},
	}
	config := &ensureMockConfigProvider{}
	uc := NewEnsureUseCase(repo, config)

	input := EnsureInput{
		Name:  "kdo-container",
		Image: "ghcr.io/actualyze-ai/kdo:latest",
		Mode:  entities.ContainerModeProd,
	}

	output, err := uc.Execute(context.Background(), input)

	if err == nil {
		t.Fatal("Execute() error = nil, want error")
	}

	if output != nil {
		t.Errorf("Execute() output = %v, want nil", output)
	}

	if !errors.Is(err, expectedErr) {
		t.Errorf("Execute() error does not wrap expected error")
	}
}

func TestEnsureUseCase_Execute_CreateError(t *testing.T) {
	t.Parallel()

	expectedErr := errors.New("failed to create container")

	repo := &ensureMockContainerRepository{
		GetRunningFunc: func(_ context.Context) (*entities.Container, error) {
			return nil, nil
		},
		CreateFunc: func(_ context.Context, _ ports.CreateContainerInput) (string, error) {
			return "", expectedErr
		},
	}
	config := &ensureMockConfigProvider{}
	uc := NewEnsureUseCase(repo, config)

	input := EnsureInput{
		Name:  "kdo-container",
		Image: "ghcr.io/actualyze-ai/kdo:latest",
		Mode:  entities.ContainerModeProd,
	}

	output, err := uc.Execute(context.Background(), input)

	if err == nil {
		t.Fatal("Execute() error = nil, want error")
	}

	if output != nil {
		t.Errorf("Execute() output = %v, want nil", output)
	}

	if !errors.Is(err, expectedErr) {
		t.Errorf("Execute() error does not wrap expected error")
	}
}

func TestEnsureUseCase_Execute_StartError_CleansUp(t *testing.T) {
	t.Parallel()

	expectedErr := errors.New("failed to start container")
	createdID := "container-to-cleanup"

	repo := &ensureMockContainerRepository{
		GetRunningFunc: func(_ context.Context) (*entities.Container, error) {
			return nil, nil
		},
		CreateFunc: func(_ context.Context, _ ports.CreateContainerInput) (string, error) {
			return createdID, nil
		},
		StartFunc: func(_ context.Context, _ string) error {
			return expectedErr
		},
	}
	config := &ensureMockConfigProvider{}
	uc := NewEnsureUseCase(repo, config)

	input := EnsureInput{
		Name:  "kdo-container",
		Image: "ghcr.io/actualyze-ai/kdo:latest",
		Mode:  entities.ContainerModeProd,
	}

	output, err := uc.Execute(context.Background(), input)

	if err == nil {
		t.Fatal("Execute() error = nil, want error")
	}

	if output != nil {
		t.Errorf("Execute() output = %v, want nil", output)
	}

	if !errors.Is(err, expectedErr) {
		t.Errorf("Execute() error does not wrap expected error")
	}

	// Verify cleanup was attempted
	if !repo.RemoveCalled {
		t.Error("Execute() did not call repo.Remove() for cleanup")
	}

	if repo.RemoveID != createdID {
		t.Errorf("Execute() called Remove with ID = %q, want %q",
			repo.RemoveID, createdID)
	}

	if !repo.RemoveForce {
		t.Error("Execute() called Remove with force = false, want true")
	}
}

func TestEnsureUseCase_Execute_GetError(t *testing.T) {
	t.Parallel()

	expectedErr := errors.New("failed to get container")
	createdID := "new-container-id"

	repo := &ensureMockContainerRepository{
		GetRunningFunc: func(_ context.Context) (*entities.Container, error) {
			return nil, nil
		},
		CreateFunc: func(_ context.Context, _ ports.CreateContainerInput) (string, error) {
			return createdID, nil
		},
		GetFunc: func(_ context.Context, _ string) (*entities.Container, error) {
			return nil, expectedErr
		},
	}
	config := &ensureMockConfigProvider{}
	uc := NewEnsureUseCase(repo, config)

	input := EnsureInput{
		Name:  "kdo-container",
		Image: "ghcr.io/actualyze-ai/kdo:latest",
		Mode:  entities.ContainerModeProd,
	}

	output, err := uc.Execute(context.Background(), input)

	if err == nil {
		t.Fatal("Execute() error = nil, want error")
	}

	if output != nil {
		t.Errorf("Execute() output = %v, want nil", output)
	}

	if !errors.Is(err, expectedErr) {
		t.Errorf("Execute() error does not wrap expected error")
	}
}

func TestEnsureUseCase_Execute_DifferentModes(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		mode entities.ContainerMode
	}{
		{
			name: "production mode",
			mode: entities.ContainerModeProd,
		},
		{
			name: "development mode",
			mode: entities.ContainerModeDev,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			repo := &ensureMockContainerRepository{
				GetRunningFunc: func(_ context.Context) (*entities.Container, error) {
					return nil, nil
				},
			}
			config := &ensureMockConfigProvider{}
			uc := NewEnsureUseCase(repo, config)

			input := EnsureInput{
				Name:  "kdo-container",
				Image: "ghcr.io/actualyze-ai/kdo:latest",
				Mode:  tt.mode,
			}

			_, err := uc.Execute(context.Background(), input)
			if err != nil {
				t.Fatalf("Execute() error = %v, want nil", err)
			}

			if repo.CreateInput.Mode != tt.mode {
				t.Errorf("CreateInput.Mode = %q, want %q",
					repo.CreateInput.Mode, tt.mode)
			}
		})
	}
}
