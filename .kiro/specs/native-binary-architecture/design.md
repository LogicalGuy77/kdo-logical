# Design Document: Native Binary Architecture

## Overview

This design transforms KodeOps (kdo) from a Docker container-first architecture to a native binary architecture. The new design eliminates Docker dependency by:

1. Detecting existing OpenCode binary installations (users install OpenCode separately)
2. Launching OpenCode as an interactive TUI subprocess
3. Configuring OpenCode via directory-based configuration (Global_Config and Workspace_Config)
4. Passing environment variables for API keys and MCP server configuration

**Important**: kdo does NOT install OpenCode. Users must install OpenCode separately from https://github.com/sst/opencode

The architecture follows 12-Factor App principles: configuration from environment, stateless processes, fast startup, and proper exit codes.

## Architecture

```mermaid
graph TB
    subgraph "User Environment"
        USER[User Terminal]
        ENV[Environment Variables]
        WORKSPACE[Workspace Directory]
    end
    
    subgraph "KDO Binary"
        CLI[CLI Commands]
        BM[Binary Manager]
        CM[Config Manager]
        PM[Process Manager]
    end
    
    subgraph "Configuration"
        GC[~/.kdo/<br/>Global Config]
        WC[.kdo/<br/>Workspace Config]
    end
    
    subgraph "OpenCode"
        OC[OpenCode Binary]
        TUI[Interactive TUI]
    end
    
    USER --> CLI
    ENV --> CLI
    CLI --> BM
    CLI --> CM
    CLI --> PM
    
    BM -->|download/verify| OC
    CM -->|read/merge| GC
    CM -->|read/merge| WC
    PM -->|exec| OC
    OC --> TUI
    TUI --> USER
    
    WORKSPACE --> WC

```

### Component Interaction Flow

```mermaid
sequenceDiagram
    participant User
    participant KDO as kdo CLI
    participant BM as Binary Manager
    participant CM as Config Manager
    participant PM as Process Manager
    participant OC as OpenCode
    
    User->>KDO: kdo start
    KDO->>BM: IsBinaryInstalled()
    alt Binary not installed
        BM-->>KDO: false
        KDO-->>User: Error: Install OpenCode from https://github.com/sst/opencode
    end
    BM-->>KDO: binary path
    
    KDO->>CM: LoadConfig()
    CM->>CM: Load Global (~/.kdo/)
    CM->>CM: Load Workspace (.kdo/)
    CM->>CM: Merge configs
    CM-->>KDO: merged config
    
    KDO->>PM: Start(binaryPath, config)
    PM->>PM: Build environment
    PM->>PM: Setup signal handlers
    PM->>OC: exec with PTY
    
    OC-->>User: Interactive TUI
    User->>OC: Interact with TUI
    User->>OC: Exit TUI
    OC-->>PM: Exit code
    PM-->>KDO: Exit code
    KDO-->>User: Exit with code
```

## Components and Interfaces

### 1. Binary Manager (`internal/opencode/binary.go`)

Responsible for detecting existing OpenCode installations. Does NOT download or install.

```go
// BinaryManager handles OpenCode binary detection.
type BinaryManager interface {
    // IsBinaryInstalled checks if OpenCode is installed at the expected location.
    IsBinaryInstalled() bool
    
    // GetBinaryPath returns the path to the OpenCode binary.
    // Returns the standard installation path (~/.opencode/bin/opencode).
    GetBinaryPath() string
    
    // GetInstalledVersion returns the version of the installed binary.
    // Returns empty string if not installed.
    GetInstalledVersion() (string, error)
}

// Platform represents OS and architecture combination.
type Platform struct {
    OS   string // darwin, linux, windows
    Arch string // amd64, arm64
}
```

**Note**: kdo does NOT install OpenCode. Users must install OpenCode separately from https://github.com/sst/opencode

### 2. Config Manager (`internal/opencode/config.go`)

Simplified configuration management that leverages OpenCode's native config discovery and merging.

**Key Insight**: OpenCode already handles its own config merging internally. KDO's ConfigManager only needs to:
1. Ensure the Global_Config directory (~/.kdo/) exists
2. Copy default KDO components (agents, commands, skills) on install
3. Point OpenCode to the right directories via environment variables

```go
// ConfigManager handles OpenCode configuration directory setup.
// Note: OpenCode handles its own config discovery and merging internally.
// Note: kdo does NOT install OpenCode - users install it separately.
type ConfigManager interface {
    // GetGlobalConfigPath returns the path to Global_Config directory (~/.kdo/).
    GetGlobalConfigPath() string
    
    // GetWorkspaceConfigPath returns the path to Workspace_Config directory (.kdo/).
    GetWorkspaceConfigPath(workspacePath string) string
    
    // EnsureGlobalConfigDir creates ~/.kdo/ directory if it doesn't exist.
    EnsureGlobalConfigDir() error
    
    // InitializeGlobalConfig copies default KDO components to ~/.kdo/.
    // Called during first run to set up agents, commands, skills.
    InitializeGlobalConfig() error
    
    // GlobalConfigExists returns true if ~/.kdo/ exists and has been initialized.
    GlobalConfigExists() bool
}

// ConfigPaths holds paths for configuration directories.
type ConfigPaths struct {
    GlobalConfig    string // ~/.kdo/
    WorkspaceConfig string // .kdo/
    BinaryDir       string // ~/.kdo/bin/
}
```

### 3. Process Manager (`internal/opencode/process.go`)

Manages OpenCode subprocess lifecycle with PTY support for interactive TUI.

```go
// ProcessManager handles OpenCode process lifecycle.
type ProcessManager interface {
    // Start launches OpenCode as an interactive TUI subprocess.
    // Blocks until OpenCode exits.
    Start(ctx context.Context, opts StartOptions) error
}

// StartOptions configures OpenCode startup.
type StartOptions struct {
    BinaryPath  string            // Path to OpenCode binary
    WorkDir     string            // Working directory
    ConfigDir   string            // Config directory to use (OPENCODE_CONFIG_DIR)
    Environment map[string]string // Environment variables
}
```

### 4. CLI Commands (`cmd/kdo/`)

Simplified CLI with essential commands only.

```go
// Commands to implement:
// - start.go   - Launch OpenCode TUI (requires pre-installed OpenCode)
// - status.go  - Show installation status and config paths
// - config.go  - Manage KDO configuration
// - doctor.go  - Diagnose installation issues
// - version.go - Show versions

// Commands removed:
// - install.go - REMOVED: kdo does not install OpenCode
// - stop.go, attach.go, logs.go, exec.go, clean.go, uninstall.go
// - stream.go (Docker streaming)
```

## Data Models

### Platform Detection

```go
// DetectPlatform returns the current platform.
func DetectPlatform() Platform {
    return Platform{
        OS:   runtime.GOOS,
        Arch: runtime.GOARCH,
    }
}

// SupportedPlatforms lists all supported platforms.
var SupportedPlatforms = []Platform{
    {OS: "darwin", Arch: "amd64"},
    {OS: "darwin", Arch: "arm64"},
    {OS: "linux", Arch: "amd64"},
    {OS: "linux", Arch: "arm64"},
    {OS: "windows", Arch: "amd64"},
}

// AssetName returns the expected asset name for a platform.
func (p Platform) AssetName(version string) string {
    ext := ""
    if p.OS == "windows" {
        ext = ".exe"
    }
    return fmt.Sprintf("opencode_%s_%s_%s%s", version, p.OS, p.Arch, ext)
}
```

### Configuration Directory Structure

```
~/.opencode/                     # OpenCode installation (managed by OpenCode installer)
├── bin/
│   └── opencode                 # OpenCode binary

~/.kdo/                          # Global_Config (managed by kdo)
├── opencode.json                # OpenCode config (optional)
├── agents/                      # Agent definitions
│   ├── product-strategist.md
│   ├── requirements-analyst.md
│   └── ...
├── commands/                    # Slash commands
│   ├── sdlc/
│   │   ├── prfaq.md
│   │   └── ...
│   └── dev/
│       └── ...
├── skills/                      # Reusable knowledge
│   └── ...
└── templates/                   # Document templates
    └── ...

.kdo/                            # Workspace_Config (in project)
├── opencode.json                # Project-specific config
├── agents/                      # Project-specific agents
├── commands/                    # Project-specific commands
└── ...
```

### Environment Variable Handling (`internal/opencode/environment.go`)

Uses `github.com/joho/godotenv` for .env file loading (no custom parser needed).

```go
// RequiredEnvVars are environment variables that must be set.
var RequiredEnvVars = []string{
    "OPENROUTER_API_KEY",
}

// OptionalEnvVars are passed through if present.
var OptionalEnvVars = []string{
    "GITHUB_TOKEN",
    "TAVILY_API_KEY",
    "OPENROUTER_MODEL",
}

// KDOEnvVars are kdo-specific configuration variables.
var KDOEnvVars = []string{
    "KDO_VERBOSE",
    "KDO_QUIET",
    "KDO_NO_COLOR",
}

// LoadDotenvIfExists loads .env file from workspace if it exists.
// Uses godotenv library - no custom parsing needed.
func LoadDotenvIfExists(workspacePath string) error {
    envPath := filepath.Join(workspacePath, ".env")
    if _, err := os.Stat(envPath); os.IsNotExist(err) {
        return nil // No .env file, that's fine
    }
    return godotenv.Load(envPath)
}

// ValidateRequiredEnvVars checks that all required env vars are set.
func ValidateRequiredEnvVars() error {
    for _, key := range RequiredEnvVars {
        if os.Getenv(key) == "" {
            return fmt.Errorf("%w: %s", ErrMissingAPIKey, key)
        }
    }
    return nil
}

// BuildOpenCodeEnv prepares environment variables for OpenCode subprocess.
func BuildOpenCodeEnv(globalConfigPath string) []string {
    env := os.Environ()
    // Add OPENCODE_CONFIG_DIR to point OpenCode to our config
    env = append(env, fmt.Sprintf("OPENCODE_CONFIG_DIR=%s", globalConfigPath))
    return env
}
```

## Error Handling

### Error Types

```go
// ErrBinaryNotInstalled indicates OpenCode binary is not installed.
var ErrBinaryNotInstalled = errors.New("opencode binary not installed")

// ErrBinaryCorrupted indicates the binary failed checksum verification.
var ErrBinaryCorrupted = errors.New("opencode binary corrupted")

// ErrDownloadFailed indicates binary download failed.
var ErrDownloadFailed = errors.New("failed to download opencode")

// ErrUnsupportedPlatform indicates the current platform is not supported.
var ErrUnsupportedPlatform = errors.New("unsupported platform")

// ErrMissingAPIKey indicates required API key is not set.
var ErrMissingAPIKey = errors.New("OPENROUTER_API_KEY not set")

// ErrConfigInvalid indicates configuration is invalid.
var ErrConfigInvalid = errors.New("invalid configuration")

// ErrWorkspaceNotFound indicates workspace directory doesn't exist.
var ErrWorkspaceNotFound = errors.New("workspace directory not found")
```

### Error Messages with Suggestions

```go
// ErrorWithSuggestions provides user-friendly error messages.
type ErrorWithSuggestions struct {
    Err         error
    Message     string
    Suggestions []string
}

// Example error messages:
// - "OpenCode binary not installed"
//   Suggestions: ["Install OpenCode from https://github.com/sst/opencode"]
//
// - "OPENROUTER_API_KEY not set"
//   Suggestions: ["Set OPENROUTER_API_KEY environment variable",
//                 "Add to .env file in workspace"]
```

## Testing Strategy

### Dual Testing Approach

Testing uses both unit tests and property-based tests for comprehensive coverage:

- **Unit tests**: Verify specific examples, edge cases, and error conditions
- **Property tests**: Verify universal properties across all inputs using gopter

### Test Categories

1. **Binary Manager Tests**
   - Platform detection correctness
   - Asset name generation
   - Checksum verification
   - Version comparison

2. **Config Manager Tests**
   - Directory path generation
   - Directory creation
   - Default component initialization
   - Note: Config merging tested via OpenCode integration tests

3. **Environment Tests**
   - Required env var validation
   - Dotenv loading via godotenv
   - Environment building for subprocess

4. **Process Manager Tests**
   - Signal forwarding
   - Exit code propagation
   - Environment setup

5. **Integration Tests**
   - End-to-end install flow
   - Start command with real OpenCode (requires KDO_INTEGRATION=1)



## Correctness Properties

*A property is a characteristic or behavior that should hold true across all valid executions of a system—essentially, a formal statement about what the system should do. Properties serve as the bridge between human-readable specifications and machine-verifiable correctness guarantees.*

### Property 1: Platform Detection Validity

*For any* execution of platform detection, the returned OS must be one of {darwin, linux, windows} and the returned architecture must be one of {amd64, arm64}, and the combination must be in the supported platforms list.

**Validates: Requirements 8.1**

### Property 2: Asset Name Generation Correctness

*For any* supported platform and version string, the generated asset name must follow the pattern `opencode_{version}_{os}_{arch}` with `.exe` suffix only for Windows.

**Validates: Requirements 1.1, 8.2**

### Property 3: Binary Path Platform Appropriateness

*For any* supported platform, the generated binary path must use the correct path separator (/ for Unix, \ for Windows) and the correct base directory (~/.opencode/bin/ on Unix, %APPDATA%\opencode\bin on Windows).

**Validates: Requirements 1.5, 8.3**

### Property 4: Semantic Version Ordering

*For any* two valid semantic version strings, the version comparison function must correctly determine which is greater, less, or equal, following semver precedence rules.

**Validates: Requirements 8.1**

### Property 5: Config Directory Setup

*For any* call to InitializeGlobalConfig, the Global_Config directory (~/.kdo/) must be created with the correct structure containing agents/, commands/, skills/, and templates/ subdirectories populated with default KDO components.

**Validates: Requirements 3.1, 3.2**

*Note: Config merging is handled by OpenCode internally - KDO only sets up directories.*

### Property 6: Environment Variable Pass-Through

*For any* set of environment variables containing OPENROUTER_API_KEY, the subprocess environment must include OPENROUTER_API_KEY and all present optional variables (GITHUB_TOKEN, TAVILY_API_KEY).

**Validates: Requirements 6.1, 6.2, 6.3**

### Property 7: Required Environment Validation

*For any* environment missing OPENROUTER_API_KEY, attempting to start OpenCode must return ErrMissingAPIKey before launching any subprocess.

**Validates: Requirements 6.4**

### Property 8: MCP Config Environment Sensitivity

*For any* MCP server configuration requiring an API key, if the corresponding environment variable is missing, the generated config must have that server disabled; if present, the server must be enabled with the key substituted.

**Validates: Requirements 4.2, 4.6**

### Property 9: Dotenv Loading via godotenv

*For any* workspace containing a .env file, calling LoadDotenvIfExists must load those environment variables into the process. If no .env file exists, the function must succeed without error.

**Validates: Requirements 6.5**

*Note: Uses github.com/joho/godotenv library - no custom parsing needed.*

### Property 10: Workspace Path Validation

*For any* path string, if the path does not exist on the filesystem, workspace validation must return ErrWorkspaceNotFound.

**Validates: Requirements 7.3, 7.4**

### Property 11: Exit Code Propagation

*For any* subprocess exit code in the range [0, 255], the parent process must exit with the same code.

**Validates: Requirements 2.4**

### Property 12: OpenCode Config Discovery

*For any* workspace directory, OpenCode (not KDO) handles config discovery and merging. KDO's responsibility is limited to ensuring the Global_Config directory exists and passing the correct OPENCODE_CONFIG_DIR environment variable.

**Validates: Requirements 7.5**

*Note: OpenCode handles its own config merging internally.*

### Property 13: Working Directory Configuration

*For any* valid workspace path (or current directory if not specified), the subprocess must be started with that path as its working directory.

**Validates: Requirements 7.1, 7.2**

