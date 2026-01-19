# Design Document: Direct CLI Commands

## Overview

This design enables direct execution of OpenCode slash commands via the kdo CLI without requiring users to enter the interactive TUI. The implementation leverages OpenCode's `run` command with the `--command` flag to execute slash commands non-interactively inside the KodeOps container.

The architecture follows a layered approach:
1. **CLI Layer** - Cobra command groups (`sdlc`, `dev`, `reports`) that parse arguments
2. **Executor Layer** - Translates CLI commands to OpenCode slash commands
3. **Container Layer** - Manages container lifecycle (singleton pattern, one-shot mode)
4. **Output Layer** - Handles streaming, formatting, and file output

## Architecture

```mermaid
flowchart TB
    subgraph CLI["CLI Layer (cmd/kdo)"]
        SDLC[sdlc command group]
        DEV[dev command group]
        REPORTS[reports command group]
    end
    
    subgraph Executor["Executor Layer (internal/opencode)"]
        CMD[CommandExecutor]
        MAPPER[CommandMapper]
    end
    
    subgraph Container["Container Layer (internal/docker)"]
        MGR[ContainerManager]
        SINGLETON[SingletonEnforcer]
    end
    
    subgraph Output["Output Layer"]
        STREAM[StreamHandler]
        FORMAT[OutputFormatter]
    end
    
    SDLC --> CMD
    DEV --> CMD
    REPORTS --> CMD
    
    CMD --> MAPPER
    MAPPER --> MGR
    MGR --> SINGLETON
    
    CMD --> STREAM
    STREAM --> FORMAT
```

## Components and Interfaces

### 1. Command Groups (CLI Layer)

Three new Cobra command groups added to `cmd/kdo/`:

```go
// cmd/kdo/sdlc.go
var sdlcCmd = &cobra.Command{
    Use:   "sdlc",
    Short: "SDLC automation commands",
    Long:  "Run SDLC automation commands for ideation-to-backlog workflows.",
}

// Subcommands: prfaq, concept, persona, usecase, hla, hld, lld, roadmap
```

```go
// cmd/kdo/dev.go
var devCmd = &cobra.Command{
    Use:   "dev",
    Short: "Development workflow commands",
    Long:  "Run development workflow commands for implementation and review.",
}

// Subcommands: tasks, implement, implement-all, review, design, spec, feature, status
```

```go
// cmd/kdo/reports.go
var reportsCmd = &cobra.Command{
    Use:   "reports",
    Short: "Business intelligence reports",
    Long:  "Generate business reports (WBR, MBR, QBR).",
}

// Subcommands: wbr, mbr, qbr
```

### 2. Command Executor (internal/opencode)

```go
// internal/opencode/executor.go
package opencode

// ExecuteOptions configures command execution behavior.
type ExecuteOptions struct {
    Command     string   // Slash command (e.g., "/sdlc/prfaq")
    Args        []string // Command arguments
    WorkDir     string   // Workspace directory
    OutputFile  string   // Optional file to write output
    Format      string   // Output format: "default" or "json"
    Quiet       bool     // Suppress progress messages
    Continue    bool     // Continue last session
    SessionID   string   // Specific session to continue
    NoStop      bool     // Leave container running after execution
    Container   string   // Specific container name to use
}

// Executor handles OpenCode command execution.
type Executor interface {
    // Execute runs an OpenCode slash command and returns the result.
    Execute(ctx context.Context, opts ExecuteOptions) error
    
    // GetSessionID returns the session ID from the last execution.
    GetSessionID() string
}

// NewExecutor creates a new command executor.
func NewExecutor(dockerClient *docker.Client, output io.Writer) Executor
```

### 3. Command Mapper

```go
// internal/opencode/mapper.go
package opencode

// CommandMapping defines how a CLI command maps to an OpenCode slash command.
type CommandMapping struct {
    Group       string   // Command group (sdlc, dev, reports)
    Name        string   // Subcommand name
    SlashCmd    string   // OpenCode slash command
    Args        []string // Argument names for help text
    Description string   // Command description
}

// GetMapping returns the mapping for a CLI command.
func GetMapping(group, name string) (CommandMapping, bool)

// ListMappings returns all command mappings for a group.
func ListMappings(group string) []CommandMapping
```

### 4. Container Manager Extensions

```go
// internal/docker/manager.go (extensions to existing client)

// RunCommand executes a command in the container using docker exec.
func (c *Client) RunCommand(ctx context.Context, containerID string, cmd []string, opts ExecOptions) error

// EnsureContainer ensures a container is running, starting one if needed.
// Returns the container ID and whether it was newly started.
func (c *Client) EnsureContainer(ctx context.Context, cfg ContainerConfig) (string, bool, error)

// GetRunningKDOContainer returns the running KDO container if one exists.
func (c *Client) GetRunningKDOContainer(ctx context.Context) (*ContainerInfo, error)
```

### 5. Output Handler

```go
// internal/opencode/output.go
package opencode

// OutputHandler manages command output streaming and formatting.
type OutputHandler struct {
    writer    io.Writer
    format    string
    quiet     bool
    outputFile string
}

// NewOutputHandler creates a new output handler.
func NewOutputHandler(opts OutputOptions) *OutputHandler

// Stream writes output in real-time.
func (h *OutputHandler) Stream(data []byte) error

// Finalize completes output handling (closes files, etc.).
func (h *OutputHandler) Finalize() error
```

## Data Models

### Command Execution Flow

```mermaid
sequenceDiagram
    participant User
    participant CLI as kdo CLI
    participant Exec as Executor
    participant Docker as ContainerManager
    participant OC as OpenCode
    
    User->>CLI: kdo sdlc prfaq "my idea"
    CLI->>Exec: Execute(opts)
    Exec->>Docker: GetRunningKDOContainer()
    
    alt Container Running
        Docker-->>Exec: containerID
        Exec->>Docker: RunCommand(containerID, opencode run...)
    else No Container
        Exec->>Docker: EnsureContainer(cfg)
        Docker-->>Exec: containerID, isNew=true
        Exec->>Docker: RunCommand(containerID, opencode run...)
    end
    
    Docker->>OC: opencode run --command "/sdlc/prfaq" "my idea"
    OC-->>Docker: streaming output
    Docker-->>Exec: streaming output
    Exec-->>CLI: streaming output
    CLI-->>User: streaming output
    
    alt One-Shot Mode (no --no-stop)
        Exec->>Docker: StopContainer(containerID)
    end
    
    CLI-->>User: Session ID: abc123
```

### Command Mapping Table

| CLI Command | OpenCode Slash Command | Arguments |
|-------------|------------------------|-----------|
| `kdo sdlc prfaq <idea>` | `/sdlc/prfaq` | idea (required) |
| `kdo sdlc concept <idea>` | `/sdlc/concept` | idea (required) |
| `kdo sdlc persona <desc>` | `/sdlc/persona` | description (required) |
| `kdo sdlc usecase <desc>` | `/sdlc/usecase` | description (required) |
| `kdo sdlc hla` | `/sdlc/hla` | none |
| `kdo sdlc hld` | `/sdlc/hld` | none |
| `kdo sdlc lld` | `/sdlc/lld` | none |
| `kdo sdlc roadmap` | `/sdlc/roadmap` | none |
| `kdo dev tasks` | `/dev/tasks` | none |
| `kdo dev implement <id> <feature>` | `/dev/implement` | task-id, feature (required) |
| `kdo dev implement-all <feature>` | `/dev/implement-all` | feature (required) |
| `kdo dev review` | `/dev/review` | none |
| `kdo dev design <topic>` | `/dev/design` | topic (required) |
| `kdo dev spec <feature>` | `/dev/spec` | feature (required) |
| `kdo dev feature <name>` | `/dev/feature` | name (required) |
| `kdo dev status` | `/dev/status` | none |
| `kdo reports wbr` | `/reports/wbr` | none |
| `kdo reports mbr` | `/reports/mbr` | none |
| `kdo reports qbr` | `/reports/qbr` | none |

### Configuration Structure

```go
// ExecuteConfig holds all configuration for command execution.
type ExecuteConfig struct {
    // Container settings
    ContainerName string
    ImageTag      string
    WorkDir       string
    
    // Environment
    APIKey      string
    GitHubToken string
    TavilyKey   string
    
    // Execution settings
    NoStop    bool
    Continue  bool
    SessionID string
    
    // Output settings
    OutputFile string
    Format     string
    Quiet      bool
    Verbose    bool
}
```



## Correctness Properties

*A property is a characteristic or behavior that should hold true across all valid executions of a system—essentially, a formal statement about what the system should do. Properties serve as the bridge between human-readable specifications and machine-verifiable correctness guarantees.*

### Property 1: Command Mapping Correctness

*For any* valid CLI command (group, subcommand, arguments), the generated OpenCode command SHALL match the expected slash command format with correctly ordered arguments.

**Validates: Requirements 1.2-1.9, 2.2-2.9, 3.2-3.4**

### Property 2: Container Singleton Invariant

*For any* sequence of CLI command executions, there SHALL be at most one KodeOps container running at any point in time.

**Validates: Requirements 4.1, 4.2, 4.8**

### Property 3: One-Shot Mode Cleanup

*For any* CLI command executed without the `--no-stop` flag when no container was previously running, the container SHALL be stopped after command completion.

**Validates: Requirements 4.3**

### Property 4: No-Stop Flag Persistence

*For any* CLI command executed with the `--no-stop` flag, the container SHALL remain running after command completion.

**Validates: Requirements 4.4**

### Property 5: Container Selection

*For any* CLI command executed with the `--container` flag specifying an existing container, that specific container SHALL be used for execution.

**Validates: Requirements 4.5**

### Property 6: File Output Correctness

*For any* CLI command executed with the `--output` flag specifying a valid file path, the command output SHALL be written to that file.

**Validates: Requirements 5.2**

### Property 7: JSON Format Validity

*For any* CLI command executed with the `--format json` flag, the output SHALL be valid JSON.

**Validates: Requirements 5.3**

### Property 8: Quiet Mode Suppression

*For any* CLI command executed with the `--quiet` flag, progress messages SHALL NOT appear in stdout.

**Validates: Requirements 5.4**

### Property 9: Error Output Routing

*For any* CLI command that produces an error, the error message SHALL be written to stderr, not stdout.

**Validates: Requirements 5.5**

### Property 10: Failure Exit Code

*For any* CLI command that fails, the exit code SHALL be non-zero.

**Validates: Requirements 8.3**

### Property 11: Session ID Display

*For any* successfully completed CLI command, the session ID SHALL be displayed in the output.

**Validates: Requirements 7.3**

### Property 12: Environment Variable Propagation

*For any* CLI command execution, all set environment variables (OPENROUTER_API_KEY, GITHUB_TOKEN, TAVILY_API_KEY) SHALL be passed to the container.

**Validates: Requirements 6.3, 6.4, 6.5**

## Error Handling

### Error Categories

| Error Type | Condition | Exit Code | User Message |
|------------|-----------|-----------|--------------|
| `ErrDockerNotRunning` | Docker daemon not accessible | 1 | "Docker is not running. Please start Docker and try again." |
| `ErrImageNotFound` | KodeOps image not installed | 1 | "KodeOps image not found. Run 'kdo install' first." |
| `ErrMissingAPIKey` | OPENROUTER_API_KEY not set | 1 | "OPENROUTER_API_KEY is required. Set it with: export OPENROUTER_API_KEY='sk-or-v1-xxxxx'" |
| `ErrContainerNotFound` | Specified container doesn't exist | 1 | "Container '{name}' not found. Check 'kdo status' for running containers." |
| `ErrCommandFailed` | OpenCode command execution failed | 1 | Error message from OpenCode |
| `ErrInvalidArguments` | Missing or invalid command arguments | 2 | Usage help for the command |

### Error Handling Flow

```mermaid
flowchart TD
    START[Command Received] --> CHECK_DOCKER{Docker Running?}
    CHECK_DOCKER -->|No| ERR_DOCKER[ErrDockerNotRunning]
    CHECK_DOCKER -->|Yes| CHECK_KEY{API Key Set?}
    CHECK_KEY -->|No| ERR_KEY[ErrMissingAPIKey]
    CHECK_KEY -->|Yes| CHECK_IMAGE{Image Exists?}
    CHECK_IMAGE -->|No| ERR_IMAGE[ErrImageNotFound]
    CHECK_IMAGE -->|Yes| CHECK_CONTAINER{Container Specified?}
    CHECK_CONTAINER -->|Yes| FIND_CONTAINER{Container Exists?}
    FIND_CONTAINER -->|No| ERR_CONTAINER[ErrContainerNotFound]
    FIND_CONTAINER -->|Yes| EXECUTE
    CHECK_CONTAINER -->|No| ENSURE_CONTAINER[EnsureContainer]
    ENSURE_CONTAINER --> EXECUTE[Execute Command]
    EXECUTE --> CHECK_RESULT{Success?}
    CHECK_RESULT -->|No| ERR_COMMAND[ErrCommandFailed]
    CHECK_RESULT -->|Yes| SUCCESS[Return 0]
    
    ERR_DOCKER --> EXIT1[Exit 1]
    ERR_KEY --> EXIT1
    ERR_IMAGE --> EXIT1
    ERR_CONTAINER --> EXIT1
    ERR_COMMAND --> EXIT1
```

## Testing Strategy

### Unit Tests

Unit tests verify individual components in isolation:

1. **Command Mapper Tests** - Verify all CLI commands map to correct OpenCode slash commands
2. **Argument Parser Tests** - Verify argument parsing for each command
3. **Output Handler Tests** - Verify output formatting (default, JSON, quiet modes)
4. **Error Message Tests** - Verify error messages are correctly formatted

### Property-Based Tests

Property-based tests use gopter to verify universal properties across random inputs:

1. **Command Mapping Property Test** - Generate random valid commands and verify mapping
2. **Container Singleton Property Test** - Simulate concurrent executions and verify singleton
3. **Output Format Property Test** - Generate random outputs and verify JSON validity
4. **Exit Code Property Test** - Generate failure scenarios and verify exit codes

**Configuration:**
- Minimum 100 iterations per property test
- Use `gopter` library for Go property-based testing
- Tag format: `Feature: direct-cli-commands, Property N: <property_text>`

### Integration Tests

Integration tests verify end-to-end behavior with real Docker:

1. **Container Lifecycle Tests** - Verify one-shot and persistent modes
2. **Command Execution Tests** - Verify actual OpenCode command execution
3. **Output Streaming Tests** - Verify real-time output streaming
4. **Session Continuation Tests** - Verify session management

**Requirements:**
- Require `KDO_INTEGRATION=1` environment variable
- Require `-tags=integration` build tag
- Use test containers or mock Docker where appropriate

### Test File Organization

```
test/
├── integration/
│   └── direct_cli_test.go          # Integration tests
internal/
├── opencode/
│   ├── executor_test.go            # Unit tests for executor
│   ├── mapper_test.go              # Unit tests for mapper
│   ├── mapper_property_test.go     # Property tests for mapping
│   └── output_test.go              # Unit tests for output handler
cmd/
└── kdo/
    ├── sdlc_test.go                # Unit tests for SDLC commands
    ├── dev_test.go                 # Unit tests for dev commands
    └── reports_test.go             # Unit tests for reports commands
```

### Test Coverage Targets

| Component | Unit Test Coverage | Property Test Coverage |
|-----------|-------------------|------------------------|
| Command Mapper | 100% | Property 1 |
| Container Manager | 80% | Properties 2, 3, 4, 5 |
| Output Handler | 90% | Properties 6, 7, 8, 9 |
| Error Handling | 100% | Property 10 |
| Session Management | 80% | Property 11 |
