# Requirements Document: KDO Container Lifecycle CLI

## Introduction

KodeOps (`kdo`) is an AI-powered SDLC automation platform built on OpenCode that runs inside a Docker container. Currently, the `kdo` binary is a minimal placeholder that only prints a version message. The container lifecycle management (building, starting, stopping, and interacting with the kdo container) is handled entirely through Mage build targets (`mage dev:start`, `mage docker:build`, etc.), which requires developers to have Mage installed and understand the build system internals.

This specification defines the requirements for transforming the `kdo` binary into a full-featured CLI that manages the complete lifecycle of the kdo Docker container. The CLI will support both development mode (with hot-reloading and volume mounts) and production mode (self-contained container), providing an intuitive interface for users who may not be familiar with Docker commands or the Mage build system. The CLI will use Cobra for command structure and Viper for configuration management, following established patterns from tools like `docker-compose` and `kubectl`.

The kdo CLI will serve as the primary user interface for interacting with KodeOps, abstracting away the complexity of Docker commands, environment variable management, and container configuration. Users will be able to install the kdo container, start it in different modes, stop running containers, check status, and execute commands inside the container - all through a consistent, well-documented command-line interface with comprehensive help text.

This feature is critical for user adoption because it eliminates the need for users to understand Docker internals or the Mage build system. A developer should be able to run `kdo install`, `kdo start`, and immediately begin using KodeOps without any additional setup beyond having Docker installed and an OpenRouter API key configured.

## Glossary

- **KDO_Binary**: The compiled Go executable (`kdo`) that serves as the command-line interface for managing the KodeOps Docker container lifecycle.

- **KDO_Container**: The Docker container running the KodeOps platform, which includes OpenCode, pre-installed MCP servers, and the kdo MCP server.

- **Development_Mode**: A container execution mode where the local repository is mounted into the container, enabling hot-reloading of markdown-based OpenCode components (agents, commands, skills) without rebuilding.

- **Production_Mode**: A container execution mode where the container runs self-contained with all components baked into the image, suitable for end-users who don't need to modify components.

- **Container_Lifecycle**: The complete set of operations for managing a Docker container: pulling/building images, creating containers, starting, stopping, removing, and querying status.

- **Cobra**: A Go library for creating powerful CLI applications with support for subcommands, flags, and automatic help generation.

- **Viper**: A Go library for application configuration that supports reading from config files, environment variables, and command-line flags with automatic binding.

- **Config_File**: A YAML or JSON file (typically `~/.kdo/config.yaml`) that stores persistent configuration settings for the kdo CLI.

- **Environment_Variable_Binding**: The mechanism by which Viper automatically reads configuration values from environment variables, following a naming convention (e.g., `KDO_API_KEY` maps to `api-key`).

- **Interactive_Mode**: Container execution with TTY allocation (`-it` flags), allowing the user to interact with the OpenCode TUI directly.

- **Detached_Mode**: Container execution in the background (`-d` flag), allowing the container to run without blocking the terminal.

- **Container_Image**: The Docker image (`ghcr.io/actualyze-ai/kdo` for production, `ghcr.io/actualyze-ai/kdo-dev` for development) that contains the KodeOps platform.

- **Volume_Mount**: A Docker mechanism for mapping host directories into the container filesystem, enabling file sharing and hot-reloading in Development_Mode.

- **Entrypoint_Script**: The shell script (`/entrypoint.sh`) inside the container that validates environment variables and generates OpenCode configuration at runtime.

## Requirements

### Requirement 1: CLI Framework Setup with Cobra and Viper

**User Story:** As a developer, I want the kdo binary to use Cobra and Viper for CLI structure and configuration, so that I have a professional, maintainable CLI with automatic help generation and flexible configuration options.

#### Acceptance Criteria

1. THE KDO_Binary SHALL use Cobra as the command framework for defining commands, subcommands, and flags.

2. THE KDO_Binary SHALL use Viper for configuration management, supporting config files, environment variables, and command-line flags.

3. WHEN a user runs `kdo --help`, THE System SHALL display a formatted help message showing all available commands with descriptions.

4. WHEN a user runs `kdo <command> --help`, THE System SHALL display detailed help for that specific command including all flags and usage examples.

5. THE KDO_Binary SHALL support a global `--config` flag to specify an alternative Config_File path.

6. THE KDO_Binary SHALL support a global `--verbose` or `-v` flag to enable verbose output for debugging.

7. THE KDO_Binary SHALL support a global `--quiet` or `-q` flag to suppress non-essential output.

8. THE KDO_Binary SHALL read configuration from `~/.kdo/config.yaml` by default if the file exists.

9. THE KDO_Binary SHALL support Environment_Variable_Binding with the prefix `KDO_` (e.g., `KDO_API_KEY` maps to the `api-key` config value).

10. WHEN configuration values are specified in multiple sources, THE System SHALL apply precedence: command-line flags > environment variables > config file > defaults.

### Requirement 2: Install Command

**User Story:** As a user, I want to run `kdo install` to download and prepare the kdo container image, so that I can set up KodeOps without knowing Docker commands.

#### Acceptance Criteria

1. WHEN a user runs `kdo install`, THE System SHALL pull the latest production Container_Image from `ghcr.io/actualyze-ai/kdo`.

2. WHEN a user runs `kdo install --dev`, THE System SHALL pull the latest development Container_Image from `ghcr.io/actualyze-ai/kdo-dev`.

3. WHEN a user runs `kdo install --version <tag>`, THE System SHALL pull the specified version tag of the Container_Image.

4. WHEN the Container_Image is already present locally, THE System SHALL display a message indicating the image exists and offer to pull the latest version.

5. WHEN a user runs `kdo install --force`, THE System SHALL pull the Container_Image even if it already exists locally.

6. WHEN the pull operation fails, THE System SHALL display a clear error message with troubleshooting suggestions (e.g., check Docker daemon, check network).

7. THE `kdo install` command SHALL display progress information during the image pull operation.

8. WHEN the pull operation completes successfully, THE System SHALL display the installed image version and size.

9. THE `kdo install` command SHALL support a `--quiet` flag to suppress progress output (useful for scripts).

### Requirement 3: Start Command

**User Story:** As a user, I want to run `kdo start` to launch the kdo container in either development or production mode, so that I can begin using KodeOps immediately.

#### Acceptance Criteria

1. WHEN a user runs `kdo start`, THE System SHALL start the KDO_Container in Production_Mode with Interactive_Mode enabled by default.

2. WHEN a user runs `kdo start --dev`, THE System SHALL start the KDO_Container in Development_Mode with appropriate Volume_Mounts for hot-reloading.

3. WHEN a user runs `kdo start --detach` or `kdo start -d`, THE System SHALL start the KDO_Container in Detached_Mode.

4. WHEN starting in Development_Mode, THE System SHALL mount the following directories:
   - `./defaults` to `/root/.opencode`
   - `./cmd` to `/app/cmd`
   - `./internal` to `/app/internal`
   - `./go.mod` and `./go.sum` to `/app/`
   - Current directory to `/workspace`
   - `~/.kdo` to `/root/.kdo`
   - `~/.ssh` (read-only) to `/root/.ssh`

5. WHEN starting the container, THE System SHALL pass the following environment variables if set: `OPENROUTER_API_KEY`, `OPENROUTER_MODEL`, `GITHUB_TOKEN`, `TAVILY_API_KEY`.

6. WHEN `OPENROUTER_API_KEY` is not set, THE System SHALL display an error message with instructions for obtaining and setting the API key.

7. WHEN a user runs `kdo start --api-key <key>`, THE System SHALL use the provided API key instead of the environment variable.

8. WHEN a user runs `kdo start --workdir <path>`, THE System SHALL mount the specified path as `/workspace` in the container.

9. WHEN a KDO_Container is already running, THE System SHALL display a message indicating a container is already running and provide options to attach or stop it.

10. WHEN a user runs `kdo start --name <name>`, THE System SHALL use the specified name for the container instead of the default.

11. THE System SHALL use `kdo-dev` as the default container name in Development_Mode and `kdo` in Production_Mode.

12. WHEN the container starts successfully, THE System SHALL display the container ID and connection information.

13. WHEN starting in Interactive_Mode, THE System SHALL attach to the container's TTY and display the OpenCode TUI.

14. WHEN starting in Detached_Mode, THE System SHALL display instructions for attaching to the container later.

### Requirement 4: Stop Command

**User Story:** As a user, I want to run `kdo stop` to gracefully stop the running kdo container, so that I can cleanly shut down KodeOps.

#### Acceptance Criteria

1. WHEN a user runs `kdo stop`, THE System SHALL gracefully stop the running KDO_Container.

2. WHEN a user runs `kdo stop --force` or `kdo stop -f`, THE System SHALL forcefully terminate the KDO_Container immediately.

3. WHEN a user runs `kdo stop --timeout <seconds>`, THE System SHALL wait the specified number of seconds before forcefully stopping.

4. THE System SHALL use a default timeout of 10 seconds for graceful shutdown.

5. WHEN no KDO_Container is running, THE System SHALL display a message indicating no container is running.

6. WHEN multiple KDO_Containers are running, THE System SHALL display a list and prompt the user to select which to stop, or stop all if `--all` flag is provided.

7. WHEN a user runs `kdo stop --name <name>`, THE System SHALL stop only the container with the specified name.

8. WHEN the container stops successfully, THE System SHALL display a confirmation message with the container name.

9. WHEN a user runs `kdo stop --remove` or `kdo stop --rm`, THE System SHALL remove the container after stopping it.

### Requirement 5: Status Command

**User Story:** As a user, I want to run `kdo status` to see the current state of kdo containers, so that I can understand what is running and its health.

#### Acceptance Criteria

1. WHEN a user runs `kdo status`, THE System SHALL display the status of all KDO_Containers (running, stopped, or none).

2. THE status output SHALL include: container name, container ID (short), image version, status (running/stopped/exited), uptime, and ports.

3. WHEN a KDO_Container is running, THE System SHALL display resource usage (CPU, memory) if available.

4. WHEN a user runs `kdo status --json`, THE System SHALL output the status information in JSON format for scripting.

5. WHEN no KDO_Containers exist, THE System SHALL display a message suggesting to run `kdo install` and `kdo start`.

6. WHEN a user runs `kdo status --all`, THE System SHALL include stopped/exited containers in the output.

7. THE System SHALL indicate whether the container is running in Development_Mode or Production_Mode.

8. WHEN a user runs `kdo status --watch` or `kdo status -w`, THE System SHALL continuously update the status display until interrupted.

### Requirement 6: Logs Command

**User Story:** As a user, I want to run `kdo logs` to view the container logs, so that I can troubleshoot issues and monitor activity.

#### Acceptance Criteria

1. WHEN a user runs `kdo logs`, THE System SHALL display the logs from the running KDO_Container.

2. WHEN a user runs `kdo logs --follow` or `kdo logs -f`, THE System SHALL stream logs continuously until interrupted.

3. WHEN a user runs `kdo logs --tail <n>`, THE System SHALL display only the last n lines of logs.

4. WHEN a user runs `kdo logs --since <duration>`, THE System SHALL display logs from the specified duration (e.g., `10m`, `1h`, `2d`).

5. WHEN a user runs `kdo logs --timestamps` or `kdo logs -t`, THE System SHALL include timestamps in the log output.

6. WHEN no KDO_Container is running, THE System SHALL display logs from the most recently stopped container if available.

7. WHEN a user runs `kdo logs --name <name>`, THE System SHALL display logs from the specified container.

### Requirement 7: Exec Command

**User Story:** As a user, I want to run `kdo exec <command>` to execute commands inside the running container, so that I can interact with the container environment.

#### Acceptance Criteria

1. WHEN a user runs `kdo exec <command>`, THE System SHALL execute the specified command inside the running KDO_Container.

2. WHEN a user runs `kdo exec` without a command, THE System SHALL start an interactive shell (`/bin/bash`) inside the container.

3. WHEN a user runs `kdo exec --workdir <path> <command>`, THE System SHALL execute the command in the specified working directory.

4. WHEN a user runs `kdo exec --user <user> <command>`, THE System SHALL execute the command as the specified user.

5. WHEN no KDO_Container is running, THE System SHALL display an error message suggesting to run `kdo start` first.

6. THE `kdo exec` command SHALL allocate a TTY by default for interactive commands.

7. WHEN a user runs `kdo exec --no-tty <command>`, THE System SHALL execute without TTY allocation (useful for piping).

### Requirement 8: Attach Command

**User Story:** As a user, I want to run `kdo attach` to connect to a running container's terminal, so that I can interact with the OpenCode TUI in a detached container.

#### Acceptance Criteria

1. WHEN a user runs `kdo attach`, THE System SHALL attach to the running KDO_Container's primary process (OpenCode TUI).

2. WHEN a user runs `kdo attach --name <name>`, THE System SHALL attach to the specified container.

3. WHEN no KDO_Container is running, THE System SHALL display an error message suggesting to run `kdo start` first.

4. THE System SHALL display instructions for detaching from the container (typically Ctrl+P, Ctrl+Q).

5. WHEN the user detaches, THE System SHALL leave the container running in the background.

### Requirement 9: Config Command

**User Story:** As a user, I want to run `kdo config` to view and modify configuration settings, so that I can customize kdo behavior without editing files manually.

#### Acceptance Criteria

1. WHEN a user runs `kdo config list`, THE System SHALL display all current configuration values and their sources (default, file, env, flag).

2. WHEN a user runs `kdo config get <key>`, THE System SHALL display the value of the specified configuration key.

3. WHEN a user runs `kdo config set <key> <value>`, THE System SHALL save the configuration value to the Config_File.

4. WHEN a user runs `kdo config unset <key>`, THE System SHALL remove the configuration key from the Config_File.

5. WHEN a user runs `kdo config init`, THE System SHALL create a default Config_File at `~/.kdo/config.yaml` with commented examples.

6. WHEN a user runs `kdo config path`, THE System SHALL display the path to the active Config_File.

7. THE `kdo config set` command SHALL validate configuration values before saving (e.g., valid image names, valid paths).

8. WHEN setting sensitive values like API keys, THE System SHALL warn the user about storing secrets in config files.

### Requirement 10: Version Command

**User Story:** As a user, I want to run `kdo version` to see version information, so that I can verify my installation and report issues accurately.

#### Acceptance Criteria

1. WHEN a user runs `kdo version`, THE System SHALL display the kdo CLI version, build date, and git commit hash.

2. WHEN a user runs `kdo version --short`, THE System SHALL display only the version number.

3. WHEN a user runs `kdo version --json`, THE System SHALL output version information in JSON format.

4. THE version output SHALL include the Go version used to compile the binary.

5. WHEN a KDO_Container is running, THE System SHALL also display the container image version.

6. WHEN a user runs `kdo version --check`, THE System SHALL check for available updates and display if a newer version exists.

### Requirement 11: Clean Command

**User Story:** As a user, I want to run `kdo clean` to remove stopped containers and unused images, so that I can reclaim disk space.

#### Acceptance Criteria

1. WHEN a user runs `kdo clean`, THE System SHALL remove all stopped KDO_Containers.

2. WHEN a user runs `kdo clean --images`, THE System SHALL also remove unused KDO Container_Images.

3. WHEN a user runs `kdo clean --all`, THE System SHALL remove all KDO_Containers (including running) and all KDO images.

4. BEFORE removing running containers, THE System SHALL prompt for confirmation unless `--force` flag is provided.

5. THE System SHALL display the amount of disk space reclaimed after cleanup.

6. WHEN a user runs `kdo clean --dry-run`, THE System SHALL display what would be removed without actually removing anything.

### Requirement 12: Error Handling and User Feedback

**User Story:** As a user, I want clear error messages and helpful suggestions, so that I can troubleshoot issues without external documentation.

#### Acceptance Criteria

1. WHEN Docker is not installed or not running, THE System SHALL display a clear error message with installation instructions.

2. WHEN a command fails, THE System SHALL display the error message, possible causes, and suggested remediation steps.

3. WHEN a required environment variable is missing, THE System SHALL display which variable is missing and how to set it.

4. WHEN a command requires a running container but none exists, THE System SHALL suggest running `kdo start`.

5. WHEN a command requires an installed image but none exists, THE System SHALL suggest running `kdo install`.

6. THE System SHALL use Lip Gloss styled output (when terminal supports it) to provide beautiful, consistent formatting including:
   - Colored text to distinguish errors (red), warnings (yellow), and success (green)
   - Bordered tables for status displays and configuration listings
   - Styled headers and section dividers for improved readability
   - Progress indicators with consistent visual styling
   - Proper padding and alignment for structured output

7. WHEN the `--verbose` flag is set, THE System SHALL display additional debugging information including Docker commands being executed.

8. THE System SHALL exit with appropriate exit codes: 0 for success, 1 for general errors, 2 for usage errors.

### Requirement 13: Shell Completion

**User Story:** As a user, I want shell completion for kdo commands, so that I can work more efficiently in the terminal.

#### Acceptance Criteria

1. WHEN a user runs `kdo completion bash`, THE System SHALL output bash completion script.

2. WHEN a user runs `kdo completion zsh`, THE System SHALL output zsh completion script.

3. WHEN a user runs `kdo completion fish`, THE System SHALL output fish completion script.

4. WHEN a user runs `kdo completion powershell`, THE System SHALL output PowerShell completion script.

5. THE completion scripts SHALL provide completions for all commands, subcommands, and flags.

6. THE completion scripts SHALL provide dynamic completions for container names when applicable.

7. THE `kdo completion` command SHALL include instructions for installing the completion script in each shell.

### Requirement 14: Beautiful Terminal Output with Lip Gloss

**User Story:** As a user, I want the kdo CLI to have beautiful, well-formatted terminal output, so that information is easy to read and the tool feels professional and polished.

#### Acceptance Criteria

1. THE System SHALL use Lip Gloss (`github.com/charmbracelet/lipgloss`) for all terminal styling and formatting.

2. THE System SHALL define a consistent color palette:
   - Success/positive states: Green (#00FF00 or similar)
   - Errors/failures: Red (#FF0000 or similar)
   - Warnings/caution: Yellow/Orange (#FFAA00 or similar)
   - Info/neutral: Cyan/Blue (#00AAFF or similar)
   - Muted/secondary: Gray (#888888 or similar)

3. WHEN displaying tabular data (e.g., `kdo status`, `kdo config list`), THE System SHALL render bordered tables with:
   - Clear column headers with distinct styling
   - Proper column alignment (left for text, right for numbers)
   - Consistent padding and spacing
   - Optional row alternation for readability

4. WHEN displaying container status, THE System SHALL use styled status badges:
   - Running: Green background with white text
   - Stopped: Gray background with white text
   - Error/Exited: Red background with white text

5. WHEN displaying command headers or section titles, THE System SHALL use bold, styled headers with consistent formatting.

6. WHEN displaying progress information (e.g., image pull), THE System SHALL use styled progress indicators with:
   - Clear percentage or step indicators
   - Consistent visual styling matching the overall theme

7. WHEN displaying help text, THE System SHALL use styled formatting to distinguish:
   - Command names (bold or highlighted)
   - Flags and options (distinct color)
   - Descriptions (normal text)
   - Examples (code-style formatting)

8. THE System SHALL gracefully degrade to plain text when terminal does not support colors (e.g., piped output, CI environments).

9. WHEN the `--no-color` flag is provided, THE System SHALL disable all Lip Gloss styling and output plain text.

10. THE System SHALL detect terminal width and adjust table layouts accordingly, wrapping or truncating content as needed.

11. THE System SHALL define reusable Lip Gloss styles in a central location for consistency across all commands.

12. WHEN displaying errors, THE System SHALL use a distinct error box style with:
    - Red border or background
    - Clear error icon or prefix (✗ or similar)
    - The error message with proper wrapping
    - Suggested remediation steps in a visually distinct sub-section

13. WHEN displaying success messages, THE System SHALL use a styled success indicator:
    - Green checkmark (✓) prefix
    - Brief success message
    - Any relevant follow-up information

### Requirement 15: Configuration File Structure

**User Story:** As a user, I want a well-structured configuration file, so that I can persistently customize kdo behavior.

#### Acceptance Criteria

1. THE Config_File SHALL be in YAML format at `~/.kdo/config.yaml`.

2. THE Config_File SHALL support the following configuration keys:
   - `api-key`: OpenRouter API key (string)
   - `model`: Default OpenRouter model (string)
   - `github-token`: GitHub personal access token (string)
   - `tavily-api-key`: Tavily API key for web search (string)
   - `default-mode`: Default start mode, "dev" or "prod" (string, default: "prod")
   - `image`: Custom container image (string)
   - `image-tag`: Container image tag (string, default: "latest")
   - `workdir`: Default workspace directory (string)
   - `container-name`: Default container name (string)
   - `verbose`: Enable verbose output by default (boolean, default: false)

3. THE System SHALL create the `~/.kdo/` directory if it does not exist when writing configuration.

4. THE Config_File SHALL support comments for documentation.

5. WHEN a Config_File contains invalid YAML, THE System SHALL display a clear parsing error with line number.

6. THE System SHALL NOT store API keys in the Config_File by default; instead, it SHALL recommend using environment variables for sensitive values.

## Non-Functional Requirements

### Usability

1. THE KDO_Binary SHALL provide consistent command structure following CLI conventions (verb-noun pattern).

2. THE help text SHALL include practical examples for each command.

3. THE System SHALL provide meaningful progress indicators for long-running operations.

4. THE System SHALL support both long (`--verbose`) and short (`-v`) flag formats for common options.

### Performance

1. THE KDO_Binary SHALL start and display help within 100 milliseconds.

2. THE System SHALL not perform network operations unless explicitly required by the command.

3. THE System SHALL cache container status information to avoid repeated Docker API calls within a single command.

### Compatibility

1. THE KDO_Binary SHALL work on Linux (amd64, arm64), macOS (amd64, arm64), and Windows (amd64).

2. THE System SHALL work with Docker Engine 20.10+ and Docker Desktop.

3. THE System SHALL gracefully handle both Docker and Podman container runtimes.

### Security

1. THE System SHALL NOT log or display API keys in verbose output.

2. THE System SHALL warn users when API keys are passed via command-line flags (visible in process list).

3. THE System SHALL set restrictive permissions (0600) on the Config_File if it contains sensitive values.

## Success Metrics

| Metric | Target | Measurement |
|--------|--------|-------------|
| Commands implemented | 11 | Count of working commands (install, start, stop, status, logs, exec, attach, config, version, clean, completion) |
| Help coverage | 100% | All commands have --help with examples |
| Config sources | 3 | Supports flags, env vars, and config file |
| Shell completions | 4 | Bash, Zsh, Fish, PowerShell |
| Error messages | Actionable | All errors include remediation suggestions |
| Time to first use | < 5 min | From `kdo install` to working TUI |
| Zero Docker knowledge | Yes | User never needs to run docker commands directly |
| Visual consistency | 100% | All output uses Lip Gloss styling with unified color palette |
| Terminal compatibility | 100% | Graceful degradation on non-color terminals |

## Dependencies

- **Cobra**: `github.com/spf13/cobra` - CLI framework
- **Viper**: `github.com/spf13/viper` - Configuration management
- **Docker SDK**: `github.com/docker/docker/client` - Docker API interaction
- **Lip Gloss**: `github.com/charmbracelet/lipgloss` - Beautiful terminal styling, borders, tables, and colored output

## Out of Scope

The following are explicitly out of scope for this specification:

1. MCP server implementation (separate specification)
2. OpenCode component development (agents, commands, skills)
3. CI/CD integration for the kdo binary
4. Remote container management (only local Docker)
5. Container orchestration (Kubernetes, Swarm)
6. Multi-container deployments
