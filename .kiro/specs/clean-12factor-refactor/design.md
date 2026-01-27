# Design Document: CLEAN and 12-Factor Architecture Refactor

## Overview

This design document describes the architectural refactoring of the kdo codebase to fully conform with CLEAN architecture and 12-Factor App principles. The refactoring reorganizes the codebase into distinct architectural layers with clear boundaries, introduces port/adapter interfaces for external dependencies, and ensures all configuration follows 12-Factor principles.

The refactoring is incremental and non-breaking—existing functionality is preserved while the internal structure is reorganized. The goal is improved testability, maintainability, and adherence to industry best practices.

## Architecture

The refactored architecture follows Robert C. Martin's CLEAN architecture with four distinct layers:

```
┌─────────────────────────────────────────────────────────────────┐
│                    Frameworks & Drivers Layer                    │
│  cmd/kdo/ - CLI entry points, Cobra commands, dependency wiring │
└─────────────────────────────────────────────────────────────────┘
                              │
                              ▼
┌─────────────────────────────────────────────────────────────────┐
│                    Interface Adapters Layer                      │
│  internal/adapters/ - Docker, Config, Storage implementations   │
└─────────────────────────────────────────────────────────────────┘
                              │
                              ▼
┌─────────────────────────────────────────────────────────────────┐
│                       Use Cases Layer                            │
│  internal/usecases/ - Application logic, port interfaces        │
└─────────────────────────────────────────────────────────────────┘
                              │
                              ▼
┌─────────────────────────────────────────────────────────────────┐
│                       Entities Layer                             │
│  internal/entities/ - Domain models, business rules             │
└─────────────────────────────────────────────────────────────────┘
```

### Dependency Rule

Dependencies MUST point inward only:
- Entities → (no dependencies)
- Use Cases → Entities only
- Adapters → Use Cases (for ports), Entities (for types)
- Frameworks → All inner layers

### Directory Structure

```
internal/
├── entities/                    # Entities Layer
│   ├── container.go             # Container domain model
│   ├── container_test.go
│   ├── lesson.go                # Lesson domain model
│   ├── lesson_test.go
│   ├── issue.go                 # Issue domain model
│   ├── issue_test.go
│   ├── session.go               # Session domain model
│   ├── session_test.go
│   └── errors.go                # Domain error types
│
├── usecases/                    # Use Cases Layer
│   ├── ports/                   # Port interfaces
│   │   ├── container.go         # ContainerRepository interface
│   │   ├── config.go            # ConfigProvider interface
│   │   ├── docker.go            # DockerClient interface
│   │   ├── lesson_storage.go    # LessonStorage interface
│   │   └── session_storage.go   # SessionStorage interface
│   │
│   ├── container/               # Container use cases
│   │   ├── start.go             # StartContainer use case
│   │   ├── stop.go              # StopContainer use case
│   │   ├── list.go              # ListContainers use case
│   │   ├── ensure.go            # EnsureContainer use case
│   │   └── *_test.go
│   │
│   ├── lesson/                  # Lesson use cases
│   │   ├── add.go               # AddLesson use case
│   │   ├── list.go              # ListLessons use case
│   │   ├── remove.go            # RemoveLesson use case
│   │   ├── find.go              # FindLessons use case
│   │   └── *_test.go
│   │
│   ├── session/                 # Session use cases
│   │   ├── remember.go          # RememberIssue use case
│   │   ├── list.go              # ListIssues use case
│   │   ├── forget.go            # ForgetIssue use case
│   │   ├── promote.go           # PromoteIssue use case
│   │   └── *_test.go
│   │
│   └── mcp/                     # MCP use cases
│       ├── execute.go           # ExecuteTool use case
│       └── *_test.go
│
└── adapters/                    # Interface Adapters Layer
    ├── docker/                  # Docker adapter
    │   ├── client.go            # Docker API client
    │   ├── container.go         # ContainerRepository implementation
    │   ├── mapper.go            # Domain ↔ Docker type mapping
    │   └── *_test.go
    │
    ├── config/                  # Config adapter
    │   ├── viper.go             # Viper-based ConfigProvider
    │   ├── env.go               # Environment variable helpers
    │   └── *_test.go
    │
    ├── storage/                 # Storage adapters
    │   ├── lesson_file.go       # File-based LessonStorage
    │   ├── session_file.go      # File-based SessionStorage
    │   ├── markdown.go          # Markdown parsing/rendering
    │   └── *_test.go
    │
    ├── cli/                     # CLI adapters (thin handlers)
    │   ├── start.go             # Start command handler
    │   ├── stop.go              # Stop command handler
    │   ├── status.go            # Status command handler
    │   ├── lesson.go            # Lesson command handlers
    │   └── *_test.go
    │
    └── ui/                      # UI adapters
        ├── styles.go            # Terminal styling
        ├── progress.go          # Progress indicators
        ├── errors.go            # Error formatting
        └── *_test.go
```

## Components and Interfaces

### Entities Layer

#### Container Entity

```go
// internal/entities/container.go
package entities

// ContainerState represents the lifecycle state of a container.
type ContainerState string

const (
    ContainerStateCreated  ContainerState = "created"
    ContainerStateRunning  ContainerState = "running"
    ContainerStatePaused   ContainerState = "paused"
    ContainerStateStopped  ContainerState = "stopped"
    ContainerStateExited   ContainerState = "exited"
    ContainerStateRemoving ContainerState = "removing"
)

// ContainerMode represents the operational mode.
type ContainerMode string

const (
    ContainerModeProd ContainerMode = "prod"
    ContainerModeDev  ContainerMode = "dev"
)

// Container represents a KDO-managed container.
type Container struct {
    ID        string
    Name      string
    Image     string
    State     ContainerState
    Mode      ContainerMode
    CreatedAt time.Time
    Ports     []PortMapping
    Mounts    []MountMapping
}

// PortMapping represents a port binding.
type PortMapping struct {
    HostPort      string
    ContainerPort string
    Protocol      string
}

// MountMapping represents a volume mount.
type MountMapping struct {
    Source   string
    Target   string
    ReadOnly bool
}

// IsRunning returns true if the container is in running state.
func (c *Container) IsRunning() bool {
    return c.State == ContainerStateRunning
}

// IsManaged returns true if this is a KDO-managed container.
func (c *Container) IsManaged() bool {
    return c.Name != "" && c.Mode != ""
}

// Validate checks container invariants.
func (c *Container) Validate() error {
    if c.Name == "" {
        return &ValidationError{Field: "name", Message: "cannot be empty"}
    }
    if c.Image == "" {
        return &ValidationError{Field: "image", Message: "cannot be empty"}
    }
    return nil
}
```

#### Lesson Entity

```go
// internal/entities/lesson.go
package entities

// Lesson represents a persistent knowledge record.
type Lesson struct {
    Title     string
    Symptom   string
    RootCause string
    Fix       []string
    Files     []string
}

// Validate checks all field constraints.
func (l *Lesson) Validate() error {
    if l.Title == "" {
        return &ValidationError{Field: "title", Message: "cannot be empty"}
    }
    if len(l.Title) > MaxTitleLength {
        return &ValidationError{Field: "title", Message: "exceeds maximum length"}
    }
    // ... additional validation
    return nil
}

// WordCount returns the approximate word count.
func (l *Lesson) WordCount() int {
    // Implementation
}
```

#### Issue Entity

```go
// internal/entities/issue.go
package entities

// Issue represents an ephemeral debugging record.
type Issue struct {
    Title     string
    Symptom   string
    RootCause string
    FixSteps  []string
    Files     []string
    Commands  []string
    CreatedAt time.Time
    UpdatedAt time.Time
}

// Validate checks all field constraints.
func (i *Issue) Validate() error {
    // Validation logic
}

// ToLesson converts an Issue to a Lesson for promotion.
func (i *Issue) ToLesson() Lesson {
    return Lesson{
        Title:     i.Title,
        Symptom:   i.Symptom,
        RootCause: i.RootCause,
        Fix:       i.FixSteps,
        Files:     i.Files,
    }
}
```

#### Session Entity

```go
// internal/entities/session.go
package entities

// Session represents an AI agent session context.
type Session struct {
    ID        string
    RepoKey   string
    Issues    []Issue
    CreatedAt time.Time
    UpdatedAt time.Time
}

// AddIssue adds or updates an issue in the session.
func (s *Session) AddIssue(issue Issue) error {
    if len(s.Issues) >= MaxSessionIssues {
        return &CapacityError{Store: "session", Current: len(s.Issues), Maximum: MaxSessionIssues}
    }
    // Add or update logic
    return nil
}

// FindIssue finds an issue by title.
func (s *Session) FindIssue(title string) (*Issue, int) {
    for i := range s.Issues {
        if s.Issues[i].Title == title {
            return &s.Issues[i], i
        }
    }
    return nil, -1
}

// RemoveIssue removes an issue by title.
func (s *Session) RemoveIssue(title string) error {
    _, idx := s.FindIssue(title)
    if idx < 0 {
        return &NotFoundError{Title: title}
    }
    s.Issues = append(s.Issues[:idx], s.Issues[idx+1:]...)
    return nil
}
```

#### Domain Errors

```go
// internal/entities/errors.go
package entities

// ValidationError represents a field validation failure.
type ValidationError struct {
    Field   string
    Message string
}

func (e *ValidationError) Error() string {
    return fmt.Sprintf("validation error: %s %s", e.Field, e.Message)
}

// NotFoundError represents a missing resource.
type NotFoundError struct {
    Title string
}

func (e *NotFoundError) Error() string {
    return fmt.Sprintf("not found: %s", e.Title)
}

// CapacityError represents a storage limit exceeded.
type CapacityError struct {
    Store   string
    Current int
    Maximum int
}

func (e *CapacityError) Error() string {
    return fmt.Sprintf("%s capacity exceeded: %d/%d", e.Store, e.Current, e.Maximum)
}
```

### Use Cases Layer

#### Port Interfaces

```go
// internal/usecases/ports/container.go
package ports

import (
    "context"
    "github.com/actualyze-ai/kdo/internal/entities"
)

// ContainerRepository defines operations for container persistence.
type ContainerRepository interface {
    // Create creates a new container and returns its ID.
    Create(ctx context.Context, cfg CreateContainerInput) (string, error)
    
    // Start starts a container by ID.
    Start(ctx context.Context, id string) error
    
    // Stop stops a container with timeout.
    Stop(ctx context.Context, id string, timeout int) error
    
    // Remove removes a container.
    Remove(ctx context.Context, id string, force bool) error
    
    // Get retrieves a container by ID.
    Get(ctx context.Context, id string) (*entities.Container, error)
    
    // List returns all KDO-managed containers.
    List(ctx context.Context, all bool) ([]entities.Container, error)
    
    // GetRunning returns the running KDO container if one exists.
    GetRunning(ctx context.Context) (*entities.Container, error)
}

// CreateContainerInput holds parameters for container creation.
type CreateContainerInput struct {
    Name        string
    Image       string
    Mode        entities.ContainerMode
    Interactive bool
    Detached    bool
    WorkDir     string
    EnvVars     map[string]string
    Mounts      []entities.MountMapping
    Ports       []entities.PortMapping
    User        string
    UID         int
    GID         int
}
```

```go
// internal/usecases/ports/config.go
package ports

// ConfigProvider defines operations for reading configuration.
type ConfigProvider interface {
    // GetString returns a string configuration value.
    GetString(key string) string
    
    // GetInt returns an integer configuration value.
    GetInt(key string) int
    
    // GetBool returns a boolean configuration value.
    GetBool(key string) bool
    
    // IsSet returns true if the key has a value.
    IsSet(key string) bool
}
```

```go
// internal/usecases/ports/lesson_storage.go
package ports

import "github.com/actualyze-ai/kdo/internal/entities"

// LessonStorage defines operations for persistent lesson storage.
type LessonStorage interface {
    // Add creates a new lesson.
    Add(lesson entities.Lesson) error
    
    // List returns all lessons.
    List() ([]entities.Lesson, error)
    
    // Remove deletes a lesson by title.
    Remove(title string) error
    
    // Find searches lessons by query.
    Find(query string) ([]entities.Lesson, error)
    
    // Stats returns storage statistics.
    Stats() (entities.StorageStats, error)
}
```

```go
// internal/usecases/ports/session_storage.go
package ports

import "github.com/actualyze-ai/kdo/internal/entities"

// SessionStorage defines operations for ephemeral session storage.
type SessionStorage interface {
    // Load retrieves the session data.
    Load() (*entities.Session, error)
    
    // Save persists the session data.
    Save(session *entities.Session) error
}
```

#### Container Use Cases

```go
// internal/usecases/container/start.go
package container

import (
    "context"
    "github.com/actualyze-ai/kdo/internal/entities"
    "github.com/actualyze-ai/kdo/internal/usecases/ports"
)

// StartInput holds parameters for starting a container.
type StartInput struct {
    Name        string
    Image       string
    Mode        entities.ContainerMode
    Detached    bool
    WorkDir     string
    EnvVars     map[string]string
    Mounts      []entities.MountMapping
    Ports       []entities.PortMapping
    User        string
    UID         int
    GID         int
}

// StartOutput holds the result of starting a container.
type StartOutput struct {
    ContainerID string
    IsNew       bool
    Container   *entities.Container
}

// StartUseCase handles container start logic.
type StartUseCase struct {
    repo   ports.ContainerRepository
    config ports.ConfigProvider
}

// NewStartUseCase creates a new StartUseCase.
func NewStartUseCase(repo ports.ContainerRepository, config ports.ConfigProvider) *StartUseCase {
    return &StartUseCase{repo: repo, config: config}
}

// Execute starts or reuses a container.
func (uc *StartUseCase) Execute(ctx context.Context, input StartInput) (*StartOutput, error) {
    // Check for existing running container
    existing, err := uc.repo.GetRunning(ctx)
    if err != nil {
        return nil, fmt.Errorf("checking running container: %w", err)
    }
    
    if existing != nil && existing.Image == input.Image {
        return &StartOutput{
            ContainerID: existing.ID,
            IsNew:       false,
            Container:   existing,
        }, nil
    }
    
    // Create and start new container
    createInput := ports.CreateContainerInput{
        Name:        input.Name,
        Image:       input.Image,
        Mode:        input.Mode,
        Interactive: !input.Detached,
        Detached:    input.Detached,
        WorkDir:     input.WorkDir,
        EnvVars:     input.EnvVars,
        Mounts:      input.Mounts,
        Ports:       input.Ports,
        User:        input.User,
        UID:         input.UID,
        GID:         input.GID,
    }
    
    containerID, err := uc.repo.Create(ctx, createInput)
    if err != nil {
        return nil, fmt.Errorf("creating container: %w", err)
    }
    
    if err := uc.repo.Start(ctx, containerID); err != nil {
        _ = uc.repo.Remove(ctx, containerID, true)
        return nil, fmt.Errorf("starting container: %w", err)
    }
    
    container, err := uc.repo.Get(ctx, containerID)
    if err != nil {
        return nil, fmt.Errorf("getting container: %w", err)
    }
    
    return &StartOutput{
        ContainerID: containerID,
        IsNew:       true,
        Container:   container,
    }, nil
}
```

#### Lesson Use Cases

```go
// internal/usecases/lesson/add.go
package lesson

import (
    "github.com/actualyze-ai/kdo/internal/entities"
    "github.com/actualyze-ai/kdo/internal/usecases/ports"
)

// AddUseCase handles adding lessons.
type AddUseCase struct {
    storage ports.LessonStorage
}

// NewAddUseCase creates a new AddUseCase.
func NewAddUseCase(storage ports.LessonStorage) *AddUseCase {
    return &AddUseCase{storage: storage}
}

// Execute adds a lesson to storage.
func (uc *AddUseCase) Execute(lesson entities.Lesson) error {
    if err := lesson.Validate(); err != nil {
        return fmt.Errorf("validating lesson: %w", err)
    }
    
    return uc.storage.Add(lesson)
}
```

#### Session Use Cases

```go
// internal/usecases/session/remember.go
package session

import (
    "github.com/actualyze-ai/kdo/internal/entities"
    "github.com/actualyze-ai/kdo/internal/usecases/ports"
)

// RememberUseCase handles storing issues in session memory.
type RememberUseCase struct {
    storage ports.SessionStorage
}

// NewRememberUseCase creates a new RememberUseCase.
func NewRememberUseCase(storage ports.SessionStorage) *RememberUseCase {
    return &RememberUseCase{storage: storage}
}

// Execute stores an issue in session memory.
func (uc *RememberUseCase) Execute(issue entities.Issue) error {
    if err := issue.Validate(); err != nil {
        return fmt.Errorf("validating issue: %w", err)
    }
    
    session, err := uc.storage.Load()
    if err != nil {
        return fmt.Errorf("loading session: %w", err)
    }
    
    if err := session.AddIssue(issue); err != nil {
        return fmt.Errorf("adding issue: %w", err)
    }
    
    return uc.storage.Save(session)
}
```

### Adapters Layer

#### Docker Adapter

```go
// internal/adapters/docker/container.go
package docker

import (
    "context"
    "github.com/actualyze-ai/kdo/internal/entities"
    "github.com/actualyze-ai/kdo/internal/usecases/ports"
    dockerclient "github.com/docker/docker/client"
)

// ContainerAdapter implements ports.ContainerRepository.
type ContainerAdapter struct {
    client *dockerclient.Client
    mapper *Mapper
}

// NewContainerAdapter creates a new ContainerAdapter.
func NewContainerAdapter(client *dockerclient.Client) *ContainerAdapter {
    return &ContainerAdapter{
        client: client,
        mapper: NewMapper(),
    }
}

// Create implements ports.ContainerRepository.
func (a *ContainerAdapter) Create(ctx context.Context, input ports.CreateContainerInput) (string, error) {
    containerCfg, hostCfg := a.mapper.ToDockerConfig(input)
    
    resp, err := a.client.ContainerCreate(ctx, containerCfg, hostCfg, nil, nil, input.Name)
    if err != nil {
        return "", fmt.Errorf("docker create: %w", err)
    }
    
    return resp.ID, nil
}

// List implements ports.ContainerRepository.
func (a *ContainerAdapter) List(ctx context.Context, all bool) ([]entities.Container, error) {
    filterArgs := filters.NewArgs()
    filterArgs.Add("label", "com.kodeops.managed=true")
    
    containers, err := a.client.ContainerList(ctx, container.ListOptions{
        All:     all,
        Filters: filterArgs,
    })
    if err != nil {
        return nil, fmt.Errorf("docker list: %w", err)
    }
    
    return a.mapper.ToEntities(containers), nil
}

// ... other methods
```

#### Mapper

```go
// internal/adapters/docker/mapper.go
package docker

import (
    "github.com/actualyze-ai/kdo/internal/entities"
    "github.com/actualyze-ai/kdo/internal/usecases/ports"
    "github.com/docker/docker/api/types/container"
)

// Mapper handles conversion between domain and Docker types.
type Mapper struct{}

// NewMapper creates a new Mapper.
func NewMapper() *Mapper {
    return &Mapper{}
}

// ToDockerConfig converts CreateContainerInput to Docker config.
func (m *Mapper) ToDockerConfig(input ports.CreateContainerInput) (*container.Config, *container.HostConfig) {
    // Conversion logic
}

// ToEntity converts a Docker container to domain entity.
func (m *Mapper) ToEntity(c types.Container) entities.Container {
    return entities.Container{
        ID:    c.ID,
        Name:  trimContainerName(c.Names),
        Image: c.Image,
        State: m.mapState(c.State),
        Mode:  m.mapMode(c.Labels),
    }
}

// ToEntities converts multiple Docker containers to domain entities.
func (m *Mapper) ToEntities(containers []types.Container) []entities.Container {
    result := make([]entities.Container, len(containers))
    for i, c := range containers {
        result[i] = m.ToEntity(c)
    }
    return result
}
```

#### Config Adapter

```go
// internal/adapters/config/viper.go
package config

import (
    "github.com/actualyze-ai/kdo/internal/usecases/ports"
    "github.com/spf13/viper"
)

// ViperAdapter implements ports.ConfigProvider using Viper.
type ViperAdapter struct{}

// NewViperAdapter creates a new ViperAdapter.
func NewViperAdapter() *ViperAdapter {
    return &ViperAdapter{}
}

// GetString implements ports.ConfigProvider.
func (a *ViperAdapter) GetString(key string) string {
    return viper.GetString(key)
}

// GetInt implements ports.ConfigProvider.
func (a *ViperAdapter) GetInt(key string) int {
    return viper.GetInt(key)
}

// GetBool implements ports.ConfigProvider.
func (a *ViperAdapter) GetBool(key string) bool {
    return viper.GetBool(key)
}

// IsSet implements ports.ConfigProvider.
func (a *ViperAdapter) IsSet(key string) bool {
    return viper.IsSet(key)
}
```

#### CLI Handlers (Thin)

```go
// internal/adapters/cli/start.go
package cli

import (
    "context"
    "github.com/actualyze-ai/kdo/internal/usecases/container"
)

// StartHandler handles the start command.
type StartHandler struct {
    useCase *container.StartUseCase
    ui      UIAdapter
}

// NewStartHandler creates a new StartHandler.
func NewStartHandler(uc *container.StartUseCase, ui UIAdapter) *StartHandler {
    return &StartHandler{useCase: uc, ui: ui}
}

// Handle executes the start command.
func (h *StartHandler) Handle(ctx context.Context, args StartArgs) error {
    input := h.mapArgsToInput(args)
    
    output, err := h.useCase.Execute(ctx, input)
    if err != nil {
        return h.ui.RenderError(err)
    }
    
    return h.ui.RenderStartSuccess(output)
}

// mapArgsToInput converts CLI args to use case input.
func (h *StartHandler) mapArgsToInput(args StartArgs) container.StartInput {
    return container.StartInput{
        Name:     args.Name,
        Image:    args.Image,
        Mode:     args.Mode,
        Detached: args.Detached,
        // ... other fields
    }
}
```

### Frameworks Layer (cmd/kdo)

```go
// cmd/kdo/start.go
package main

import (
    "github.com/actualyze-ai/kdo/internal/adapters/cli"
    "github.com/actualyze-ai/kdo/internal/adapters/config"
    "github.com/actualyze-ai/kdo/internal/adapters/docker"
    containeruc "github.com/actualyze-ai/kdo/internal/usecases/container"
    "github.com/spf13/cobra"
)

var startCmd = &cobra.Command{
    Use:   "start",
    Short: "Start the KodeOps container",
    RunE:  runStart,
}

func runStart(cmd *cobra.Command, args []string) error {
    // Wire dependencies
    dockerClient, err := docker.NewClient()
    if err != nil {
        return err
    }
    defer dockerClient.Close()
    
    containerRepo := docker.NewContainerAdapter(dockerClient)
    configProvider := config.NewViperAdapter()
    startUseCase := containeruc.NewStartUseCase(containerRepo, configProvider)
    uiAdapter := cli.NewUIAdapter()
    handler := cli.NewStartHandler(startUseCase, uiAdapter)
    
    // Execute
    return handler.Handle(cmd.Context(), cli.StartArgs{
        Name:     startName,
        Image:    resolveImageName(startDev, startImageTag),
        Mode:     resolveMode(startDev),
        Detached: startDetach,
        // ... other args
    })
}
```

## Data Models

### Entity Constraints

| Entity | Field | Constraint |
|--------|-------|------------|
| Lesson | Title | Max 200 chars, required |
| Lesson | Symptom | Max 500 chars, required |
| Lesson | RootCause | Max 300 chars, required |
| Lesson | Fix | 1-6 items, each max 200 chars |
| Lesson | Files | Max 10 items |
| Lesson | WordCount | Max ~200 words |
| Issue | Title | Max 200 chars, required |
| Issue | Symptom | Max 500 chars, required |
| Issue | RootCause | Max 300 chars, required |
| Issue | FixSteps | 1-6 items, each max 200 chars |
| Issue | Files | Max 10 items |
| Issue | Commands | Max 5 items, each max 200 chars |
| Session | Issues | Max 20 items |
| Container | Name | Required, valid Docker name |
| Container | Image | Required |

### Storage Paths

| Storage | Path | Format |
|---------|------|--------|
| Lessons | `.kdo/lessons-learned.md` | Markdown |
| Session | `~/.local/state/kdo/operational-memory/<repoKey>/<sessionID>.json` | JSON |
| Config | `~/.kdo/config.yaml` | YAML |

### Environment Variables

| Variable | Purpose | Default |
|----------|---------|---------|
| `OPENROUTER_API_KEY` | AI provider authentication | (required) |
| `OPENROUTER_MODEL` | Model selection | `anthropic/claude-sonnet-4` |
| `GITHUB_TOKEN` | GitHub API access | (optional) |
| `TAVILY_API_KEY` | Web search | (optional) |
| `KDO_IMAGE_TAG` | Container image tag | `latest` |
| `KDO_DEFAULT_MODE` | Default start mode | `prod` |
| `KDO_VERBOSE` | Verbose output | `false` |
| `KDO_QUIET` | Suppress output | `false` |
| `KDO_NO_COLOR` | Disable colors | `false` |
| `DOCKER_HOST` | Docker daemon address | (system default) |



## Correctness Properties

*A property is a characteristic or behavior that should hold true across all valid executions of a system—essentially, a formal statement about what the system should do. Properties serve as the bridge between human-readable specifications and machine-verifiable correctness guarantees.*

### Property 1: Entity Validation Consistency

*For any* entity (Container, Lesson, Issue, Session) with invalid field values, calling Validate() SHALL return a domain-specific ValidationError that identifies the invalid field and constraint violated.

**Validates: Requirements 1.2, 1.3, 1.4, 1.5, 1.6**

### Property 2: Dependency Rule Enforcement

*For any* Go source file in the entities package, the import statements SHALL NOT include packages from usecases, adapters, or cmd directories. *For any* Go source file in the usecases package, the import statements SHALL NOT include packages from adapters or cmd directories.

**Validates: Requirements 1.1, 2.8, 11.1, 11.2, 11.3**

### Property 3: Use Case Orchestration Correctness

*For any* use case execution with valid input and mock port implementations, the use case SHALL call the appropriate port methods in the correct order and return domain entities or domain-specific result types.

**Validates: Requirements 2.3, 2.4, 2.5, 2.6, 2.7**

### Property 4: Port Interface Domain Types

*For any* port interface method signature, all parameter types and return types SHALL be either primitive types, domain entity types, or types defined within the usecases/ports package.

**Validates: Requirements 3.6**

### Property 5: Adapter Mapping Round-Trip

*For any* domain entity, mapping to external format and back to domain format SHALL produce an equivalent entity. *For any* external data structure, mapping to domain format and back to external format SHALL preserve the essential data.

**Validates: Requirements 4.5, 4.6**

### Property 6: CLI Argument Translation

*For any* valid CLI argument combination, the handler SHALL produce a valid use case input structure with all required fields populated from the arguments.

**Validates: Requirements 5.1**

### Property 7: CLI Result Translation

*For any* use case output, the handler SHALL produce CLI output that includes all relevant information from the result without exposing internal implementation details.

**Validates: Requirements 5.2**

### Property 8: CLI Error Translation

*For any* domain error type (ValidationError, NotFoundError, CapacityError), the handler SHALL produce a user-friendly error message that describes the problem without exposing stack traces or internal details.

**Validates: Requirements 5.5**

### Property 9: Environment Configuration

*For any* configuration key, the system SHALL read the value from the corresponding environment variable. *For any* unset environment variable with a documented default, the system SHALL return the default value. *For any* KDO_-prefixed environment variable, the system SHALL recognize and use the value.

**Validates: Requirements 6.1, 6.2, 6.4, 6.6**

### Property 10: Backing Service Error Handling

*For any* backing service (Docker, API) that is unavailable or returns an error, the system SHALL return a descriptive error that identifies the service and the nature of the failure.

**Validates: Requirements 7.3**

### Property 11: Stateless Execution

*For any* sequence of CLI command executions, each execution SHALL create fresh instances of clients and dependencies. No state from a previous execution SHALL affect the behavior of subsequent executions.

**Validates: Requirements 8.1, 8.4**

### Property 12: Output Stream Routing

*For any* informational message, the system SHALL write to stdout. *For any* error message, the system SHALL write to stderr. *For any* debug message in verbose mode, the system SHALL write to stdout.

**Validates: Requirements 9.1, 9.2, 9.4**

### Property 13: Exit Code Correctness

*For any* successful command execution, the exit code SHALL be 0. *For any* user error (invalid arguments, missing required values), the exit code SHALL be 2. *For any* system error (Docker unavailable, API failure), the exit code SHALL be 1.

**Validates: Requirements 10.1, 10.2, 10.3, 10.5**

### Property 14: Startup Time

*For any* command execution, the time from process start to command handler invocation SHALL be less than 1 second.

**Validates: Requirements 12.1**

### Property 15: Graceful Shutdown

*For any* shutdown scenario (SIGTERM, context cancellation), the system SHALL complete in-progress operations within 10 seconds, release all resources (connections, file handles), and leave no orphaned processes or connections.

**Validates: Requirements 12.3, 12.4, 12.5**

## Error Handling

### Domain Errors

Domain errors are defined in the entities layer and represent business rule violations:

| Error Type | Description | HTTP Equivalent |
|------------|-------------|-----------------|
| `ValidationError` | Field constraint violation | 400 Bad Request |
| `NotFoundError` | Resource not found | 404 Not Found |
| `CapacityError` | Storage limit exceeded | 507 Insufficient Storage |

### Infrastructure Errors

Infrastructure errors are wrapped with context at each layer:

```go
// Adapter layer wraps infrastructure errors
if err := a.client.ContainerCreate(...); err != nil {
    return "", fmt.Errorf("docker create: %w", err)
}

// Use case layer wraps adapter errors
containerID, err := uc.repo.Create(ctx, input)
if err != nil {
    return nil, fmt.Errorf("creating container: %w", err)
}

// Handler layer translates to user-friendly messages
if err := uc.Execute(ctx, input); err != nil {
    return ui.RenderError(err)
}
```

### Error Translation

The CLI layer translates domain errors to user-friendly messages:

| Domain Error | User Message |
|--------------|--------------|
| `ValidationError{Field: "title", Message: "cannot be empty"}` | "Error: Title is required" |
| `NotFoundError{Title: "my-lesson"}` | "Error: Lesson 'my-lesson' not found" |
| `CapacityError{Store: "session", Current: 20, Maximum: 20}` | "Error: Session memory is full (20/20 issues)" |
| `ErrDockerNotRunning` | "Docker is not running. Please start Docker and try again." |
| `ErrImageNotFound` | "Image not found. Run 'kdo install' to pull the image." |

### Exit Codes

| Code | Meaning | Examples |
|------|---------|----------|
| 0 | Success | Command completed successfully |
| 1 | System error | Docker not running, API failure, I/O error |
| 2 | User error | Invalid arguments, missing required values |

## Testing Strategy

### Dual Testing Approach

This refactoring uses both unit tests and property-based tests:

- **Unit tests**: Verify specific examples, edge cases, and integration points
- **Property tests**: Verify universal properties across all valid inputs

### Testing by Layer

#### Entities Layer

- **Unit tests**: Specific validation examples, edge cases
- **Property tests**: Validation consistency (Property 1)
- **Coverage target**: 100%

```go
// Example property test for entity validation
func TestLessonValidation(t *testing.T) {
    properties := gopter.NewProperties(gopter.DefaultTestParameters())
    
    // Feature: clean-12factor-refactor, Property 1: Entity Validation Consistency
    properties.Property("invalid lessons return ValidationError", prop.ForAll(
        func(lesson entities.Lesson) bool {
            err := lesson.Validate()
            if err == nil {
                return true // Valid lesson
            }
            _, ok := err.(*entities.ValidationError)
            return ok
        },
        genLesson(),
    ))
    
    properties.TestingRun(t)
}
```

#### Use Cases Layer

- **Unit tests**: Specific orchestration scenarios with mock ports
- **Property tests**: Orchestration correctness (Property 3)
- **Coverage target**: 90%

```go
// Example property test for use case orchestration
func TestStartUseCaseOrchestration(t *testing.T) {
    properties := gopter.NewProperties(gopter.DefaultTestParameters())
    
    // Feature: clean-12factor-refactor, Property 3: Use Case Orchestration Correctness
    properties.Property("start use case calls repo methods correctly", prop.ForAll(
        func(input container.StartInput) bool {
            mockRepo := &MockContainerRepository{}
            mockConfig := &MockConfigProvider{}
            uc := container.NewStartUseCase(mockRepo, mockConfig)
            
            _, err := uc.Execute(context.Background(), input)
            
            // Verify correct method calls
            return mockRepo.GetRunningCalled && 
                   (mockRepo.CreateCalled || err != nil)
        },
        genStartInput(),
    ))
    
    properties.TestingRun(t)
}
```

#### Adapters Layer

- **Unit tests**: Mapping correctness, specific scenarios
- **Property tests**: Round-trip mapping (Property 5)
- **Integration tests**: Real Docker/file operations (with build tag)

```go
// Example property test for adapter mapping
func TestDockerMapperRoundTrip(t *testing.T) {
    properties := gopter.NewProperties(gopter.DefaultTestParameters())
    
    // Feature: clean-12factor-refactor, Property 5: Adapter Mapping Round-Trip
    properties.Property("domain to docker to domain preserves data", prop.ForAll(
        func(container entities.Container) bool {
            mapper := docker.NewMapper()
            dockerType := mapper.ToDockerType(container)
            roundTrip := mapper.ToEntity(dockerType)
            return container.Equal(roundTrip)
        },
        genContainer(),
    ))
    
    properties.TestingRun(t)
}
```

#### CLI Layer

- **Unit tests**: Argument parsing, error translation
- **Property tests**: Translation correctness (Properties 6, 7, 8)
- **Integration tests**: End-to-end command execution

### Static Analysis Properties

Properties 2 (Dependency Rule) and 4 (Port Interface Types) are verified through static analysis tests:

```go
// test/structure_test.go
func TestDependencyRule(t *testing.T) {
    // Feature: clean-12factor-refactor, Property 2: Dependency Rule Enforcement
    
    // Verify entities has no forbidden imports
    entitiesImports := getPackageImports("internal/entities")
    for _, imp := range entitiesImports {
        if strings.Contains(imp, "usecases") ||
           strings.Contains(imp, "adapters") ||
           strings.Contains(imp, "cmd/kdo") {
            t.Errorf("entities imports forbidden package: %s", imp)
        }
    }
    
    // Verify usecases has no forbidden imports
    usecasesImports := getPackageImports("internal/usecases")
    for _, imp := range usecasesImports {
        if strings.Contains(imp, "adapters") ||
           strings.Contains(imp, "cmd/kdo") {
            t.Errorf("usecases imports forbidden package: %s", imp)
        }
    }
}
```

### Property-Based Testing Configuration

- **Library**: gopter (github.com/leanovate/gopter)
- **Minimum iterations**: 100 per property
- **Tag format**: `// Feature: clean-12factor-refactor, Property N: Property Title`

### Test Organization

```
internal/
├── entities/
│   ├── container_test.go           # Unit tests
│   ├── container_property_test.go  # Property tests
│   └── ...
├── usecases/
│   ├── container/
│   │   ├── start_test.go           # Unit tests
│   │   ├── start_property_test.go  # Property tests
│   │   └── ...
│   └── ...
├── adapters/
│   ├── docker/
│   │   ├── mapper_test.go          # Unit tests
│   │   ├── mapper_property_test.go # Property tests
│   │   └── ...
│   └── ...
test/
├── structure_test.go               # Static analysis tests
├── integration/
│   ├── container_test.go           # Integration tests (build tag)
│   └── ...
```

### Running Tests

```bash
# Unit tests
mage test:unit

# Property tests
mage test:property

# Integration tests (requires Docker)
KDO_INTEGRATION=1 mage test:integration

# All tests
mage test:all
```
