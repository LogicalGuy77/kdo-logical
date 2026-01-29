# Requirements Document

## Introduction

This document specifies the requirements for transforming KodeOps (kdo) from a container-first architecture to a native binary architecture. The new architecture eliminates Docker dependency by running OpenCode natively as a subprocess, with kdo detecting existing OpenCode installations and managing configuration and lifecycle. This simplifies deployment, reduces system requirements, and improves startup performance while maintaining all existing SDLC automation capabilities.

**Important**: kdo does NOT install OpenCode. Users must install OpenCode separately from https://github.com/sst/opencode before using kdo.

## Glossary

- **KDO**: The KodeOps CLI binary that detects OpenCode and manages configuration and lifecycle
- **OpenCode**: The AI-powered coding assistant that kdo wraps and manages (installed separately by user)
- **OpenCode_Binary**: The native OpenCode executable installed by the user from https://github.com/sst/opencode
- **Global_Config**: The ~/.kdo/ directory containing user-wide OpenCode configuration in OpenCode directory format
- **Workspace_Config**: The .kdo/ directory in the current workspace containing project-specific OpenCode configuration
- **MCP_Server**: Model Context Protocol server providing tool capabilities to OpenCode
- **Workspace**: The user's project directory where OpenCode operates

## Requirements

### Requirement 1: OpenCode Binary Detection

**User Story:** As a developer, I want kdo to detect my existing OpenCode installation, so that I can use KodeOps with my pre-installed OpenCode.

#### Acceptance Criteria

1. WHEN kdo starts, THE KDO SHALL detect if OpenCode_Binary is installed at the standard location (~/.opencode/bin/opencode)
2. WHEN OpenCode_Binary is not installed, THE KDO SHALL return a descriptive error directing the user to install OpenCode from https://github.com/sst/opencode
3. WHEN OpenCode_Binary is installed, THE KDO SHALL verify the binary is executable
4. THE KDO SHALL NOT download, install, or update OpenCode_Binary - this is the user's responsibility
5. THE KDO SHALL support detecting OpenCode at platform-appropriate locations (~/.opencode/bin/opencode on Unix, %APPDATA%\opencode\bin\opencode.exe on Windows)

### Requirement 2: OpenCode Lifecycle Management

**User Story:** As a developer, I want kdo to start OpenCode as an interactive TUI, so that I can interact with the AI assistant seamlessly.

#### Acceptance Criteria

1. WHEN the user runs `kdo start`, THE KDO SHALL launch OpenCode_Binary as an interactive TUI subprocess
2. WHEN starting OpenCode, THE KDO SHALL configure OpenCode to use Global_Config merged with Workspace_Config
3. WHEN the user exits the OpenCode TUI, THE KDO SHALL exit as well
4. IF OpenCode process crashes unexpectedly, THEN THE KDO SHALL detect the failure and report it to the user with exit code
5. THE KDO SHALL allow multiple independent kdo sessions to run in different directories simultaneously
6. THE KDO SHALL pass through terminal signals (SIGINT, SIGTERM) to the OpenCode subprocess

### Requirement 3: Configuration Directory Management

**User Story:** As a developer, I want kdo to manage configuration directories with agents, commands, skills, and MCP settings using OpenCode's native directory format, so that OpenCode has access to KodeOps capabilities.

#### Acceptance Criteria

1. THE KDO SHALL use OpenCode's native directory format for both Global_Config (~/.kdo/) and Workspace_Config (.kdo/)
2. WHEN kdo is first installed, THE KDO SHALL create Global_Config with default KodeOps components (agents, commands, skills, templates)
3. WHEN starting OpenCode, THE KDO SHALL apply configuration precedence: Global_Config first, then Workspace_Config overrides
4. THE KDO SHALL support user customization by allowing components in Workspace_Config to override Global_Config
5. WHEN Global_Config is missing or corrupted, THE KDO SHALL offer to reinitialize it with defaults via `kdo doctor`
6. THE KDO SHALL preserve user modifications in Workspace_Config when updating Global_Config defaults

### Requirement 4: MCP Server Configuration

**User Story:** As a developer, I want kdo to configure MCP servers for OpenCode, so that I have access to GitHub, memory, search, and other tool capabilities.

#### Acceptance Criteria

1. THE KDO SHALL generate an MCP configuration file (mcp.json or equivalent) for OpenCode
2. WHEN MCP servers require API keys, THE KDO SHALL read them from environment variables
3. THE KDO SHALL support enabling/disabling individual MCP servers via configuration
4. IF an MCP server fails to start, THEN THE KDO SHALL log the error and continue with remaining servers
5. THE KDO SHALL support the following MCP servers: GitHub, Memory, Context7, Tavily, AWS Docs
6. WHEN environment variables for optional MCP servers are missing, THE KDO SHALL disable those servers gracefully

### Requirement 5: CLI Command Simplification

**User Story:** As a developer, I want a simplified CLI that focuses on essential commands, so that I can use KodeOps without Docker-specific complexity.

#### Acceptance Criteria

1. THE KDO SHALL provide `start` command to launch OpenCode interactive TUI with KodeOps configuration
2. THE KDO SHALL provide `status` command to show OpenCode installation status and configuration paths
3. THE KDO SHALL provide `config` command to manage KDO configuration
4. THE KDO SHALL provide `doctor` command to diagnose installation and configuration issues
5. THE KDO SHALL provide `version` command to show kdo and OpenCode versions
6. THE KDO SHALL remove Docker-specific commands: attach, logs, exec, clean, uninstall (container cleanup)
7. THE KDO SHALL NOT provide an install command - OpenCode must be installed separately from https://github.com/sst/opencode

### Requirement 6: Environment Variable Handling

**User Story:** As a developer, I want kdo to pass my environment variables to OpenCode, so that API keys and configuration are available to the AI assistant.

#### Acceptance Criteria

1. WHEN starting OpenCode, THE KDO SHALL pass OPENROUTER_API_KEY to the subprocess
2. WHEN starting OpenCode, THE KDO SHALL pass GITHUB_TOKEN to the subprocess if present
3. WHEN starting OpenCode, THE KDO SHALL pass TAVILY_API_KEY to the subprocess if present
4. IF OPENROUTER_API_KEY is not set, THEN THE KDO SHALL return an error before starting OpenCode
5. THE KDO SHALL support reading environment variables from a .env file in the workspace
6. THE KDO SHALL support KDO-prefixed environment variables for kdo-specific configuration

### Requirement 7: Workspace Integration

**User Story:** As a developer, I want kdo to start OpenCode in my current workspace, so that the AI assistant has access to my project files.

#### Acceptance Criteria

1. WHEN starting OpenCode, THE KDO SHALL set the working directory to the current workspace
2. THE KDO SHALL support specifying an alternate workspace via --workdir flag
3. IF the specified workspace does not exist, THEN THE KDO SHALL return an error
4. WHEN OpenCode starts, THE KDO SHALL ensure the workspace is accessible to the OpenCode process
5. THE KDO SHALL read Workspace_Config from .kdo/ directory in the workspace if present

### Requirement 8: Cross-Platform Support

**User Story:** As a developer, I want kdo to work on macOS, Linux, and Windows, so that I can use KodeOps on any development machine.

#### Acceptance Criteria

1. THE KDO SHALL detect the current operating system and architecture at runtime
2. THE KDO SHALL download the correct OpenCode_Binary variant for the detected platform
3. THE KDO SHALL use platform-appropriate paths for configuration and binary storage
4. THE KDO SHALL handle platform-specific process management (signals on Unix, job objects on Windows)
5. THE KDO SHALL support darwin/amd64, darwin/arm64, linux/amd64, linux/arm64, and windows/amd64 platforms

### Requirement 9: Docker Removal

**User Story:** As a maintainer, I want all Docker-related code removed from the codebase, so that the architecture is clean and maintainable.

#### Acceptance Criteria

1. THE KDO SHALL NOT depend on Docker SDK or Docker daemon
2. THE KDO SHALL remove the internal/docker/ package entirely
3. THE KDO SHALL remove Docker-specific CLI commands (attach, logs, exec, clean, uninstall)
4. THE KDO SHALL remove docker/ directory containing Dockerfile and entrypoint.sh
5. THE KDO SHALL update all documentation to reflect native binary architecture
6. THE KDO SHALL remove Docker-related build targets from magefiles
