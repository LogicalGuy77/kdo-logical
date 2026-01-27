//go:build integration

// Package integration provides integration tests for the kdo CLI commands.
// These tests verify end-to-end command execution through all CLEAN architecture layers.
package integration

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/actualyze-ai/kdo/internal/adapters/cli"
	"github.com/actualyze-ai/kdo/internal/adapters/config"
	dockeradapter "github.com/actualyze-ai/kdo/internal/adapters/docker"
	"github.com/actualyze-ai/kdo/internal/adapters/storage"
	"github.com/actualyze-ai/kdo/internal/entities"
	containeruc "github.com/actualyze-ai/kdo/internal/usecases/container"
	lessonuc "github.com/actualyze-ai/kdo/internal/usecases/lesson"
)

// TestStartHandlerIntegration tests the start command handler end-to-end.
// Validates: Requirements 5.1, 5.2 - CLI argument translation and result translation.
func TestStartHandlerIntegration(t *testing.T) {
	skipIfNotIntegration(t)

	ctx := context.Background()
	client, cleanup := setupDockerClient(t)
	defer cleanup()

	pullAlpineImage(ctx, t, client)

	tmp := t.TempDir()
	setupTestDirectories(t, tmp)

	result, err := executeStartHandler(ctx, t, client, tmp)
	if err != nil {
		t.Fatalf("start handler failed: %v", err)
	}

	defer cleanupContainer(ctx, t, client, result.ContainerID)

	verifyStartResult(ctx, t, client, result)
}

// executeStartHandler runs the start handler with test configuration.
func executeStartHandler(
	ctx context.Context,
	t *testing.T,
	client *dockeradapter.Client,
	tmp string,
) (*cli.StartResult, error) {
	t.Helper()

	containerRepo := dockeradapter.NewContainerAdapter(client.Client())
	configAdapter := config.NewViperAdapter()
	useCase := containeruc.NewStartUseCase(containerRepo, configAdapter)
	uiAdapter := &testStartUIAdapter{}
	handler := cli.NewStartHandler(useCase, uiAdapter)

	args := buildStartTestArgs(tmp)
	if err := handler.Handle(ctx, args); err != nil {
		return nil, err
	}

	return uiAdapter.result, nil
}

// buildStartTestArgs creates test arguments for the start handler.
func buildStartTestArgs(tmp string) cli.StartArgs {
	return cli.StartArgs{
		Name:     "kdo-integration-start-test",
		Image:    "alpine:latest",
		Mode:     entities.ContainerModeProd,
		Detached: true,
		WorkDir:  tmp,
		EnvVars:  map[string]string{"TEST_VAR": "test_value"},
		Mounts: []entities.MountMapping{
			{Source: tmp, Target: "/workspace", ReadOnly: false},
		},
		Ports: []entities.PortMapping{},
		UID:   os.Getuid(),
		GID:   os.Getgid(),
	}
}

// verifyStartResult validates the start handler result.
func verifyStartResult(ctx context.Context, t *testing.T, client *dockeradapter.Client, result *cli.StartResult) {
	t.Helper()

	if result == nil {
		t.Fatal("expected result from UI adapter")
	}

	if result.ContainerID == "" {
		t.Error("expected container ID in result")
	}

	if !result.IsNew {
		t.Error("expected IsNew to be true for new container")
	}

	verifyContainerCreated(ctx, t, client, result.ContainerID)
}

// TestStopHandlerIntegration tests the stop command handler end-to-end.
// Validates: Requirements 5.1, 5.2 - CLI argument translation and result translation.
func TestStopHandlerIntegration(t *testing.T) {
	skipIfNotIntegration(t)

	ctx := context.Background()
	client, cleanup := setupDockerClient(t)
	defer cleanup()

	pullAlpineImage(ctx, t, client)

	containerID := createAndStartTestContainer(ctx, t, client, "kdo-integration-stop-test")
	defer cleanupContainer(ctx, t, client, containerID)

	result, err := executeStopHandler(ctx, t, client, containerID)
	if err != nil {
		t.Fatalf("stop handler failed: %v", err)
	}

	verifyStopResult(ctx, t, client, result, containerID)
}

// executeStopHandler runs the stop handler with test configuration.
func executeStopHandler(
	ctx context.Context,
	t *testing.T,
	client *dockeradapter.Client,
	containerID string,
) (*cli.StopResult, error) {
	t.Helper()

	containerRepo := dockeradapter.NewContainerAdapter(client.Client())
	useCase := containeruc.NewStopUseCase(containerRepo)
	uiAdapter := &testStopUIAdapter{}
	handler := cli.NewStopHandler(useCase, uiAdapter)

	args := cli.StopArgs{ID: containerID, Timeout: 5, Force: false}
	if err := handler.Handle(ctx, args); err != nil {
		return nil, err
	}

	return uiAdapter.result, nil
}

// verifyStopResult validates the stop handler result.
func verifyStopResult(
	ctx context.Context,
	t *testing.T,
	client *dockeradapter.Client,
	result *cli.StopResult,
	containerID string,
) {
	t.Helper()

	if result == nil {
		t.Fatal("expected result from UI adapter")
	}

	if !result.Stopped {
		t.Error("expected Stopped to be true")
	}

	verifyContainerStopped(ctx, t, client, containerID)
}

// TestStatusHandlerIntegration tests the status command handler end-to-end.
// Validates: Requirements 5.1, 5.2 - CLI argument translation and result translation.
func TestStatusHandlerIntegration(t *testing.T) {
	skipIfNotIntegration(t)

	ctx := context.Background()
	client, cleanup := setupDockerClient(t)
	defer cleanup()

	pullAlpineImage(ctx, t, client)

	containerID := createAndStartTestContainer(ctx, t, client, "kdo-integration-status-test")
	defer cleanupContainer(ctx, t, client, containerID)

	result, err := executeStatusHandler(ctx, t, client)
	if err != nil {
		t.Fatalf("status handler failed: %v", err)
	}

	verifyStatusResult(t, result)
}

// executeStatusHandler runs the status handler with test configuration.
func executeStatusHandler(
	ctx context.Context,
	t *testing.T,
	client *dockeradapter.Client,
) (*cli.StatusResult, error) {
	t.Helper()

	containerRepo := dockeradapter.NewContainerAdapter(client.Client())
	useCase := containeruc.NewListUseCase(containerRepo)
	uiAdapter := &testStatusUIAdapter{}
	handler := cli.NewStatusHandler(useCase, uiAdapter)

	args := cli.StatusArgs{All: true}
	if err := handler.Handle(ctx, args); err != nil {
		return nil, err
	}

	return uiAdapter.result, nil
}

// verifyStatusResult validates the status handler result.
func verifyStatusResult(t *testing.T, result *cli.StatusResult) {
	t.Helper()

	if result == nil {
		t.Fatal("expected result from UI adapter")
	}

	found := findContainerInResult(result, "kdo-integration-status-test")
	if found == nil {
		t.Error("expected to find test container in status result")
	}

	if found != nil && !found.IsRunning {
		t.Error("expected container to be running")
	}
}

// TestLessonAddHandlerIntegration tests the lesson add handler end-to-end.
// Validates: Requirements 5.1, 5.2 - CLI argument translation and result translation.
func TestLessonAddHandlerIntegration(t *testing.T) {
	skipIfNotIntegration(t)

	tmp := t.TempDir()
	setupLessonTestDir(t, tmp)

	result, err := executeAddLessonHandler(t, tmp)
	if err != nil {
		t.Fatalf("add lesson handler failed: %v", err)
	}

	verifyAddLessonResult(t, tmp, result)
}

// executeAddLessonHandler runs the add lesson handler with test configuration.
func executeAddLessonHandler(t *testing.T, tmp string) (*cli.AddLessonResult, error) {
	t.Helper()

	lessonStorage := storage.NewFileLessonStorage(tmp)
	useCase := lessonuc.NewAddUseCase(lessonStorage)
	uiAdapter := &testLessonUIAdapter{}
	handler := cli.NewAddLessonHandler(useCase, uiAdapter)

	args := cli.AddLessonArgs{
		Title:     "Integration Test Lesson",
		Symptom:   "Test symptom for integration testing",
		RootCause: "Test root cause",
		Fix:       []string{"Step 1: Do this", "Step 2: Do that"},
		Files:     []string{"test.go"},
	}

	if err := handler.Handle(args); err != nil {
		return nil, err
	}

	return uiAdapter.addResult, nil
}

// verifyAddLessonResult validates the add lesson handler result.
func verifyAddLessonResult(t *testing.T, tmp string, result *cli.AddLessonResult) {
	t.Helper()

	if result == nil {
		t.Fatal("expected add result from UI adapter")
	}

	if result.Title != "Integration Test Lesson" {
		t.Errorf("expected title 'Integration Test Lesson', got %q", result.Title)
	}

	verifyLessonFileExists(t, tmp)
}

// TestLessonListHandlerIntegration tests the lesson list handler end-to-end.
// Validates: Requirements 5.1, 5.2 - CLI argument translation and result translation.
func TestLessonListHandlerIntegration(t *testing.T) {
	skipIfNotIntegration(t)

	tmp := t.TempDir()
	setupLessonTestDir(t, tmp)
	createTestLesson(t, tmp)

	result, err := executeListLessonsHandler(t, tmp)
	if err != nil {
		t.Fatalf("list lessons handler failed: %v", err)
	}

	verifyListLessonsResult(t, result)
}

// executeListLessonsHandler runs the list lessons handler with test configuration.
func executeListLessonsHandler(t *testing.T, tmp string) (*cli.ListLessonsResult, error) {
	t.Helper()

	lessonStorage := storage.NewFileLessonStorage(tmp)
	useCase := lessonuc.NewListUseCase(lessonStorage)
	uiAdapter := &testLessonUIAdapter{}
	handler := cli.NewListLessonsHandler(useCase, uiAdapter)

	args := cli.ListLessonsArgs{Query: ""}
	if err := handler.Handle(args); err != nil {
		return nil, err
	}

	return uiAdapter.listResult, nil
}

// verifyListLessonsResult validates the list lessons handler result.
func verifyListLessonsResult(t *testing.T, result *cli.ListLessonsResult) {
	t.Helper()

	if result == nil {
		t.Fatal("expected list result from UI adapter")
	}

	if len(result.Lessons) == 0 {
		t.Error("expected at least one lesson in list result")
	}
}

// --- Test UI Adapters ---

type testStartUIAdapter struct {
	result *cli.StartResult
	err    error
}

func (a *testStartUIAdapter) RenderStartSuccess(result cli.StartResult) error {
	a.result = &result
	return nil
}

func (a *testStartUIAdapter) RenderError(err error) error {
	a.err = err
	return err
}

type testStopUIAdapter struct {
	result *cli.StopResult
	err    error
}

func (a *testStopUIAdapter) RenderStopSuccess(result cli.StopResult) error {
	a.result = &result
	return nil
}

func (a *testStopUIAdapter) RenderError(err error) error {
	a.err = err
	return err
}

type testStatusUIAdapter struct {
	result *cli.StatusResult
	err    error
}

func (a *testStatusUIAdapter) RenderStatusSuccess(result cli.StatusResult) error {
	a.result = &result
	return nil
}

func (a *testStatusUIAdapter) RenderError(err error) error {
	a.err = err
	return err
}

type testLessonUIAdapter struct {
	addResult     *cli.AddLessonResult
	listResult    *cli.ListLessonsResult
	removeResult  *cli.RemoveLessonResult
	promoteResult *cli.PromoteIssueResult
	statsResult   *cli.StatsResult
	err           error
}

func (a *testLessonUIAdapter) RenderAddLessonSuccess(result cli.AddLessonResult) error {
	a.addResult = &result
	return nil
}

func (a *testLessonUIAdapter) RenderListLessonsSuccess(result cli.ListLessonsResult) error {
	a.listResult = &result
	return nil
}

func (a *testLessonUIAdapter) RenderRemoveLessonSuccess(result cli.RemoveLessonResult) error {
	a.removeResult = &result
	return nil
}

func (a *testLessonUIAdapter) RenderRemoveIssueSuccess(_ cli.RemoveIssueResult) error {
	return nil
}

func (a *testLessonUIAdapter) RenderPromoteIssueSuccess(result cli.PromoteIssueResult) error {
	a.promoteResult = &result
	return nil
}

func (a *testLessonUIAdapter) RenderStatsSuccess(result cli.StatsResult) error {
	a.statsResult = &result
	return nil
}

func (a *testLessonUIAdapter) RenderError(err error) error {
	a.err = err
	return err
}

// --- Helper Functions ---

func skipIfNotIntegration(t *testing.T) {
	t.Helper()
	if os.Getenv("KDO_INTEGRATION") == "" {
		t.Skip("KDO_INTEGRATION not set")
	}
}

func setupDockerClient(t *testing.T) (client *dockeradapter.Client, cleanup func()) {
	t.Helper()
	client, err := dockeradapter.NewCompatClient()
	if err != nil {
		t.Fatalf("failed to create docker client: %v", err)
	}
	return client, func() { _ = client.Close() }
}

func pullAlpineImage(ctx context.Context, t *testing.T, client *dockeradapter.Client) {
	t.Helper()
	if err := client.PullImage(ctx, "alpine:latest", nil); err != nil {
		t.Fatalf("failed to pull alpine: %v", err)
	}
}

func setupTestDirectories(t *testing.T, tmp string) {
	t.Helper()
	dirs := []string{"workspace", "home/.kdo"}
	for _, dir := range dirs {
		if err := os.MkdirAll(filepath.Join(tmp, dir), 0o755); err != nil {
			t.Fatalf("failed to create directory %s: %v", dir, err)
		}
	}
}

func createAndStartTestContainer(
	ctx context.Context,
	t *testing.T,
	client *dockeradapter.Client,
	name string,
) string {
	t.Helper()

	cfg := dockeradapter.ContainerConfig{
		Name:        name,
		Image:       "alpine:latest",
		Cmd:         []string{"sleep", "60"},
		DevMode:     false,
		Interactive: false,
	}

	id, err := client.CreateContainer(ctx, cfg)
	if err != nil {
		t.Fatalf("failed to create container: %v", err)
	}

	if err := client.StartContainer(ctx, id); err != nil {
		_ = client.RemoveContainer(ctx, id, true)
		t.Fatalf("failed to start container: %v", err)
	}

	return id
}

func cleanupContainer(ctx context.Context, t *testing.T, client *dockeradapter.Client, id string) {
	t.Helper()
	_ = client.StopContainer(ctx, id, 1)
	_ = client.RemoveContainer(ctx, id, true)
}

func verifyContainerCreated(ctx context.Context, t *testing.T, client *dockeradapter.Client, id string) {
	t.Helper()
	inspect, err := client.InspectContainer(ctx, id)
	if err != nil {
		t.Fatalf("failed to inspect container: %v", err)
	}
	if inspect.ID == "" {
		t.Error("expected container to exist")
	}
}

func verifyContainerStopped(ctx context.Context, t *testing.T, client *dockeradapter.Client, id string) {
	t.Helper()
	time.Sleep(500 * time.Millisecond)
	inspect, err := client.InspectContainer(ctx, id)
	if err != nil {
		t.Fatalf("failed to inspect container: %v", err)
	}
	if inspect.State != nil && inspect.State.Running {
		t.Error("expected container to be stopped")
	}
}

func findContainerInResult(result *cli.StatusResult, name string) *cli.ContainerInfo {
	for i := range result.Containers {
		if result.Containers[i].Name == name {
			return &result.Containers[i]
		}
	}
	return nil
}

func setupLessonTestDir(t *testing.T, tmp string) {
	t.Helper()
	kdoDir := filepath.Join(tmp, ".kdo")
	if err := os.MkdirAll(kdoDir, 0o755); err != nil {
		t.Fatalf("failed to create .kdo directory: %v", err)
	}
}

func createTestLesson(t *testing.T, tmp string) {
	t.Helper()
	lessonStorage := storage.NewFileLessonStorage(tmp)
	lesson := entities.Lesson{
		Title:     "Test Lesson",
		Symptom:   "Test symptom",
		RootCause: "Test root cause",
		Fix:       []string{"Fix step 1"},
		Files:     []string{"test.go"},
	}
	if err := lessonStorage.Add(lesson); err != nil {
		t.Fatalf("failed to create test lesson: %v", err)
	}
}

func verifyLessonFileExists(t *testing.T, tmp string) {
	t.Helper()
	lessonFile := filepath.Join(tmp, ".kdo", "lessons-learned.md")
	if _, err := os.Stat(lessonFile); os.IsNotExist(err) {
		t.Error("expected lessons-learned.md file to exist")
	}
}
