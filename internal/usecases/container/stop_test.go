package container

import (
	"context"
	"errors"
	"testing"

	"github.com/actualyze-ai/kdo/internal/entities"
	"github.com/actualyze-ai/kdo/internal/usecases/ports"
)

// mockContainerRepository is a mock implementation of ports.ContainerRepository
// for testing the StopUseCase.
type mockContainerRepository struct {
	// GetFunc is called when Get is invoked.
	GetFunc func(ctx context.Context, id string) (*entities.Container, error)

	// StopFunc is called when Stop is invoked.
	StopFunc func(ctx context.Context, id string, timeout int) error

	// Track method calls for verification.
	GetCalled  bool
	GetID      string
	StopCalled bool
	StopID     string
	StopTime   int
}

func (m *mockContainerRepository) Create(
	_ context.Context,
	_ ports.CreateContainerInput,
) (string, error) {
	return "", nil
}

func (m *mockContainerRepository) Start(_ context.Context, _ string) error {
	return nil
}

func (m *mockContainerRepository) Stop(
	ctx context.Context,
	id string,
	timeout int,
) error {
	m.StopCalled = true
	m.StopID = id
	m.StopTime = timeout

	if m.StopFunc != nil {
		return m.StopFunc(ctx, id, timeout)
	}

	return nil
}

func (m *mockContainerRepository) Remove(
	_ context.Context,
	_ string,
	_ bool,
) error {
	return nil
}

func (m *mockContainerRepository) Get(
	ctx context.Context,
	id string,
) (*entities.Container, error) {
	m.GetCalled = true
	m.GetID = id

	if m.GetFunc != nil {
		return m.GetFunc(ctx, id)
	}

	return &entities.Container{
		ID:    id,
		Name:  "kdo-container",
		Image: "ghcr.io/actualyze-ai/kdo:latest",
		State: entities.ContainerStateStopped,
	}, nil
}

func (m *mockContainerRepository) List(
	_ context.Context,
	_ bool,
) ([]entities.Container, error) {
	return nil, nil
}

func (m *mockContainerRepository) GetRunning(
	_ context.Context,
) (*entities.Container, error) {
	return nil, nil
}

func TestNewStopUseCase(t *testing.T) {
	t.Parallel()

	repo := &mockContainerRepository{}
	uc := NewStopUseCase(repo)

	if uc == nil {
		t.Fatal("NewStopUseCase() returned nil")
	}

	if uc.repo != repo {
		t.Error("NewStopUseCase() did not set repo correctly")
	}
}

func TestStopUseCase_Execute_Success(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name            string
		input           StopInput
		expectedTimeout int
	}{
		{
			name: "stop with default timeout",
			input: StopInput{
				ID:      "container-123",
				Timeout: 10,
				Force:   false,
			},
			expectedTimeout: 10,
		},
		{
			name: "stop with zero timeout",
			input: StopInput{
				ID:      "container-456",
				Timeout: 0,
				Force:   false,
			},
			expectedTimeout: 0,
		},
		{
			name: "force stop ignores timeout",
			input: StopInput{
				ID:      "container-789",
				Timeout: 30,
				Force:   true,
			},
			expectedTimeout: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			repo := &mockContainerRepository{}
			uc := NewStopUseCase(repo)

			output, err := uc.Execute(context.Background(), tt.input)

			if err != nil {
				t.Fatalf("Execute() error = %v, want nil", err)
			}

			if output == nil {
				t.Fatal("Execute() output = nil, want non-nil")
			}

			if !output.Stopped {
				t.Error("Execute() output.Stopped = false, want true")
			}

			if !repo.StopCalled {
				t.Error("Execute() did not call repo.Stop()")
			}

			if repo.StopID != tt.input.ID {
				t.Errorf("Execute() called Stop with ID = %q, want %q",
					repo.StopID, tt.input.ID)
			}

			if repo.StopTime != tt.expectedTimeout {
				t.Errorf("Execute() called Stop with timeout = %d, want %d",
					repo.StopTime, tt.expectedTimeout)
			}
		})
	}
}

func TestStopUseCase_Execute_ValidationError(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		input    StopInput
		errField string
	}{
		{
			name: "empty ID returns validation error",
			input: StopInput{
				ID:      "",
				Timeout: 10,
			},
			errField: "id",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			repo := &mockContainerRepository{}
			uc := NewStopUseCase(repo)

			output, err := uc.Execute(context.Background(), tt.input)

			if err == nil {
				t.Fatal("Execute() error = nil, want validation error")
			}

			if output != nil {
				t.Errorf("Execute() output = %v, want nil", output)
			}

			var valErr *entities.ValidationError
			if !errors.As(err, &valErr) {
				t.Fatalf("Execute() error type = %T, want *entities.ValidationError", err)
			}

			if valErr.Field != tt.errField {
				t.Errorf("ValidationError.Field = %q, want %q", valErr.Field, tt.errField)
			}
		})
	}
}

func TestStopUseCase_Execute_ContainerNotFound(t *testing.T) {
	t.Parallel()

	repo := &mockContainerRepository{
		GetFunc: func(_ context.Context, _ string) (*entities.Container, error) {
			return nil, nil
		},
	}

	uc := NewStopUseCase(repo)

	input := StopInput{
		ID:      "nonexistent-container",
		Timeout: 10,
	}

	output, err := uc.Execute(context.Background(), input)

	if err == nil {
		t.Fatal("Execute() error = nil, want NotFoundError")
	}

	if output != nil {
		t.Errorf("Execute() output = %v, want nil", output)
	}

	var notFoundErr *entities.NotFoundError
	if !errors.As(err, &notFoundErr) {
		t.Fatalf("Execute() error type = %T, want *entities.NotFoundError", err)
	}

	if notFoundErr.Title != input.ID {
		t.Errorf("NotFoundError.Title = %q, want %q", notFoundErr.Title, input.ID)
	}
}

func TestStopUseCase_Execute_GetError(t *testing.T) {
	t.Parallel()

	expectedErr := errors.New("docker daemon unavailable")

	repo := &mockContainerRepository{
		GetFunc: func(_ context.Context, _ string) (*entities.Container, error) {
			return nil, expectedErr
		},
	}

	uc := NewStopUseCase(repo)

	input := StopInput{
		ID:      "container-123",
		Timeout: 10,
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

func TestStopUseCase_Execute_StopError(t *testing.T) {
	t.Parallel()

	expectedErr := errors.New("failed to stop container")

	repo := &mockContainerRepository{
		StopFunc: func(_ context.Context, _ string, _ int) error {
			return expectedErr
		},
	}

	uc := NewStopUseCase(repo)

	input := StopInput{
		ID:      "container-123",
		Timeout: 10,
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

func TestStopUseCase_Execute_ReturnsContainer(t *testing.T) {
	t.Parallel()

	expectedContainer := &entities.Container{
		ID:    "container-123",
		Name:  "kdo-container",
		Image: "ghcr.io/actualyze-ai/kdo:latest",
		State: entities.ContainerStateStopped,
		Mode:  entities.ContainerModeProd,
	}

	callCount := 0
	repo := &mockContainerRepository{
		GetFunc: func(_ context.Context, id string) (*entities.Container, error) {
			callCount++
			if callCount == 1 {
				// First call: verify container exists (running state)
				return &entities.Container{
					ID:    id,
					Name:  "kdo-container",
					Image: "ghcr.io/actualyze-ai/kdo:latest",
					State: entities.ContainerStateRunning,
					Mode:  entities.ContainerModeProd,
				}, nil
			}
			// Second call: return stopped container
			return expectedContainer, nil
		},
	}

	uc := NewStopUseCase(repo)

	input := StopInput{
		ID:      "container-123",
		Timeout: 10,
	}

	output, err := uc.Execute(context.Background(), input)

	if err != nil {
		t.Fatalf("Execute() error = %v, want nil", err)
	}

	if output.Container == nil {
		t.Fatal("Execute() output.Container = nil, want non-nil")
	}

	if output.Container.ID != expectedContainer.ID {
		t.Errorf("Container.ID = %q, want %q",
			output.Container.ID, expectedContainer.ID)
	}

	if output.Container.State != entities.ContainerStateStopped {
		t.Errorf("Container.State = %q, want %q",
			output.Container.State, entities.ContainerStateStopped)
	}
}
