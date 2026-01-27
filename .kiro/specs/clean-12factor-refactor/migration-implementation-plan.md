# Implementation Plan: Complete Migration (Task 17.1)

## Executive Summary

Task 17.1 is blocked because the deprecated packages (`internal/memory/`, `internal/docker/`, `internal/config/`) are still actively used by 30+ files. This plan breaks down the migration into manageable subtasks that can be completed incrementally while maintaining a working codebase.

## Current State Analysis

### Package Dependencies

| Deprecated Package | New Package | Files Using Old | Missing Functionality |
|-------------------|-------------|-----------------|----------------------|
| `internal/docker/` | `internal/adapters/docker/` | 22+ files | Image ops, Exec, Logs, Attach, Stats |
| `internal/config/` | `internal/adapters/config/` | 4 files | File mgmt, Validation, Utilities |
| `internal/memory/` | `internal/adapters/storage/` + `internal/entities/` | 3 files | Detector use case |

## Implementation Phases

---

## Phase 1: Complete Docker Adapter (Task 17.1a)

**Goal**: Add all missing Docker functionality to `internal/adapters/docker/`

### 1.1 Add Image Operations to Docker Adapter

**File**: `internal/adapters/docker/image.go` (new)

Add the following methods to support image management:

```go
type ImageAdapter struct {
    client *client.Client
}

func NewImageAdapter(cli *client.Client) *ImageAdapter

// Methods to implement:
func (a *ImageAdapter) Exists(ctx context.Context, imageName string) (bool, error)
func (a *ImageAdapter) Pull(ctx context.Context, imageName string, progressFn func(PullProgress)) error
func (a *ImageAdapter) GetInfo(ctx context.Context, imageName string) (*ImageInfo, error)
func (a *ImageAdapter) Remove(ctx context.Context, imageName string, force bool) error
func (a *ImageAdapter) ListKDO(ctx context.Context) ([]ImageInfo, error)
```

**Types to add** (in `internal/adapters/docker/types.go`):
```go
type PullProgress struct {
    Status         string
    ProgressDetail struct {
        Current int64
        Total   int64
    }
    Progress string
    ID       string
}

type ImageInfo struct {
    ID        string
    Size      string
    SizeBytes int64
    Created   string
    Tags      []string
}
```

### 1.2 Add Exec Operations to Container Adapter

**File**: `internal/adapters/docker/container.go` (extend)

Add exec-related methods:

```go
// Add to ContainerAdapter:
func (a *ContainerAdapter) Exec(ctx context.Context, id string, cmd []string, opts ExecOptions) error
func (a *ContainerAdapter) Run(ctx context.Context, id string, cmd []string, opts RunOptions) error
```

**Types to add**:
```go
type ExecOptions struct {
    Interactive bool
    TTY         bool
    WorkDir     string
    User        string
}

type RunOptions struct {
    TTY     bool
    WorkDir string
    User    string
    Env     []string
    Stdin   io.Reader
    Stdout  io.Writer
    Stderr  io.Writer
}

type ExecError struct {
    ExitCode int
}
```

### 1.3 Add Logs and Attach Operations

**File**: `internal/adapters/docker/container.go` (extend)

```go
func (a *ContainerAdapter) GetLogs(ctx context.Context, id string, opts LogOptions) (io.ReadCloser, error)
func (a *ContainerAdapter) Attach(ctx context.Context, id string) (types.HijackedResponse, error)
func (a *ContainerAdapter) Inspect(ctx context.Context, id string) (container.InspectResponse, error)
func (a *ContainerAdapter) GetStats(ctx context.Context, id string) (*ContainerStats, error)
```

**Types to add**:
```go
type LogOptions struct {
    Follow     bool
    Tail       string
    Since      string
    Timestamps bool
}

type ContainerStats struct {
    CPUPercent    float64
    MemoryUsage   uint64
    MemoryLimit   uint64
    MemoryPercent float64
}
```

### 1.4 Create Compatibility Layer

**File**: `internal/adapters/docker/compat.go` (new)

Create a compatibility wrapper that matches the old `docker.Client` interface to ease migration:

```go
// Client provides backward-compatible interface matching internal/docker.Client
type Client struct {
    container *ContainerAdapter
    image     *ImageAdapter
    raw       *client.Client
}

func NewCompatClient() (*Client, error)
func (c *Client) Close() error
func (c *Client) Ping(ctx context.Context) error
func (c *Client) IsDockerRunning() bool
func (c *Client) Client() *client.Client

// Container operations (delegate to ContainerAdapter)
func (c *Client) CreateContainer(ctx context.Context, cfg ContainerConfig) (string, error)
func (c *Client) StartContainer(ctx context.Context, id string) error
// ... etc
```

### 1.5 Update Consumers

Update the following files to use new adapter:

**Priority 1 - Core Commands** (8 files):
- `cmd/kdo/start.go`
- `cmd/kdo/stop.go`
- `cmd/kdo/status.go`
- `cmd/kdo/exec.go`
- `cmd/kdo/attach.go`
- `cmd/kdo/logs.go`
- `cmd/kdo/clean.go`
- `cmd/kdo/install.go`

**Priority 2 - Supporting Files** (6 files):
- `cmd/kdo/uninstall.go`
- `cmd/kdo/doctor.go`
- `cmd/kdo/helpers.go`
- `cmd/kdo/start_test.go`
- `internal/ui/progress.go`
- `internal/opencode/executor.go`

**Priority 3 - Integration Tests** (8 files):
- `test/integration/*.go`

---

## Phase 2: Complete Config Adapter (Task 17.1b)

**Goal**: Move all config functionality to `internal/adapters/config/`

### 2.1 Add File Management Functions

**File**: `internal/adapters/config/file.go` (new)

```go
func ConfigPath() string
func ConfigDir() string
func EnsureConfigDir() error
func SaveConfig(key, value string) error
func RemoveConfig(key string) error
```

### 2.2 Add Validation Functions

**File**: `internal/adapters/config/validation.go` (new)

```go
func ValidateConfig(key, value string) error
func ValidateAllConfig() error
func IsSensitiveKey(key string) bool
```

### 2.3 Add Utility Functions

**File**: `internal/adapters/config/defaults.go` (new)

```go
// Constants
const (
    KeyDefaultMode   = "default-mode"
    KeyImage         = "image"
    // ... etc
)

func SetDefaults()
func GetEnvVarName(key string) string
func GetExternalEnvVars() []string
func GetAllConfigKeys() []string
func RequireAPIKey() error
```

### 2.4 Update Consumers

Update the following files:
- `cmd/kdo/root.go`
- `cmd/kdo/config.go`
- `cmd/kdo/helpers.go`
- `cmd/kdo/uninstall.go`

---

## Phase 3: Complete Memory/Storage Migration (Task 17.1c)

**Goal**: Create Detector use case and update MCP handlers

### 3.1 Create Detector Use Case

**File**: `internal/usecases/memory/detect.go` (new)

```go
type DetectInput struct {
    Query string
}

type DetectOutput struct {
    Results []DetectResult
}

type DetectResult struct {
    Title     string
    Symptom   string
    RootCause string
    Fix       []string
    Files     []string
    Commands  []string
    Source    string  // "session" or "repo"
    Score     float64
}

type DetectUseCase struct {
    sessionStorage ports.SessionStorage
    lessonStorage  ports.LessonStorage
}

func NewDetectUseCase(session ports.SessionStorage, lesson ports.LessonStorage) *DetectUseCase
func (uc *DetectUseCase) Execute(ctx context.Context, input DetectInput) (*DetectOutput, error)
```

### 3.2 Update MCP Handlers

**File**: `internal/mcp/memory_handlers.go`

Update to use:
- `storage.FileLessonStorage` instead of `memory.FileLessonStore`
- `storage.FileSessionStorage` instead of `memory.FileSessionStore`
- `entities.Lesson` instead of `memory.Lesson`
- `entities.Issue` instead of `memory.Issue`
- New `DetectUseCase` instead of `memory.Detector`

### 3.3 Update Lesson Tests

**File**: `cmd/kdo/lesson_test.go`

Update imports and types to use new packages.

---

## Phase 4: Remove Deprecated Packages (Task 17.1d)

**Prerequisites**: Phases 1-3 complete, all tests passing

### 4.1 Remove Old Packages

```bash
rm -rf internal/docker/
rm -rf internal/config/
rm -rf internal/memory/
```

### 4.2 Update All Imports

Run `goimports` across codebase to clean up any remaining references.

### 4.3 Verify

```bash
mage lint:check
mage test:unit
mage test:integration
```

---

## Task Breakdown with Estimates

| Task | Description | Estimate | Dependencies |
|------|-------------|----------|--------------|
| 17.1a.1 | Add ImageAdapter | 2h | None |
| 17.1a.2 | Add Exec/Run to ContainerAdapter | 2h | None |
| 17.1a.3 | Add Logs/Attach/Stats | 1.5h | None |
| 17.1a.4 | Create compat layer | 1h | 17.1a.1-3 |
| 17.1a.5 | Update core commands | 3h | 17.1a.4 |
| 17.1a.6 | Update supporting files | 2h | 17.1a.4 |
| 17.1a.7 | Update integration tests | 2h | 17.1a.5-6 |
| 17.1b.1 | Add file management | 1h | None |
| 17.1b.2 | Add validation | 0.5h | None |
| 17.1b.3 | Add utilities/defaults | 1h | None |
| 17.1b.4 | Update config consumers | 1h | 17.1b.1-3 |
| 17.1c.1 | Create DetectUseCase | 1.5h | None |
| 17.1c.2 | Update MCP handlers | 2h | 17.1c.1 |
| 17.1c.3 | Update lesson tests | 0.5h | 17.1c.2 |
| 17.1d.1 | Remove old packages | 0.5h | All above |
| 17.1d.2 | Final verification | 1h | 17.1d.1 |

**Total Estimate**: ~22 hours

---

## Execution Order

### Recommended Sequence

1. **Phase 1** (Docker) - Largest impact, most files affected
2. **Phase 2** (Config) - Small, isolated changes
3. **Phase 3** (Memory) - Depends on entities already in place
4. **Phase 4** (Cleanup) - Final step after all migrations

### Parallel Work Opportunities

- 17.1a.1, 17.1a.2, 17.1a.3 can be done in parallel
- 17.1b.1, 17.1b.2, 17.1b.3 can be done in parallel
- Phase 2 can start while Phase 1 is in progress (different files)

---

## Risk Mitigation

### Testing Strategy

1. **Unit tests** for each new adapter method
2. **Property tests** for mapper round-trips
3. **Integration tests** after each phase
4. **Full test suite** before removing old packages

### Rollback Plan

- Keep old packages until Phase 4
- Each phase is independently testable
- Git commits at each subtask completion

### Breaking Change Prevention

- Compatibility layer (17.1a.4) allows gradual migration
- Old and new code can coexist during transition
- No breaking changes to public API

---

## Success Criteria

- [ ] All 22+ files using `internal/docker/` migrated
- [ ] All 4 files using `internal/config/` migrated
- [ ] All 3 files using `internal/memory/` migrated
- [ ] `mage test:unit` passes
- [ ] `mage test:integration` passes
- [ ] `mage lint:check` passes
- [ ] Old packages removed
- [ ] No import references to deprecated packages
