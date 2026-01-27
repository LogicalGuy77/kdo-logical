package container

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/actualyze-ai/kdo/internal/entities"
	"github.com/actualyze-ai/kdo/internal/usecases/ports"
)

// listMockContainerRepository is a mock implementation of ports.ContainerRepository
// for testing the ListUseCase.
type listMockContainerRepository struct {
	// ListFunc is called when List is invoked.
	ListFunc func(ctx context.Context, all bool) ([]entities.Container, error)

	// Track method calls for verification.
	ListCalled bool
	ListAll    bool
}

func (m *listMockContainerRepository) Create(
	_ context.Context,
	_ ports.CreateContainerInput,
) (string, error) {
	return "", nil
}

func (m *listMockContainerRepository) Start(_ context.Context, _ string) error {
	return nil
}

func (m *listMockContainerRepository) Stop(
	_ context.Context,
	_ string,
	_ int,
) error {
	return nil
}

func (m *listMockContainerRepository) Remove(
	_ context.Context,
	_ string,
	_ bool,
) error {
	return nil
}

func (m *listMockContainerRepository) Get(
	_ context.Context,
	_ string,
) (*entities.Container, error) {
	return nil, nil
}

func (m *listMockContainerRepository) List(
	ctx context.Context,
	all bool,
) ([]entities.Container, error) {
	m.ListCalled = true
	m.ListAll = all

	if m.ListFunc != nil {
		return m.ListFunc(ctx, all)
	}

	return []entities.Container{}, nil
}

func (m *listMockContainerRepository) GetRunning(
	_ context.Context,
) (*entities.Container, error) {
	return nil, nil
}

func TestNewListUseCase(t *testing.T) {
	t.Parallel()

	repo := &listMockContainerRepository{}
	uc := NewListUseCase(repo)

	if uc == nil {
		t.Fatal("NewListUseCase() returned nil")
	}

	if uc.repo != repo {
		t.Error("NewListUseCase() did not set repo correctly")
	}
}

func TestListUseCase_Execute_Success(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		input       ListInput
		containers  []entities.Container
		expectedAll bool
	}{
		{
			name:        "list running containers only",
			input:       ListInput{All: false},
			expectedAll: false,
			containers: []entities.Container{
				{
					ID:        "container-1",
					Name:      "kdo-container",
					Image:     "ghcr.io/actualyze-ai/kdo:latest",
					State:     entities.ContainerStateRunning,
					Mode:      entities.ContainerModeProd,
					CreatedAt: time.Now(),
				},
			},
		},
		{
			name:        "list all containers",
			input:       ListInput{All: true},
			expectedAll: true,
			containers: []entities.Container{
				{
					ID:        "container-1",
					Name:      "kdo-container",
					Image:     "ghcr.io/actualyze-ai/kdo:latest",
					State:     entities.ContainerStateRunning,
					Mode:      entities.ContainerModeProd,
					CreatedAt: time.Now(),
				},
				{
					ID:        "container-2",
					Name:      "kdo-container-old",
					Image:     "ghcr.io/actualyze-ai/kdo:v0.1.0",
					State:     entities.ContainerStateStopped,
					Mode:      entities.ContainerModeDev,
					CreatedAt: time.Now().Add(-24 * time.Hour),
				},
			},
		},
		{
			name:        "list returns empty when no containers",
			input:       ListInput{All: true},
			expectedAll: true,
			containers:  []entities.Container{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			repo := &listMockContainerRepository{
				ListFunc: func(_ context.Context, _ bool) ([]entities.Container, error) {
					return tt.containers, nil
				},
			}
			uc := NewListUseCase(repo)

			output, err := uc.Execute(context.Background(), tt.input)

			if err != nil {
				t.Fatalf("Execute() error = %v, want nil", err)
			}

			if output == nil {
				t.Fatal("Execute() output = nil, want non-nil")
			}

			if !repo.ListCalled {
				t.Error("Execute() did not call repo.List()")
			}

			if repo.ListAll != tt.expectedAll {
				t.Errorf("Execute() called List with all = %v, want %v",
					repo.ListAll, tt.expectedAll)
			}

			if len(output.Containers) != len(tt.containers) {
				t.Errorf("Execute() returned %d containers, want %d",
					len(output.Containers), len(tt.containers))
			}

			for i, c := range output.Containers {
				if c.ID != tt.containers[i].ID {
					t.Errorf("Container[%d].ID = %q, want %q",
						i, c.ID, tt.containers[i].ID)
				}
			}
		})
	}
}

func TestListUseCase_Execute_ListError(t *testing.T) {
	t.Parallel()

	expectedErr := errors.New("docker daemon unavailable")

	repo := &listMockContainerRepository{
		ListFunc: func(_ context.Context, _ bool) ([]entities.Container, error) {
			return nil, expectedErr
		},
	}

	uc := NewListUseCase(repo)

	input := ListInput{All: true}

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

func TestListUseCase_Execute_PassesAllFlag(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		inputAll    bool
		expectedAll bool
	}{
		{
			name:        "passes All=false to repository",
			inputAll:    false,
			expectedAll: false,
		},
		{
			name:        "passes All=true to repository",
			inputAll:    true,
			expectedAll: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			repo := &listMockContainerRepository{}
			uc := NewListUseCase(repo)

			_, err := uc.Execute(context.Background(), ListInput{All: tt.inputAll})

			if err != nil {
				t.Fatalf("Execute() error = %v, want nil", err)
			}

			if repo.ListAll != tt.expectedAll {
				t.Errorf("repo.List() called with all = %v, want %v",
					repo.ListAll, tt.expectedAll)
			}
		})
	}
}
