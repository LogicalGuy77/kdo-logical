package cli

import (
	"context"
	"errors"
	"testing"

	"github.com/actualyze-ai/kdo/internal/entities"
	"github.com/actualyze-ai/kdo/internal/usecases/container"
	"github.com/actualyze-ai/kdo/internal/usecases/ports"
)

// mockStatusContainerRepository implements ports.ContainerRepository for status testing.
type mockStatusContainerRepository struct {
	listResult []entities.Container
	listErr    error
	listCalled bool
	listAll    bool
}

func (m *mockStatusContainerRepository) Create(_ context.Context, _ ports.CreateContainerInput) (string, error) {
	return "", nil
}

func (m *mockStatusContainerRepository) Start(_ context.Context, _ string) error {
	return nil
}

func (m *mockStatusContainerRepository) Stop(_ context.Context, _ string, _ int) error {
	return nil
}

func (m *mockStatusContainerRepository) Remove(_ context.Context, _ string, _ bool) error {
	return nil
}

func (m *mockStatusContainerRepository) Get(_ context.Context, _ string) (*entities.Container, error) {
	return nil, nil
}

func (m *mockStatusContainerRepository) List(_ context.Context, all bool) ([]entities.Container, error) {
	m.listCalled = true
	m.listAll = all
	return m.listResult, m.listErr
}

func (m *mockStatusContainerRepository) GetRunning(_ context.Context) (*entities.Container, error) {
	return nil, nil
}

// mockStatusUIAdapter implements StatusUIAdapter for testing.
type mockStatusUIAdapter struct {
	renderSuccessCalled bool
	renderErrorCalled   bool
	lastResult          StatusResult
	lastError           error
	renderSuccessErr    error
	renderErrorErr      error
}

func (m *mockStatusUIAdapter) RenderStatusSuccess(result StatusResult) error {
	m.renderSuccessCalled = true
	m.lastResult = result
	return m.renderSuccessErr
}

func (m *mockStatusUIAdapter) RenderError(err error) error {
	m.renderErrorCalled = true
	m.lastError = err
	return m.renderErrorErr
}

// Test helpers for creating common test objects.

func newStatusTestContainer(id, name string, state entities.ContainerState, mode entities.ContainerMode) entities.Container {
	return entities.Container{
		ID:    id,
		Name:  name,
		Image: "ghcr.io/actualyze-ai/kdo:latest",
		State: state,
		Mode:  mode,
	}
}

func newStatusTestHandler(repo *mockStatusContainerRepository) (*StatusHandler, *mockStatusUIAdapter) {
	uc := container.NewListUseCase(repo)
	ui := &mockStatusUIAdapter{}
	return NewStatusHandler(uc, ui), ui
}

func TestNewStatusHandler(t *testing.T) {
	t.Parallel()

	repo := &mockStatusContainerRepository{}
	uc := container.NewListUseCase(repo)
	ui := &mockStatusUIAdapter{}

	handler := NewStatusHandler(uc, ui)

	if handler == nil {
		t.Fatal("expected handler to be created")
	}
	if handler.useCase != uc {
		t.Error("expected use case to be set")
	}
	if handler.ui != ui {
		t.Error("expected UI adapter to be set")
	}
}

func TestStatusHandler_Handle_Success_NoContainers(t *testing.T) {
	t.Parallel()

	repo := &mockStatusContainerRepository{listResult: []entities.Container{}}
	handler, ui := newStatusTestHandler(repo)
	args := StatusArgs{All: false}

	err := handler.Handle(context.Background(), args)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !ui.renderSuccessCalled {
		t.Error("expected RenderStatusSuccess to be called")
	}
	if len(ui.lastResult.Containers) != 0 {
		t.Errorf("expected 0 containers, got %d", len(ui.lastResult.Containers))
	}
}

func TestStatusHandler_Handle_Success_SingleContainer(t *testing.T) {
	t.Parallel()

	containers := []entities.Container{
		newStatusTestContainer("container-123", "kdo", entities.ContainerStateRunning, entities.ContainerModeProd),
	}
	repo := &mockStatusContainerRepository{listResult: containers}
	handler, ui := newStatusTestHandler(repo)
	args := StatusArgs{All: false}

	err := handler.Handle(context.Background(), args)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !ui.renderSuccessCalled {
		t.Error("expected RenderStatusSuccess to be called")
	}
	if len(ui.lastResult.Containers) != 1 {
		t.Fatalf("expected 1 container, got %d", len(ui.lastResult.Containers))
	}
	assertContainerInfo(t, ui.lastResult.Containers[0], "container-123", "kdo", "running", "prod", true)
}

func TestStatusHandler_Handle_Success_MultipleContainers(t *testing.T) {
	t.Parallel()

	containers := []entities.Container{
		newStatusTestContainer("container-1", "kdo", entities.ContainerStateRunning, entities.ContainerModeProd),
		newStatusTestContainer("container-2", "kdo-dev", entities.ContainerStateStopped, entities.ContainerModeDev),
	}
	repo := &mockStatusContainerRepository{listResult: containers}
	handler, ui := newStatusTestHandler(repo)
	args := StatusArgs{All: true}

	err := handler.Handle(context.Background(), args)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !repo.listAll {
		t.Error("expected List to be called with all=true")
	}
	if len(ui.lastResult.Containers) != 2 {
		t.Fatalf("expected 2 containers, got %d", len(ui.lastResult.Containers))
	}
	assertContainerInfo(t, ui.lastResult.Containers[0], "container-1", "kdo", "running", "prod", true)
	assertContainerInfo(t, ui.lastResult.Containers[1], "container-2", "kdo-dev", "stopped", "dev", false)
}

func TestStatusHandler_Handle_Error(t *testing.T) {
	t.Parallel()

	expectedErr := errors.New("docker daemon not running")
	repo := &mockStatusContainerRepository{listErr: expectedErr}
	handler, ui := newStatusTestHandler(repo)
	args := StatusArgs{All: false}

	err := handler.Handle(context.Background(), args)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !ui.renderErrorCalled {
		t.Error("expected RenderError to be called")
	}
}

func TestStatusHandler_mapArgsToInput(t *testing.T) {
	t.Parallel()

	handler := &StatusHandler{}

	tests := []struct {
		name     string
		args     StatusArgs
		expected container.ListInput
	}{
		{
			name:     "all false",
			args:     StatusArgs{All: false},
			expected: container.ListInput{All: false},
		},
		{
			name:     "all true",
			args:     StatusArgs{All: true},
			expected: container.ListInput{All: true},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			input := handler.mapArgsToInput(tt.args)
			if input.All != tt.expected.All {
				t.Errorf("expected All %v, got %v", tt.expected.All, input.All)
			}
		})
	}
}

func TestStatusHandler_mapOutputToResult_EmptyList(t *testing.T) {
	t.Parallel()

	handler := &StatusHandler{}
	output := &container.ListOutput{Containers: []entities.Container{}}

	result := handler.mapOutputToResult(output)

	if len(result.Containers) != 0 {
		t.Fatalf("expected 0 containers, got %d", len(result.Containers))
	}
}

func TestStatusHandler_mapOutputToResult_SingleContainer(t *testing.T) {
	t.Parallel()

	handler := &StatusHandler{}
	testImage := "ghcr.io/actualyze-ai/kdo:latest"
	output := &container.ListOutput{
		Containers: []entities.Container{
			newStatusTestContainer("abc123", "kdo", entities.ContainerStateRunning, entities.ContainerModeProd),
		},
	}
	expected := ContainerInfo{ID: "abc123", Name: "kdo", Image: testImage, State: "running", Mode: "prod", IsRunning: true}

	result := handler.mapOutputToResult(output)

	if len(result.Containers) != 1 {
		t.Fatalf("expected 1 container, got %d", len(result.Containers))
	}
	assertContainerInfoEquals(t, expected, result.Containers[0])
}

func TestStatusHandler_mapOutputToResult_MultipleContainers(t *testing.T) {
	t.Parallel()

	handler := &StatusHandler{}
	testImage := "ghcr.io/actualyze-ai/kdo:latest"
	output := &container.ListOutput{
		Containers: []entities.Container{
			newStatusTestContainer("abc123", "kdo", entities.ContainerStateRunning, entities.ContainerModeProd),
			newStatusTestContainer("def456", "kdo-dev", entities.ContainerStateStopped, entities.ContainerModeDev),
		},
	}
	expectedFirst := ContainerInfo{ID: "abc123", Name: "kdo", Image: testImage, State: "running", Mode: "prod", IsRunning: true}
	expectedSecond := ContainerInfo{ID: "def456", Name: "kdo-dev", Image: testImage, State: "stopped", Mode: "dev", IsRunning: false}

	result := handler.mapOutputToResult(output)

	if len(result.Containers) != 2 {
		t.Fatalf("expected 2 containers, got %d", len(result.Containers))
	}
	assertContainerInfoEquals(t, expectedFirst, result.Containers[0])
	assertContainerInfoEquals(t, expectedSecond, result.Containers[1])
}

func TestStatusHandler_mapContainerToInfo(t *testing.T) {
	t.Parallel()

	handler := &StatusHandler{}

	tests := []struct {
		name      string
		container entities.Container
		expected  ContainerInfo
	}{
		{
			name:      "running prod container",
			container: newStatusTestContainer("abc123", "kdo", entities.ContainerStateRunning, entities.ContainerModeProd),
			expected:  ContainerInfo{ID: "abc123", Name: "kdo", Image: "ghcr.io/actualyze-ai/kdo:latest", State: "running", Mode: "prod", IsRunning: true},
		},
		{
			name:      "stopped dev container",
			container: newStatusTestContainer("def456", "kdo-dev", entities.ContainerStateStopped, entities.ContainerModeDev),
			expected:  ContainerInfo{ID: "def456", Name: "kdo-dev", Image: "ghcr.io/actualyze-ai/kdo:latest", State: "stopped", Mode: "dev", IsRunning: false},
		},
		{
			name:      "exited container",
			container: newStatusTestContainer("ghi789", "kdo-old", entities.ContainerStateExited, entities.ContainerModeProd),
			expected:  ContainerInfo{ID: "ghi789", Name: "kdo-old", Image: "ghcr.io/actualyze-ai/kdo:latest", State: "exited", Mode: "prod", IsRunning: false},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			info := handler.mapContainerToInfo(&tt.container)
			assertContainerInfoEquals(t, tt.expected, info)
		})
	}
}

func assertContainerInfo(t *testing.T, info ContainerInfo, id, name, state, mode string, isRunning bool) {
	t.Helper()
	if info.ID != id {
		t.Errorf("expected ID %q, got %q", id, info.ID)
	}
	if info.Name != name {
		t.Errorf("expected Name %q, got %q", name, info.Name)
	}
	if info.State != state {
		t.Errorf("expected State %q, got %q", state, info.State)
	}
	if info.Mode != mode {
		t.Errorf("expected Mode %q, got %q", mode, info.Mode)
	}
	if info.IsRunning != isRunning {
		t.Errorf("expected IsRunning %v, got %v", isRunning, info.IsRunning)
	}
}

func assertContainerInfoEquals(t *testing.T, expected, actual ContainerInfo) {
	t.Helper()
	if actual.ID != expected.ID {
		t.Errorf("expected ID %q, got %q", expected.ID, actual.ID)
	}
	if actual.Name != expected.Name {
		t.Errorf("expected Name %q, got %q", expected.Name, actual.Name)
	}
	if actual.Image != expected.Image {
		t.Errorf("expected Image %q, got %q", expected.Image, actual.Image)
	}
	if actual.State != expected.State {
		t.Errorf("expected State %q, got %q", expected.State, actual.State)
	}
	if actual.Mode != expected.Mode {
		t.Errorf("expected Mode %q, got %q", expected.Mode, actual.Mode)
	}
	if actual.IsRunning != expected.IsRunning {
		t.Errorf("expected IsRunning %v, got %v", expected.IsRunning, actual.IsRunning)
	}
}
