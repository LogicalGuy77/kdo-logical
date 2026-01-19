# Implementation Plan: KDO Container Lifecycle CLI

## Overview

This implementation plan transforms the `kdo` binary from a minimal placeholder into a full-featured CLI that manages the complete lifecycle of the KodeOps Docker container. The plan is organized into 8 phases following CLEAN architecture principles:

1. **Foundation** - Dependencies, project structure, version injection
2. **Configuration** - Viper setup, config file management
3. **Docker Client** - Docker SDK wrapper for container/image operations
4. **UI Components** - Lip Gloss styling, tables, error rendering
5. **CLI Framework** - Cobra root command and global flags
6. **Commands** - All 11 CLI commands implementation
7. **Testing** - Unit, property, and integration tests
8. **Polish** - Documentation, build integration, verification

Tasks are sequenced by dependency order. Each task references specific requirements from `requirements.md` and properties from `design.md`.

---

## Phase 1: Foundation

- [ ] 1. Project Foundation and Dependencies
  - Set up package structure and add required dependencies
  - _Requirements: Dependencies section_

- [ ] 1.1 Update go.mod with required dependencies
  - Add Cobra, Viper, Docker SDK, Lip Gloss, and YAML dependencies
  - Run `go mod tidy` to resolve dependency graph
  - Verify all dependencies are compatible with Go 1.24
  - _Requirements: Dependencies section_

- [ ] 1.2 Create internal package directory structure
  - Create `internal/docker/` for Docker SDK wrapper
  - Create `internal/config/` for configuration management
  - Create `internal/ui/` for Lip Gloss styling
  - Create `internal/version/` for build-time version info
  - Create `internal/errors/` for error types
  - _Requirements: Design Architecture section_

- [ ] 1.3 Implement version package with build-time injection
  - Create `internal/version/version.go` with Version, Commit, BuildDate variables
  - Implement `Info` struct with JSON tags
  - Implement `Get()`, `String()`, and `Short()` methods
  - _Requirements: 10.1, 10.2, 10.3, 10.4_

- [ ] 1.4 Update magefiles to inject version information
  - Modify `buildBinary()` to inject Commit and BuildDate via ldflags
  - Add `-X github.com/actualyze-ai/kdo/internal/version.Commit` flag
  - Add `-X github.com/actualyze-ai/kdo/internal/version.BuildDate` flag
  - Test version injection with `mage build && ./bin/kdo version`
  - _Requirements: 10.1, 10.4_

---

## Phase 2: Configuration Management

- [ ] 2. Configuration Package Implementation
  - Implement Viper-based configuration with file, env, and flag support
  - _Requirements: 1.5, 1.8, 1.9, 1.10, 15.1-15.6_

- [ ] 2.1 Implement configuration types and defaults
  - Create `internal/config/config.go` with Config struct
  - Define all configuration keys with mapstructure tags
  - Implement `ConfigPath()` and `ConfigDir()` helper functions
  - _Requirements: 15.2_

- [ ] 2.2 Implement configuration file operations
  - Implement `EnsureConfigDir()` to create ~/.kdo/ directory
  - Implement `SaveConfig(key, value)` for writing to config file
  - Implement `RemoveConfig(key)` for removing keys
  - Set file permissions to 0600 for security
  - _Requirements: 15.3, NFR Security 3_

- [ ] 2.3 Implement configuration validation
  - Create `internal/config/validation.go`
  - Implement `ValidateConfig(key, value)` for value validation
  - Validate `default-mode` is "dev" or "prod"
  - Validate `stop-timeout` is positive integer
  - Validate `image` is non-empty
  - _Requirements: 9.7_

- [ ] 2.4 Implement sensitive key detection
  - Implement `IsSensitiveKey(key)` function
  - Return true for api-key, github-token, tavily-api-key
  - Used for security warnings when storing secrets
  - _Requirements: 9.8, NFR Security 1, 2_

- [ ] 2.5 Implement default configuration values
  - Create `internal/config/defaults.go`
  - Define defaults: default-mode=prod, image=ghcr.io/actualyze-ai/kdo, image-tag=latest
  - Define defaults: container-name=kdo, stop-timeout=10, verbose=false
  - _Requirements: 15.2_

---

## Phase 3: Docker Client Wrapper

- [ ] 3. Docker Client Package Implementation
  - Wrap Docker SDK with KDO-specific operations
  - _Requirements: 2.1-2.9, 3.1-3.14, 4.1-4.9, 5.1-5.8, 6.1-6.7, 7.1-7.7, 8.1-8.5, 11.1-11.6_

- [ ] 3.1 Implement Docker client initialization
  - Create `internal/docker/client.go`
  - Implement `Client` struct wrapping Docker API client
  - Implement `NewClient()` with `client.FromEnv` and API version negotiation
  - Implement `Close()` for cleanup
  - Implement `Ping()` for daemon accessibility check
  - Implement `IsDockerRunning()` helper
  - _Requirements: 12.1_

- [ ] 3.2 Implement container types
  - Create `internal/docker/types.go`
  - Define `ContainerConfig` struct (Name, Image, DevMode, Detached, WorkDir, EnvVars, Mounts, Interactive)
  - Define `MountConfig` struct (Source, Target, ReadOnly)
  - Define `ContainerInfo` struct (ID, Name, Image, Status, State, Created, Ports, Mode, CPUUsage, MemUsage)
  - Define `LogOptions` struct (Follow, Tail, Since, Timestamps)
  - Define `ExecOptions` struct (Interactive, TTY, WorkDir, User)
  - _Requirements: Design Data Models section_

- [ ] 3.3 Implement container creation
  - Create `internal/docker/container.go`
  - Implement `CreateContainer(ctx, cfg)` method
  - Build container config with TTY, stdin, env vars
  - Add labels: `com.kodeops.managed=true`, `com.kodeops.mode={dev|prod}`
  - Build host config with volume mounts
  - Return container ID on success
  - _Requirements: 3.1, 3.2, 3.4, Property 5, Property 6_

- [ ] 3.4 Implement container lifecycle operations
  - Implement `StartContainer(ctx, containerID)` method
  - Implement `StopContainer(ctx, containerID, timeout)` method with timeout
  - Implement `RemoveContainer(ctx, containerID, force)` method
  - _Requirements: 3.1, 4.1, 4.2, 4.3, 4.9_

- [ ] 3.5 Implement container listing and inspection
  - Implement `ListKDOContainers(ctx, all)` method
  - Filter by label `com.kodeops.managed=true`
  - Return slice of ContainerInfo with mode detection
  - Implement helper functions: `trimContainerName()`, `formatCreatedTime()`
  - _Requirements: 5.1, 5.2, 5.6, 5.7, Property 20_

- [ ] 3.6 Implement container logs retrieval
  - Implement `GetContainerLogs(ctx, containerID, opts)` method
  - Support Follow, Tail, Since, Timestamps options
  - Return io.ReadCloser for streaming
  - _Requirements: 6.1, 6.2, 6.3, 6.4, 6.5_

- [ ] 3.7 Implement container attach
  - Implement `AttachContainer(ctx, containerID)` method
  - Return HijackedResponse for bidirectional I/O
  - _Requirements: 8.1, 8.2_

- [ ] 3.8 Implement container exec
  - Implement `ExecInContainer(ctx, containerID, cmd, opts)` method
  - Create exec config with TTY, stdin, workdir, user
  - Attach to exec and handle I/O
  - Use stdcopy for non-TTY output separation
  - _Requirements: 7.1, 7.2, 7.3, 7.4, 7.6, 7.7_

- [ ] 3.9 Implement image operations
  - Create `internal/docker/image.go`
  - Implement `PullImage(ctx, imageName, progressFn)` with progress callback
  - Implement `ImageExists(ctx, imageName)` check
  - Implement `GetImageInfo(ctx, imageName)` returning ImageInfo
  - Implement `RemoveImage(ctx, imageName, force)` method
  - Implement `ListKDOImages(ctx)` filtering by actualyze-ai/kdo
  - _Requirements: 2.1, 2.2, 2.3, 2.4, 2.7, 2.8, 11.2_

- [ ] 3.10 Implement helper functions
  - Implement `buildEnvSlice(envMap)` for environment variable formatting
  - Implement `buildMounts(mounts)` for mount configuration
  - Implement `modeLabel(devMode)` returning "dev" or "prod"
  - Implement `formatBytes(bytes)` for human-readable sizes
  - Implement `isKDOImage(tag)` for image filtering
  - _Requirements: Design Helper functions section_

---

## Phase 4: UI Components

- [ ] 4. UI Package Implementation
  - Implement Lip Gloss styling for beautiful terminal output
  - _Requirements: 14.1-14.13, 12.6_

- [ ] 4.1 Implement color palette and base styles
  - Create `internal/ui/styles.go`
  - Define color constants: Success (#00FF00), Error (#FF0000), Warning (#FFAA00), Info (#00AAFF), Muted (#888888), Primary (#7B68EE)
  - Define text styles: Bold, Muted, Success, Error, Warning, Info, Primary
  - _Requirements: 14.2_

- [ ] 4.2 Implement status badge styles
  - Define `BadgeRunning` style (green background, white text, bold)
  - Define `BadgeStopped` style (gray background, white text)
  - Define `BadgeError` style (red background, white text, bold)
  - _Requirements: 14.4_

- [ ] 4.3 Implement box styles
  - Define `ErrorBox` style (rounded border, red foreground, padding)
  - Define `SuccessBox` style (rounded border, green foreground, padding)
  - Define `InfoBox` style (rounded border, cyan foreground, padding)
  - _Requirements: 14.12_

- [ ] 4.4 Implement header and table styles
  - Define `HeaderStyle` (bold, primary color, margin)
  - Define `SubheaderStyle` (bold, secondary color)
  - Define `TableHeaderStyle` (bold, primary, centered, padding)
  - Define `TableCellStyle`, `TableOddRowStyle`, `TableEvenRowStyle`
  - _Requirements: 14.3, 14.5_

- [ ] 4.5 Implement icons and color detection
  - Define icon constants: Success (checkmark), Error (X), Warning, Info, Arrow, Bullet
  - Implement `ColorEnabled()` checking NO_COLOR env and TTY
  - Implement `DisableColors()` and `EnableColors()` functions
  - _Requirements: 14.8, 14.9, 14.13_

- [ ] 4.6 Implement error rendering
  - Create `internal/ui/errors.go`
  - Implement `RenderError(title, message, suggestions)` with styled box
  - Implement `RenderSuccess(message)` with checkmark
  - Implement `RenderWarning(message)` with warning icon
  - Implement `RenderInfo(message)` with info icon
  - _Requirements: 14.12, 14.13, 12.2_

- [ ] 4.7 Implement common error messages
  - Implement `DockerNotRunningError()` with remediation suggestions
  - Implement `MissingAPIKeyError()` with setup instructions
  - Implement `NoContainerRunningError()` with start suggestion
  - Implement `ImageNotFoundError(imageName)` with install suggestion
  - _Requirements: 12.1, 12.3, 12.4, 12.5_

- [ ] 4.8 Implement table rendering
  - Create `internal/ui/table.go`
  - Implement `Table` struct with headers and rows
  - Implement `NewTable(headers...)` constructor
  - Implement `AddRow(cells...)` method
  - Implement `Render()` using lipgloss/table with styling
  - _Requirements: 14.3, 14.10_

- [ ] 4.9 Implement status and mode badges
  - Implement `RenderStatusBadge(state)` returning styled badge
  - Implement `RenderModeBadge(mode)` for dev/prod indication
  - _Requirements: 14.4, 5.7_

- [ ] 4.10 Implement progress indicators
  - Create `internal/ui/progress.go`
  - Implement `RenderPullProgress(progress)` for image pull display
  - Handle layer download progress with percentage
  - _Requirements: 14.6, 2.7_

---

## Phase 5: CLI Framework

- [ ] 5. Cobra Root Command and Global Flags
  - Set up CLI framework with Cobra and Viper integration
  - _Requirements: 1.1-1.10_

- [ ] 5.1 Implement root command
  - Create `cmd/kdo/root.go`
  - Define `rootCmd` with Use, Short, Long, SilenceUsage, SilenceErrors
  - Include usage examples in Long description
  - Implement `Execute()` function with exit code handling
  - _Requirements: 1.1, 1.3, 12.8_

- [ ] 5.2 Implement global persistent flags
  - Add `--config` flag for custom config file path
  - Add `--verbose` / `-v` flag for debug output
  - Add `--quiet` / `-q` flag for suppressed output
  - Add `--no-color` flag for plain text output
  - Bind all flags to Viper
  - _Requirements: 1.5, 1.6, 1.7, 14.9_

- [ ] 5.3 Implement configuration initialization
  - Implement `initConfig()` function called via `cobra.OnInitialize`
  - Load config from custom path or default `~/.kdo/config.yaml`
  - Set up Viper with `KDO_` environment prefix
  - Enable `AutomaticEnv()` for environment variable binding
  - Read config file if exists (silent if not found)
  - Call `setDefaults()` for default values
  - _Requirements: 1.8, 1.9, 1.10, Property 1_

- [ ] 5.4 Implement error types
  - Create `internal/errors/errors.go`
  - Define sentinel errors: ErrDockerNotRunning, ErrContainerNotFound, ErrContainerNotRunning, ErrImageNotFound, ErrMissingAPIKey, ErrInvalidConfig, ErrContainerExists
  - Define `CommandError` struct with Command and Err fields
  - Define `DockerError` struct with Operation, Resource, Err fields
  - Define `ConfigError` struct with Key, Value, Message fields
  - _Requirements: Design Error Handling section_

- [ ] 5.5 Update main.go to use Cobra
  - Replace placeholder main.go with Cobra Execute() call
  - Remove old version printing code
  - _Requirements: 1.1_

---

## Phase 6: Command Implementation

- [ ] 6. CLI Commands Implementation
  - Implement all 11 commands with full functionality
  - _Requirements: 2-13_

### Install Command

- [ ] 6.1 Implement install command structure
  - Create `cmd/kdo/install.go`
  - Define `installCmd` with Use, Short, Long, Example, RunE
  - Add flags: `--dev`, `--version`, `--force`, `--quiet`
  - Register command in root.go init()
  - _Requirements: 2.1, 2.2, 2.3, 2.5, 2.9_

- [ ] 6.2 Implement install command logic
  - Validate Docker is running (show error if not)
  - Determine image name based on --dev flag
  - Check if image exists locally
  - If exists and not --force, prompt user or show message
  - Pull image with progress display (unless --quiet)
  - Display installed image version and size on success
  - _Requirements: 2.1, 2.4, 2.6, 2.7, 2.8, Property 16_

### Start Command

- [ ] 6.3 Implement start command structure
  - Create `cmd/kdo/start.go`
  - Define `startCmd` with Use, Short, Long, Example, RunE
  - Add flags: `--dev`, `--detach`/`-d`, `--api-key`, `--workdir`, `--name`
  - Register command in root.go init()
  - _Requirements: 3.1, 3.2, 3.3, 3.7, 3.8, 3.10_

- [ ] 6.4 Implement start command validation
  - Validate Docker is running
  - Check for OPENROUTER_API_KEY (env, config, or --api-key flag)
  - If missing, display MissingAPIKeyError
  - Warn if API key passed via command line (visible in process list)
  - Check if container with same name already exists
  - If running, offer to attach or stop
  - _Requirements: 3.6, 3.9, Property 4, Property 9, NFR Security 2_

- [ ] 6.5 Implement start command container creation
  - Build ContainerConfig with appropriate settings
  - Set container name: "kdo-dev" for dev mode, "kdo" for prod
  - Configure environment variables passthrough (OPENROUTER_API_KEY, OPENROUTER_MODEL, GITHUB_TOKEN, TAVILY_API_KEY)
  - Configure volume mounts for dev mode (defaults, cmd, internal, go.mod, go.sum, workspace, .kdo, .ssh:ro)
  - Create and start container
  - _Requirements: 3.4, 3.5, 3.11, Property 6, Property 7_

- [ ] 6.6 Implement start command output
  - If interactive mode, attach to container TTY
  - If detached mode, display container ID and attach instructions
  - Display success message with container info
  - _Requirements: 3.12, 3.13, 3.14_

### Stop Command

- [ ] 6.7 Implement stop command structure
  - Create `cmd/kdo/stop.go`
  - Define `stopCmd` with Use, Short, Long, Example, RunE
  - Add flags: `--force`/`-f`, `--timeout`, `--all`, `--name`, `--remove`/`--rm`
  - Register command in root.go init()
  - _Requirements: 4.1, 4.2, 4.3, 4.6, 4.7, 4.9_

- [ ] 6.8 Implement stop command logic
  - Validate Docker is running
  - List running KDO containers
  - If no containers running, display message
  - If multiple containers and no --name/--all, prompt for selection
  - Stop container(s) with timeout (default 10s)
  - If --force, use immediate termination
  - If --remove, remove container after stopping
  - Display confirmation message
  - _Requirements: 4.1, 4.4, 4.5, 4.6, 4.8, Property 8_

### Status Command

- [ ] 6.9 Implement status command structure
  - Create `cmd/kdo/status.go`
  - Define `statusCmd` with Use, Short, Long, Example, RunE
  - Add flags: `--json`, `--all`, `--watch`/`-w`
  - Register command in root.go init()
  - _Requirements: 5.1, 5.4, 5.6, 5.8_

- [ ] 6.10 Implement status command logic
  - Validate Docker is running
  - List KDO containers (include stopped if --all)
  - If no containers, suggest `kdo install` and `kdo start`
  - Build table with: Name, ID, Image, Status, Uptime, Mode
  - Render status badges for state
  - Render mode badges for dev/prod
  - If --json, output JSON format
  - If --watch, loop with refresh until interrupted
  - _Requirements: 5.2, 5.3, 5.5, 5.7, Property 20_

### Logs Command

- [ ] 6.11 Implement logs command structure
  - Create `cmd/kdo/logs.go`
  - Define `logsCmd` with Use, Short, Long, Example, RunE
  - Add flags: `--follow`/`-f`, `--tail`, `--since`, `--timestamps`/`-t`, `--name`
  - Register command in root.go init()
  - _Requirements: 6.1, 6.2, 6.3, 6.4, 6.5, 6.7_

- [ ] 6.12 Implement logs command logic
  - Validate Docker is running
  - Find running container (or most recent stopped if none running)
  - Get container logs with specified options
  - Stream logs to stdout
  - If --follow, continue streaming until interrupted
  - _Requirements: 6.1, 6.2, 6.6, Property 10_

### Exec Command

- [ ] 6.13 Implement exec command structure
  - Create `cmd/kdo/exec.go`
  - Define `execCmd` with Use, Short, Long, Example, RunE, Args
  - Add flags: `--workdir`, `--user`, `--no-tty`, `--name`
  - Register command in root.go init()
  - _Requirements: 7.1, 7.3, 7.4, 7.7_

- [ ] 6.14 Implement exec command logic
  - Validate Docker is running
  - Find running container
  - If no container running, display NoContainerRunningError
  - If no command provided, default to `/bin/bash`
  - Execute command with TTY (unless --no-tty)
  - Handle stdin/stdout/stderr
  - _Requirements: 7.1, 7.2, 7.5, 7.6, Property 11_

### Attach Command

- [ ] 6.15 Implement attach command structure
  - Create `cmd/kdo/attach.go`
  - Define `attachCmd` with Use, Short, Long, Example, RunE
  - Add flags: `--name`
  - Register command in root.go init()
  - _Requirements: 8.1, 8.2_

- [ ] 6.16 Implement attach command logic
  - Validate Docker is running
  - Find running container
  - If no container running, display NoContainerRunningError
  - Display detach instructions (Ctrl+P, Ctrl+Q)
  - Attach to container's primary process
  - Handle bidirectional I/O
  - _Requirements: 8.1, 8.3, 8.4, 8.5_

### Config Command

- [ ] 6.17 Implement config command structure
  - Create `cmd/kdo/config.go`
  - Define `configCmd` with Use, Short, Long
  - Define subcommands: list, get, set, unset, init, path
  - Register command and subcommands in root.go init()
  - _Requirements: 9.1-9.8_

- [ ] 6.18 Implement config list subcommand
  - List all configuration values
  - Show value source (default, file, env, flag)
  - Mask sensitive values (show only last 4 chars)
  - Render as styled table
  - _Requirements: 9.1_

- [ ] 6.19 Implement config get subcommand
  - Get single configuration value by key
  - Display value and source
  - Mask if sensitive
  - _Requirements: 9.2_

- [ ] 6.20 Implement config set subcommand
  - Validate key and value
  - Warn if setting sensitive value
  - Save to config file
  - Display confirmation
  - _Requirements: 9.3, 9.7, 9.8, Property 12_

- [ ] 6.21 Implement config unset subcommand
  - Remove key from config file
  - Display confirmation
  - _Requirements: 9.4_

- [ ] 6.22 Implement config init subcommand
  - Create ~/.kdo/ directory if needed
  - Create config.yaml with commented examples
  - Display path to created file
  - _Requirements: 9.5_

- [ ] 6.23 Implement config path subcommand
  - Display path to active config file
  - Indicate if file exists
  - _Requirements: 9.6_

### Version Command

- [ ] 6.24 Implement version command structure
  - Create `cmd/kdo/version.go`
  - Define `versionCmd` with Use, Short, Long, RunE
  - Add flags: `--short`, `--json`, `--check`
  - Register command in root.go init()
  - _Requirements: 10.1, 10.2, 10.3, 10.6_

- [ ] 6.25 Implement version command logic
  - Get version info from internal/version package
  - If --short, display only version number
  - If --json, output JSON format
  - If --check, check for updates (network call)
  - Otherwise, display full version info (version, commit, date, go version, platform)
  - If container running, also display container image version
  - _Requirements: 10.1, 10.2, 10.3, 10.4, 10.5, Property 18_

### Clean Command

- [ ] 6.26 Implement clean command structure
  - Create `cmd/kdo/clean.go`
  - Define `cleanCmd` with Use, Short, Long, Example, RunE
  - Add flags: `--images`, `--all`, `--force`, `--dry-run`
  - Register command in root.go init()
  - _Requirements: 11.1, 11.2, 11.3, 11.4, 11.6_

- [ ] 6.27 Implement clean command logic
  - Validate Docker is running
  - If --dry-run, only display what would be removed
  - List stopped KDO containers
  - If --all, include running containers (prompt for confirmation unless --force)
  - Remove containers
  - If --images, remove unused KDO images
  - Calculate and display disk space reclaimed
  - _Requirements: 11.1, 11.2, 11.3, 11.4, 11.5, Property 17_

### Completion Command

- [ ] 6.28 Implement completion command structure
  - Create `cmd/kdo/completion.go`
  - Define `completionCmd` with Use, Short, Long
  - Define subcommands: bash, zsh, fish, powershell
  - Register command in root.go init()
  - _Requirements: 13.1, 13.2, 13.3, 13.4_

- [ ] 6.29 Implement completion subcommands
  - Implement bash completion with installation instructions
  - Implement zsh completion with installation instructions
  - Implement fish completion with installation instructions
  - Implement powershell completion with installation instructions
  - Use Cobra's built-in completion generation
  - _Requirements: 13.5, 13.6, 13.7, Property 15_

---

## Phase 7: Testing

- [ ] 7. Testing Implementation
  - Implement unit, property, and integration tests for all components
  - _Requirements: Design Testing Strategy section_

### Unit Tests

- [ ] 7.1 Unit tests for configuration package
  - Create `internal/config/config_test.go`
  - Test config file path resolution
  - Test config directory creation
  - Test SaveConfig and RemoveConfig operations
  - Test file permissions (0600)
  - **Property 12: Config File Permissions**
  - **Validates: Requirements 15.3, 15.6, NFR Security 3**

- [ ] 7.2 Unit tests for configuration validation
  - Create `internal/config/validation_test.go`
  - Test ValidateConfig for all key types
  - Test IsSensitiveKey detection
  - Test invalid value rejection
  - **Validates: Requirements 9.7, 9.8**

- [ ] 7.3 Unit tests for UI styles
  - Create `internal/ui/styles_test.go`
  - Test ColorEnabled() with various terminal states
  - Test DisableColors() and EnableColors()
  - Test style application
  - **Property 14: Color Graceful Degradation**
  - **Validates: Requirements 14.8, 14.9**

- [ ] 7.4 Unit tests for UI error rendering
  - Create `internal/ui/errors_test.go`
  - Test RenderError output format
  - Test RenderSuccess, RenderWarning, RenderInfo
  - Test common error message functions
  - **Validates: Requirements 12.2, 14.12, 14.13**

- [ ] 7.5 Unit tests for UI table rendering
  - Create `internal/ui/table_test.go`
  - Test table creation and row addition
  - Test table rendering output
  - Test status and mode badge rendering
  - **Validates: Requirements 14.3, 14.4**

- [ ] 7.6 Unit tests for version package
  - Create `internal/version/version_test.go`
  - Test Get() returns valid Info
  - Test String() format
  - Test Short() returns version only
  - **Validates: Requirements 10.1, 10.2, 10.3**

- [ ] 7.7 Unit tests for command help text
  - Create `cmd/kdo/commands_test.go`
  - Test all commands have Use, Short, Long defined
  - Test all commands have examples in Long
  - Test all flags have descriptions
  - **Property 2: Help Text Completeness**
  - **Validates: Requirements 1.3, 1.4**

- [ ] 7.8 Unit tests for start command validation
  - Create `cmd/kdo/start_test.go`
  - Test API key requirement validation
  - Test container name generation (dev vs prod)
  - Test volume mount configuration for dev mode
  - **Property 4: API Key Requirement**
  - **Validates: Requirements 3.6**

- [ ] 7.9 Unit tests for exec command defaults
  - Create `cmd/kdo/exec_test.go`
  - Test default shell is /bin/bash when no command
  - Test command argument parsing
  - **Property 11: Exec Default Shell**
  - **Validates: Requirements 7.2**

- [ ] 7.10 Unit tests for clean command confirmation
  - Create `cmd/kdo/clean_test.go`
  - Test confirmation prompt logic for running containers
  - Test --force bypasses confirmation
  - Test --dry-run output
  - **Property 17: Clean Confirmation**
  - **Validates: Requirements 11.4**

- [ ] 7.11 Unit tests for completion generation
  - Create `cmd/kdo/completion_test.go`
  - Test bash completion script generation
  - Test zsh completion script generation
  - Test fish completion script generation
  - Test powershell completion script generation
  - **Property 15: Shell Completion Correctness**
  - **Validates: Requirements 13.1-13.5**

### Property Tests

- [ ] 7.12 Property tests for configuration precedence
  - Create `internal/config/config_property_test.go`
  - Generate random config keys and values
  - Test flag > env > file > default precedence
  - Use gopter for property-based testing
  - **Property 1: Configuration Precedence**
  - **Validates: Requirements 1.10**

- [ ] 7.13 Property tests for container name validation
  - Create `internal/docker/container_property_test.go`
  - Generate random container names
  - Validate against Docker naming rules
  - Test valid names accepted, invalid rejected
  - **Property 9: Container Name Uniqueness**
  - **Validates: Requirements 3.10**

- [ ] 7.14 Property tests for startup performance
  - Create `cmd/kdo/performance_property_test.go`
  - Run `kdo --help` multiple times
  - Measure execution time
  - Assert all executions complete within 100ms
  - **Property 19: Startup Performance**
  - **Validates: NFR Performance 1**

### Integration Tests

- [ ] 7.15 Integration tests for Docker client
  - Create `test/integration/docker_test.go`
  - Test Docker daemon connectivity
  - Test Ping() success and failure
  - Test IsDockerRunning() accuracy
  - **Property 3: Docker Daemon Validation**
  - **Validates: Requirements 12.1**

- [ ] 7.16 Integration tests for install command
  - Create `test/integration/install_test.go`
  - Test image pull success
  - Test image already exists handling
  - Test --force pull
  - Test progress display
  - **Property 16: Image Pull Progress**
  - **Validates: Requirements 2.1-2.8**

- [ ] 7.17 Integration tests for start command
  - Create `test/integration/start_test.go`
  - Test container creation with labels
  - Test volume mounts in dev mode
  - Test environment variable passthrough
  - Test container name uniqueness handling
  - **Property 5: Container Labeling**
  - **Property 6: Volume Mount Correctness**
  - **Property 7: Environment Variable Passthrough**
  - **Validates: Requirements 3.1-3.14**

- [ ] 7.18 Integration tests for stop command
  - Create `test/integration/stop_test.go`
  - Test graceful stop with timeout
  - Test force stop
  - Test stop non-existent container
  - **Property 8: Graceful Stop Timeout**
  - **Validates: Requirements 4.1-4.9**

- [ ] 7.19 Integration tests for status command
  - Create `test/integration/status_test.go`
  - Test status of running container
  - Test status of stopped container
  - Test mode detection (dev/prod)
  - Test JSON output format
  - **Property 20: Container Mode Detection**
  - **Validates: Requirements 5.1-5.8**

- [ ] 7.20 Integration tests for logs command
  - Create `test/integration/logs_test.go`
  - Test log retrieval
  - Test --tail option
  - Test --timestamps option
  - Test --follow streaming
  - **Property 10: Log Streaming Continuity**
  - **Validates: Requirements 6.1-6.7**

- [ ] 7.21 Integration tests for exit codes
  - Create `test/integration/exitcode_test.go`
  - Test exit code 0 for success
  - Test exit code 1 for general errors
  - Test exit code 2 for usage errors
  - **Property 13: Exit Code Semantics**
  - **Validates: Requirements 12.8**

---

## Phase 8: Polish and Verification

- [ ] 8. Documentation and Build Integration
  - Finalize documentation and build system updates
  - _Requirements: NFR Usability_

- [ ] 8.1 Update README with CLI usage
  - Add CLI command reference section
  - Add quick start examples
  - Add configuration documentation
  - Document environment variables
  - _Requirements: NFR Usability 2_

- [ ] 8.2 Add command examples to help text
  - Ensure all commands have practical examples
  - Include common use cases
  - Include flag combinations
  - _Requirements: NFR Usability 2_

- [ ] 8.3 Update goreleaser configuration
  - Ensure ldflags inject all version variables
  - Verify cross-platform builds work
  - Test release dry-run
  - _Requirements: Design Build Integration section_

- [ ] 8.4 Update CI workflow
  - Add integration test step (optional, gated)
  - Ensure unit tests cover new packages
  - Verify lint passes on all new code
  - _Requirements: AGENTS.md CI/CD section_

---

## Checkpoints

- [ ] Checkpoint A - Foundation Complete (after Phase 2)
  - Dependencies installed and go.mod updated
  - Package structure created
  - Version injection working
  - Configuration package functional
  - Run `mage build` successfully
  - Ask the user if questions arise

- [ ] Checkpoint B - Docker Client Complete (after Phase 3)
  - Docker client wrapper functional
  - All container operations implemented
  - All image operations implemented
  - Manual testing with Docker daemon
  - Ask the user if questions arise

- [ ] Checkpoint C - UI Complete (after Phase 4)
  - All Lip Gloss styles defined
  - Error rendering functional
  - Table rendering functional
  - Progress indicators working
  - Visual inspection of output
  - Ask the user if questions arise

- [ ] Checkpoint D - CLI Framework Complete (after Phase 5)
  - Root command functional
  - Global flags working
  - Configuration loading working
  - `kdo --help` displays correctly
  - Ask the user if questions arise

- [ ] Checkpoint E - Commands Complete (after Phase 6)
  - All 11 commands implemented
  - All commands have help text
  - Manual testing of each command
  - Error handling verified
  - Ask the user if questions arise

- [ ] Checkpoint F - Testing Complete (after Phase 7)
  - All unit tests passing: `mage test:unit`
  - All property tests passing: `mage test:property`
  - All integration tests passing: `mage test:integration`
  - Test coverage meets 80%+ for business logic
  - Ask the user if questions arise

- [ ] Checkpoint G - Final Verification
  - Full CI pipeline passes: `mage ci`
  - Documentation updated
  - Release dry-run successful: `mage release:dry`
  - Manual end-to-end testing complete
  - Ask the user if questions arise

---

## Notes

- All tasks are required for comprehensive implementation
- Each task references specific requirements for traceability
- Property tests validate universal correctness properties from design.md
- Integration tests require Docker daemon to be running
- Checkpoints ensure incremental validation and user feedback opportunities

## Estimated Timeline

- **Week 1**: Phase 1-2 (Foundation, Configuration) - Tasks 1.x, 2.x
- **Week 2**: Phase 3-4 (Docker Client, UI) - Tasks 3.x, 4.x
- **Week 3**: Phase 5-6.12 (CLI Framework, Core Commands) - Tasks 5.x, 6.1-6.12
- **Week 4**: Phase 6.13-6.29 (Remaining Commands) - Tasks 6.13-6.29
- **Week 5**: Phase 7 (Testing) - Tasks 7.x
- **Week 6**: Phase 8 (Polish, Verification) - Tasks 8.x

**Total: 6 weeks for complete implementation**

## Task Summary

| Phase | Tasks | Description |
|-------|-------|-------------|
| 1 | 1.1-1.4 | Foundation and Dependencies |
| 2 | 2.1-2.5 | Configuration Management |
| 3 | 3.1-3.10 | Docker Client Wrapper |
| 4 | 4.1-4.10 | UI Components |
| 5 | 5.1-5.5 | CLI Framework |
| 6 | 6.1-6.29 | Command Implementation |
| 7 | 7.1-7.21 | Testing |
| 8 | 8.1-8.4 | Polish and Verification |

**Total: 68 tasks across 8 phases**
