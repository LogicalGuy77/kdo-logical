# Requirements Document

## Introduction

This document defines the requirements for exposing OpenCode slash commands directly via the kdo CLI. Currently, users must enter the interactive TUI (`kdo start`) to execute slash commands like `/sdlc/prfaq` or `/dev/implement`. This feature enables direct CLI execution of these commands, supporting automation, scripting, and CI/CD integration without requiring interactive sessions.

## Glossary

- **KDO_CLI**: The kdo command-line interface that manages container lifecycle
- **OpenCode**: The AI-powered coding assistant running inside the KodeOps container
- **Slash_Command**: An OpenCode command prefixed with `/` (e.g., `/sdlc/prfaq`, `/dev/implement`)
- **Container**: The Docker container running OpenCode and KodeOps components
- **One_Shot_Mode**: Execution mode where a container starts, runs a command, and exits
- **Persistent_Mode**: Execution mode using an already-running container

## Requirements

### Requirement 1: SDLC Command Group

**User Story:** As a developer, I want to run SDLC commands from the CLI, so that I can automate ideation-to-backlog workflows without entering the TUI.

#### Acceptance Criteria

1. THE KDO_CLI SHALL provide a `sdlc` command group with subcommands: `prfaq`, `concept`, `persona`, `usecase`, `hla`, `hld`, `lld`, `roadmap`
2. WHEN a user runs `kdo sdlc prfaq <idea>`, THE KDO_CLI SHALL execute the `/sdlc/prfaq` Slash_Command with the provided idea as argument
3. WHEN a user runs `kdo sdlc concept <idea>`, THE KDO_CLI SHALL execute the `/sdlc/concept` Slash_Command with the provided idea as argument
4. WHEN a user runs `kdo sdlc persona <description>`, THE KDO_CLI SHALL execute the `/sdlc/persona` Slash_Command with the provided description as argument
5. WHEN a user runs `kdo sdlc usecase <description>`, THE KDO_CLI SHALL execute the `/sdlc/usecase` Slash_Command with the provided description as argument
6. WHEN a user runs `kdo sdlc hla`, THE KDO_CLI SHALL execute the `/sdlc/hla` Slash_Command
7. WHEN a user runs `kdo sdlc hld`, THE KDO_CLI SHALL execute the `/sdlc/hld` Slash_Command
8. WHEN a user runs `kdo sdlc lld`, THE KDO_CLI SHALL execute the `/sdlc/lld` Slash_Command
9. WHEN a user runs `kdo sdlc roadmap`, THE KDO_CLI SHALL execute the `/sdlc/roadmap` Slash_Command

### Requirement 2: Development Command Group

**User Story:** As a developer, I want to run development commands from the CLI, so that I can integrate task implementation into CI/CD pipelines.

#### Acceptance Criteria

1. THE KDO_CLI SHALL provide a `dev` command group with subcommands: `tasks`, `implement`, `implement-all`, `review`, `design`, `spec`, `feature`, `status`
2. WHEN a user runs `kdo dev tasks`, THE KDO_CLI SHALL execute the `/dev/tasks` Slash_Command
3. WHEN a user runs `kdo dev implement <task-id> <feature>`, THE KDO_CLI SHALL execute the `/dev/implement` Slash_Command with task ID and feature name as arguments
4. WHEN a user runs `kdo dev implement-all <feature>`, THE KDO_CLI SHALL execute the `/dev/implement-all` Slash_Command with the feature name as argument
5. WHEN a user runs `kdo dev review`, THE KDO_CLI SHALL execute the `/dev/review` Slash_Command
6. WHEN a user runs `kdo dev design <topic>`, THE KDO_CLI SHALL execute the `/dev/design` Slash_Command with the topic as argument
7. WHEN a user runs `kdo dev spec <feature>`, THE KDO_CLI SHALL execute the `/dev/spec` Slash_Command with the feature name as argument
8. WHEN a user runs `kdo dev feature <name>`, THE KDO_CLI SHALL execute the `/dev/feature` Slash_Command with the feature name as argument
9. WHEN a user runs `kdo dev status`, THE KDO_CLI SHALL execute the `/dev/status` Slash_Command

### Requirement 3: Reports Command Group

**User Story:** As a team lead, I want to generate business reports from the CLI, so that I can automate weekly/monthly/quarterly reporting.

#### Acceptance Criteria

1. THE KDO_CLI SHALL provide a `reports` command group with subcommands: `wbr`, `mbr`, `qbr`
2. WHEN a user runs `kdo reports wbr`, THE KDO_CLI SHALL execute the `/reports/wbr` Slash_Command
3. WHEN a user runs `kdo reports mbr`, THE KDO_CLI SHALL execute the `/reports/mbr` Slash_Command
4. WHEN a user runs `kdo reports qbr`, THE KDO_CLI SHALL execute the `/reports/qbr` Slash_Command

### Requirement 4: Container Management for Command Execution

**User Story:** As a developer, I want commands to automatically manage container lifecycle, so that I don't need to manually start/stop containers for one-off commands.

#### Acceptance Criteria

1. THE KDO_CLI SHALL enforce a maximum of one KodeOps Container running at any time (singleton pattern)
2. WHEN a Container is already running AND a user executes a direct CLI command, THE KDO_CLI SHALL use the existing Container for execution via `docker exec`
3. WHEN no Container is running AND a user executes a direct CLI command, THE KDO_CLI SHALL start a Container, execute the command, and stop the Container after completion (One_Shot_Mode)
4. WHEN the `--no-stop` flag is provided, THE KDO_CLI SHALL leave the Container running after command completion for subsequent commands
5. WHEN the `--container` flag is provided with a container name, THE KDO_CLI SHALL use the specified Container for execution
6. IF the specified Container does not exist, THEN THE KDO_CLI SHALL return an error with a helpful message
7. THE KDO_CLI SHALL display a message indicating whether it is using an existing Container or starting a new one
8. IF a user attempts to start a new Container while one is already running, THEN THE KDO_CLI SHALL use the existing Container instead of creating a new one

### Requirement 5: Output Handling

**User Story:** As a developer, I want to control command output format, so that I can integrate with other tools and scripts.

#### Acceptance Criteria

1. THE KDO_CLI SHALL stream command output to stdout in real-time by default
2. WHEN the `--output` flag is provided with a file path, THE KDO_CLI SHALL write command output to the specified file
3. WHEN the `--format json` flag is provided, THE KDO_CLI SHALL output results in JSON format
4. WHEN the `--quiet` flag is provided, THE KDO_CLI SHALL suppress progress messages and only output final results
5. THE KDO_CLI SHALL write error messages to stderr

### Requirement 6: Environment and Configuration

**User Story:** As a developer, I want commands to respect environment configuration, so that API keys and settings work consistently.

#### Acceptance Criteria

1. THE KDO_CLI SHALL require OPENROUTER_API_KEY environment variable for command execution
2. IF OPENROUTER_API_KEY is not set, THEN THE KDO_CLI SHALL return an error with instructions to set the key
3. WHEN GITHUB_TOKEN is set, THE KDO_CLI SHALL pass it to the Container for GitHub integration
4. WHEN TAVILY_API_KEY is set, THE KDO_CLI SHALL pass it to the Container for web search capabilities
5. THE KDO_CLI SHALL respect the `--workdir` flag to specify the workspace directory

### Requirement 7: Session Management

**User Story:** As a developer, I want to continue previous sessions, so that I can build on prior context.

#### Acceptance Criteria

1. WHEN the `--continue` flag is provided, THE KDO_CLI SHALL continue the most recent OpenCode session
2. WHEN the `--session` flag is provided with a session ID, THE KDO_CLI SHALL continue the specified session
3. THE KDO_CLI SHALL display the session ID after command completion for future reference

### Requirement 8: Error Handling

**User Story:** As a developer, I want clear error messages, so that I can quickly diagnose and fix issues.

#### Acceptance Criteria

1. IF Docker is not running, THEN THE KDO_CLI SHALL return an error indicating Docker must be started
2. IF the KodeOps image is not installed, THEN THE KDO_CLI SHALL return an error suggesting `kdo install`
3. IF command execution fails, THEN THE KDO_CLI SHALL return a non-zero exit code
4. IF command execution fails, THEN THE KDO_CLI SHALL display the error message from OpenCode
5. WHEN the `--verbose` flag is provided, THE KDO_CLI SHALL display detailed execution information

### Requirement 9: Help and Documentation

**User Story:** As a developer, I want comprehensive help documentation, so that I can discover and learn available commands.

#### Acceptance Criteria

1. WHEN a user runs `kdo sdlc --help`, THE KDO_CLI SHALL display all available SDLC subcommands with descriptions
2. WHEN a user runs `kdo dev --help`, THE KDO_CLI SHALL display all available development subcommands with descriptions
3. WHEN a user runs `kdo reports --help`, THE KDO_CLI SHALL display all available report subcommands with descriptions
4. WHEN a user runs `kdo <group> <command> --help`, THE KDO_CLI SHALL display usage, arguments, and flags for that command
5. THE KDO_CLI SHALL provide shell completion for all command groups and subcommands
6. THE KDO_CLI SHALL update docs/USERGUIDE.md to document all direct CLI commands with examples
