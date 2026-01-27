package cli

import (
	"context"
	"errors"
	"testing"

	"github.com/actualyze-ai/kdo/internal/entities"
	"github.com/actualyze-ai/kdo/internal/usecases/container"
	"github.com/actualyze-ai/kdo/internal/usecases/ports"
)

// mockStopContainerRepository implements ports.ContainerRepository for stop testing.
type mockStopContainerRepository struct {
	getResult *entities.Container
	getErr    error
	stopErr   error

	stopCalled  bool
	stopID      string
	stopTimeout int
}

func (m *mockStopContainerRepository) Create(_ context.Context, _ ports.CreateContainerInput) (string, error) {
	return "", nil
}

func (m *mockStopContainerRepository) Start(_ context.Context, _ string) error {
	return nil
}

func (m *mockStopContainerRepository) Stop(_ context.Context, id string, timeout int) error {
	m.stopCalled = true
	m.stopID = id
	m.stopTimeout = timeout
	return m.stopErr
}

func (m *mockStopContainerRepository) Remove(_ context.Context, _ string, _ bool) error {
	return nil
}

func (m *mockStopContainerRepository) Get(_ context.Context, _ string) (*entities.Container, error) {
	return m.getResult, m.getErr
}

func (m *mockStopContainerRepository) List(_ context.Context, _ bool) ([]entities.Container, error) {
	return nil, nil
}

func (m *mockStopContainerRepository) GetRunning(_ context.Context) (*entities.Container, error) {
	return nil, nil
}

// mockStopUIAdapter implements StopUIAdapter for testing.
type mockStopUIAdapter struct {
	renderSuccessCalled bool
	renderErrorCalled   bool
	lastResult          StopResult
	lastError           error
	renderSuccessErr    error
	renderErrorErr      error
}

func (m *mockStopUIAdapter) RenderStopSuccess(result StopResult) error {
	m.renderSuccessCalled = true
	m.lastResult = result
	return m.renderSuccessErr
}

func (m *mockStopUIAdapter) RenderError(err error) error {
	m.renderErrorCalled = true
	m.lastError = err
	return m.renderErrorErr
}

// Test helpers for creating common test objects.

func newStopTestContainer(id, name string, state entities.ContainerState) *entities.Container {
	return &entities.Container{
		ID:    id,
		Name:  name,
		Image: "ghcr.io/actualyze-ai/kdo:latest",
		State: state,
		Mode:  entities.ContainerModeProd,
	}
}

func newStopTestHandler(repo *mockStopContainerRepository) (*StopHandler, *mockStopUIAdapter) {
	uc := container.NewStopUseCase(repo)
	ui := &mockStopUIAdapter{}
	return NewStopHandler(uc, ui), ui
}

func newStopTestArgs(id string, timeout int, force bool) StopArgs {
	return StopArgs{
		ID:      id,
		Timeout: timeout,
		Force:   force,
	}
}

func TestNewStopHandler(t *testing.T) {
	t.Parallel()

	repo := &mockStopContainerRepository{}
	uc := container.NewStopUseCase(repo)
	ui := &mockStopUIAdapter{}

	handler := NewStopHandler(uc, ui)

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

func TestStopHandler_Handle_Success(t *testing.T) {
	t.Parallel()

	stoppedContainer := newStopTestContainer("container-123", "kdo", entities.ContainerStateStopped)
	repo := &mockStopContainerRepository{getResult: stoppedContainer}
	handler, ui := newStopTestHandler(repo)
	args := newStopTestArgs("container-123", 10, false)

	err := handler.Handle(context.Background(), args)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !ui.renderSuccessCalled {
		t.Error("expected RenderStopSuccess to be called")
	}
	if ui.lastResult.ContainerID != "container-123" {
		t.Errorf("expected container ID %q, got %q", "container-123", ui.lastResult.ContainerID)
	}
	if ui.lastResult.ContainerName != "kdo" {
		t.Errorf("expected container name %q, got %q", "kdo", ui.lastResult.ContainerName)
	}
	if !ui.lastResult.Stopped {
		t.Error("expected Stopped to be true")
	}
}

func TestStopHandler_Handle_ForceStop(t *testing.T) {
	t.Parallel()

	stoppedContainer := newStopTestContainer("container-456", "kdo-dev", entities.ContainerStateStopped)
	repo := &mockStopContainerRepository{getResult: stoppedContainer}
	handler, ui := newStopTestHandler(repo)
	args := newStopTestArgs("container-456", 30, true)

	err := handler.Handle(context.Background(), args)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !ui.renderSuccessCalled {
		t.Error("expected RenderStopSuccess to be called")
	}
	if !repo.stopCalled {
		t.Error("expected Stop to be called on repository")
	}
	// Force stop should use timeout 0
	if repo.stopTimeout != 0 {
		t.Errorf("expected timeout 0 for force stop, got %d", repo.stopTimeout)
	}
}

func TestStopHandler_Handle_ContainerNotFound(t *testing.T) {
	t.Parallel()

	repo := &mockStopContainerRepository{getResult: nil}
	handler, ui := newStopTestHandler(repo)
	args := newStopTestArgs("nonexistent-container", 10, false)

	err := handler.Handle(context.Background(), args)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !ui.renderErrorCalled {
		t.Error("expected RenderError to be called")
	}
}

func TestStopHandler_Handle_StopError(t *testing.T) {
	t.Parallel()

	existingContainer := newStopTestContainer("container-789", "kdo", entities.ContainerStateRunning)
	expectedErr := errors.New("docker daemon not responding")
	repo := &mockStopContainerRepository{
		getResult: existingContainer,
		stopErr:   expectedErr,
	}
	handler, ui := newStopTestHandler(repo)
	args := newStopTestArgs("container-789", 10, false)

	err := handler.Handle(context.Background(), args)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !ui.renderErrorCalled {
		t.Error("expected RenderError to be called")
	}
}

func TestStopHandler_Handle_EmptyID(t *testing.T) {
	t.Parallel()

	repo := &mockStopContainerRepository{}
	handler, ui := newStopTestHandler(repo)
	args := newStopTestArgs("", 10, false)

	err := handler.Handle(context.Background(), args)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !ui.renderErrorCalled {
		t.Error("expected RenderError to be called for empty ID")
	}
}

func TestStopHandler_mapArgsToInput(t *testing.T) {
	t.Parallel()

	handler := &StopHandler{}
	args := StopArgs{
		ID:      "test-container-id",
		Timeout: 30,
		Force:   true,
	}

	input := handler.mapArgsToInput(args)

	if input.ID != args.ID {
		t.Errorf("expected ID %q, got %q", args.ID, input.ID)
	}
	if input.Timeout != args.Timeout {
		t.Errorf("expected Timeout %d, got %d", args.Timeout, input.Timeout)
	}
	if input.Force != args.Force {
		t.Errorf("expected Force %v, got %v", args.Force, input.Force)
	}
}

func TestStopHandler_mapOutputToResult_WithContainer(t *testing.T) {
	t.Parallel()

	handler := &StopHandler{}
	output := &container.StopOutput{
		Stopped:   true,
		Container: newStopTestContainer("abc123", "kdo", entities.ContainerStateStopped),
	}
	expected := StopResult{ContainerID: "abc123", ContainerName: "kdo", Stopped: true}

	result := handler.mapOutputToResult(output)

	assertStopResultEquals(t, expected, result)
}

func TestStopHandler_mapOutputToResult_NilContainer(t *testing.T) {
	t.Parallel()

	handler := &StopHandler{}
	output := &container.StopOutput{Stopped: true, Container: nil}
	expected := StopResult{ContainerID: "", ContainerName: "", Stopped: true}

	result := handler.mapOutputToResult(output)

	assertStopResultEquals(t, expected, result)
}

func assertStopResultEquals(t *testing.T, expected, actual StopResult) {
	t.Helper()
	if actual.ContainerID != expected.ContainerID {
		t.Errorf("expected ContainerID %q, got %q", expected.ContainerID, actual.ContainerID)
	}
	if actual.ContainerName != expected.ContainerName {
		t.Errorf("expected ContainerName %q, got %q", expected.ContainerName, actual.ContainerName)
	}
	if actual.Stopped != expected.Stopped {
		t.Errorf("expected Stopped %v, got %v", expected.Stopped, actual.Stopped)
	}
}
