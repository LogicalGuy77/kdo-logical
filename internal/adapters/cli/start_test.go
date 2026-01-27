package cli

import (
	"context"
	"errors"
	"testing"

	"github.com/actualyze-ai/kdo/internal/entities"
	"github.com/actualyze-ai/kdo/internal/usecases/container"
	"github.com/actualyze-ai/kdo/internal/usecases/ports"
)

// mockContainerRepository implements ports.ContainerRepository for testing.
type mockContainerRepository struct {
	getRunningResult *entities.Container
	getRunningErr    error
	createResult     string
	createErr        error
	startErr         error
	getResult        *entities.Container
	getErr           error

	createCalled bool
	startCalled  bool
}

func (m *mockContainerRepository) Create(_ context.Context, _ ports.CreateContainerInput) (string, error) {
	m.createCalled = true
	return m.createResult, m.createErr
}

func (m *mockContainerRepository) Start(_ context.Context, _ string) error {
	m.startCalled = true
	return m.startErr
}

func (m *mockContainerRepository) Stop(_ context.Context, _ string, _ int) error {
	return nil
}

func (m *mockContainerRepository) Remove(_ context.Context, _ string, _ bool) error {
	return nil
}

func (m *mockContainerRepository) Get(_ context.Context, _ string) (*entities.Container, error) {
	return m.getResult, m.getErr
}

func (m *mockContainerRepository) List(_ context.Context, _ bool) ([]entities.Container, error) {
	return nil, nil
}

func (m *mockContainerRepository) GetRunning(_ context.Context) (*entities.Container, error) {
	return m.getRunningResult, m.getRunningErr
}

// mockConfigProvider implements ports.ConfigProvider for testing.
type mockConfigProvider struct{}

func (m *mockConfigProvider) GetString(_ string) string { return "" }
func (m *mockConfigProvider) GetInt(_ string) int       { return 0 }
func (m *mockConfigProvider) GetBool(_ string) bool     { return false }
func (m *mockConfigProvider) IsSet(_ string) bool       { return false }

// mockUIAdapter implements UIAdapter for testing.
type mockUIAdapter struct {
	renderSuccessCalled bool
	renderErrorCalled   bool
	lastResult          StartResult
	lastError           error
	renderSuccessErr    error
	renderErrorErr      error
}

func (m *mockUIAdapter) RenderStartSuccess(result StartResult) error {
	m.renderSuccessCalled = true
	m.lastResult = result
	return m.renderSuccessErr
}

func (m *mockUIAdapter) RenderError(err error) error {
	m.renderErrorCalled = true
	m.lastError = err
	return m.renderErrorErr
}

// Test helpers for creating common test objects.

func newTestContainer(id, name string, state entities.ContainerState) *entities.Container {
	return &entities.Container{
		ID:    id,
		Name:  name,
		Image: "ghcr.io/actualyze-ai/kdo:latest",
		State: state,
		Mode:  entities.ContainerModeProd,
	}
}

func newTestHandler(repo *mockContainerRepository) *StartHandler {
	config := &mockConfigProvider{}
	uc := container.NewStartUseCase(repo, config)
	ui := &mockUIAdapter{}
	return NewStartHandler(uc, ui)
}

func newTestArgs(name, image string) StartArgs {
	return StartArgs{
		Name:  name,
		Image: image,
		Mode:  entities.ContainerModeProd,
	}
}

func assertNoError(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func assertSuccessResult(t *testing.T, ui *mockUIAdapter, id, name string, isNew, isRunning bool) {
	t.Helper()
	if !ui.renderSuccessCalled {
		t.Error("expected RenderStartSuccess to be called")
	}
	if ui.lastResult.ContainerID != id {
		t.Errorf("expected container ID %q, got %q", id, ui.lastResult.ContainerID)
	}
	if ui.lastResult.ContainerName != name {
		t.Errorf("expected container name %q, got %q", name, ui.lastResult.ContainerName)
	}
	if ui.lastResult.IsNew != isNew {
		t.Errorf("expected IsNew %v, got %v", isNew, ui.lastResult.IsNew)
	}
	if ui.lastResult.IsRunning != isRunning {
		t.Errorf("expected IsRunning %v, got %v", isRunning, ui.lastResult.IsRunning)
	}
}

func TestNewStartHandler(t *testing.T) {
	t.Parallel()

	repo := &mockContainerRepository{}
	config := &mockConfigProvider{}
	uc := container.NewStartUseCase(repo, config)
	ui := &mockUIAdapter{}

	handler := NewStartHandler(uc, ui)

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

func TestStartHandler_Handle_Success_NewContainer(t *testing.T) {
	t.Parallel()

	repo := &mockContainerRepository{
		getRunningResult: nil,
		createResult:     "container-123",
		getResult:        newTestContainer("container-123", "kdo", entities.ContainerStateRunning),
	}
	handler := newTestHandler(repo)
	args := newTestArgs("kdo", "ghcr.io/actualyze-ai/kdo:latest")

	err := handler.Handle(context.Background(), args)

	assertNoError(t, err)
	assertSuccessResult(t, handler.ui.(*mockUIAdapter), "container-123", "kdo", true, true)
}

func TestStartHandler_Handle_Success_ExistingContainer(t *testing.T) {
	t.Parallel()

	existingContainer := newTestContainer("existing-456", "kdo", entities.ContainerStateRunning)
	repo := &mockContainerRepository{getRunningResult: existingContainer}
	handler := newTestHandler(repo)
	args := newTestArgs("kdo", "ghcr.io/actualyze-ai/kdo:latest")

	err := handler.Handle(context.Background(), args)

	assertNoError(t, err)
	assertSuccessResult(t, handler.ui.(*mockUIAdapter), "existing-456", "kdo", false, true)
}

func TestStartHandler_Handle_Error(t *testing.T) {
	t.Parallel()

	expectedErr := errors.New("docker daemon not running")
	repo := &mockContainerRepository{getRunningErr: expectedErr}
	handler := newTestHandler(repo)
	args := newTestArgs("kdo", "ghcr.io/actualyze-ai/kdo:latest")

	err := handler.Handle(context.Background(), args)

	assertNoError(t, err)
	ui := handler.ui.(*mockUIAdapter)
	if !ui.renderErrorCalled {
		t.Error("expected RenderError to be called")
	}
}

func TestStartHandler_mapArgsToInput(t *testing.T) {
	t.Parallel()

	handler := &StartHandler{}
	args := StartArgs{
		Name:     "test-container",
		Image:    "test-image:v1",
		Mode:     entities.ContainerModeDev,
		Detached: true,
		WorkDir:  "/test/workspace",
		EnvVars:  map[string]string{"KEY": "value"},
		Mounts:   []entities.MountMapping{{Source: "/host", Target: "/container", ReadOnly: true}},
		Ports:    []entities.PortMapping{{HostPort: "8080", ContainerPort: "80", Protocol: "tcp"}},
		User:     "testuser",
		UID:      1000,
		GID:      1000,
	}

	input := handler.mapArgsToInput(args)

	assertInputField(t, "Name", args.Name, input.Name)
	assertInputField(t, "Image", args.Image, input.Image)
	assertInputField(t, "WorkDir", args.WorkDir, input.WorkDir)
	assertInputField(t, "User", args.User, input.User)
	if input.Mode != args.Mode {
		t.Errorf("expected Mode %q, got %q", args.Mode, input.Mode)
	}
	if input.Detached != args.Detached {
		t.Errorf("expected Detached %v, got %v", args.Detached, input.Detached)
	}
	if input.UID != args.UID || input.GID != args.GID {
		t.Errorf("expected UID/GID %d/%d, got %d/%d", args.UID, args.GID, input.UID, input.GID)
	}
}

func assertInputField(t *testing.T, name, expected, actual string) {
	t.Helper()
	if expected != actual {
		t.Errorf("expected %s %q, got %q", name, expected, actual)
	}
}

func TestStartHandler_mapOutputToResult(t *testing.T) {
	t.Parallel()

	handler := &StartHandler{}

	tests := []struct {
		name     string
		output   *container.StartOutput
		expected StartResult
	}{
		{
			name:     "new container running",
			output:   newStartOutput("abc123", "kdo", true, entities.ContainerStateRunning),
			expected: StartResult{ContainerID: "abc123", ContainerName: "kdo", IsNew: true, IsRunning: true},
		},
		{
			name:     "existing container",
			output:   newStartOutput("def456", "kdo-dev", false, entities.ContainerStateRunning),
			expected: StartResult{ContainerID: "def456", ContainerName: "kdo-dev", IsNew: false, IsRunning: true},
		},
		{
			name:     "nil container",
			output:   &container.StartOutput{ContainerID: "ghi789", IsNew: true, Container: nil},
			expected: StartResult{ContainerID: "ghi789", ContainerName: "", IsNew: true, IsRunning: false},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			result := handler.mapOutputToResult(tt.output)
			assertResultEquals(t, tt.expected, result)
		})
	}
}

func newStartOutput(id, name string, isNew bool, state entities.ContainerState) *container.StartOutput {
	return &container.StartOutput{
		ContainerID: id,
		IsNew:       isNew,
		Container:   &entities.Container{ID: id, Name: name, State: state},
	}
}

func assertResultEquals(t *testing.T, expected, actual StartResult) {
	t.Helper()
	if actual.ContainerID != expected.ContainerID {
		t.Errorf("expected ContainerID %q, got %q", expected.ContainerID, actual.ContainerID)
	}
	if actual.ContainerName != expected.ContainerName {
		t.Errorf("expected ContainerName %q, got %q", expected.ContainerName, actual.ContainerName)
	}
	if actual.IsNew != expected.IsNew {
		t.Errorf("expected IsNew %v, got %v", expected.IsNew, actual.IsNew)
	}
	if actual.IsRunning != expected.IsRunning {
		t.Errorf("expected IsRunning %v, got %v", expected.IsRunning, actual.IsRunning)
	}
}
