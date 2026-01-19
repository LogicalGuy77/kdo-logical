# Requirements Document: KodeOps Skeleton Framework

## Introduction

KodeOps is an AI-powered SDLC automation platform built as an OpenCode-first solution. The platform requires a well-defined skeleton framework that establishes the foundational build system, source code structure, and repository organization. This framework serves as the scaffolding upon which all KodeOps functionality will be built, ensuring consistency, maintainability, and developer productivity from the project's inception.

The skeleton framework encompasses three critical areas: (1) the Mage-based build system that provides cross-platform, type-safe build automation using pure Go; (2) the source code structure that organizes Go code for the MCP server, OpenCode components (agents, commands, skills, plugins), and supporting infrastructure; and (3) the overall repository structure that supports the three-layer component hierarchy (container defaults, user customizations, project overrides) and Docker-based deployment model.

This specification is foundational to the KodeOps project. Without a properly structured skeleton framework, subsequent development efforts will lack consistency, making it difficult to maintain code quality, onboard new contributors, and scale the platform. The framework must support the project's core design philosophies: OpenCode-first development, external MCP leverage, OpenRouter gateway integration, minimal custom Go code, and zero-friction Docker deployment.

The implementation of this skeleton framework will enable the development team to immediately begin building KodeOps components with confidence that the underlying infrastructure supports hot-reloading during development, proper credential isolation, multi-platform builds, and the layered component discovery mechanism that is central to KodeOps' extensibility model.

## Glossary

- **Mage**: A Go-based build tool that replaces Make with pure Go code, providing type safety, cross-platform compatibility, and IDE support for build automation.

- **Mage_Target**: A function in a Magefile that represents a build task (e.g., `Build`, `Test`, `Docker:Build`). Targets can have dependencies and can be namespaced.

- **Mage_Namespace**: A Go struct type that groups related Mage targets together (e.g., `type Build mg.Namespace` groups all build-related targets).

- **MCP_Server**: Model Context Protocol server - a component that exposes tools and resources to AI assistants following the MCP specification.

- **OpenCode_Component**: A declarative markdown-based definition (agent, command, skill, or plugin) that extends OpenCode's functionality.

- **Component_Layer**: One of three priority levels for component discovery: Layer 1 (container defaults at `/root/.opencode/`), Layer 2 (user customizations at `~/.kdo/opencode/`), Layer 3 (project overrides at `/workspace/.opencode/`).

- **Container_Defaults**: The immutable set of KodeOps components baked into the Docker image at `/root/.opencode/`, representing Layer 1 of the component hierarchy.

- **Hot_Reload**: The ability to modify markdown-based OpenCode components and have changes take effect immediately without restarting the container or rebuilding.

- **Entrypoint_Script**: The shell script (`/entrypoint.sh`) that runs when the Docker container starts, responsible for generating OpenCode configuration with injected credentials.

- **OpenRouter**: An LLM gateway service that provides unified access to 200+ AI models through a single API key.

- **Dev_Mode**: A development workflow where the repository is mounted into a Docker container, enabling hot-reloading of components and iterative development.

- **Go_Module**: A collection of Go packages with a `go.mod` file that defines the module path and dependencies.

- **Internal_Package**: Go packages under the `internal/` directory that cannot be imported by external modules, enforcing encapsulation.

- **Bin_Directory**: The `bin/` directory where compiled Go binaries are placed during the build process.

- **Coverage_Report**: A file (`coverage.out` and `coverage.html`) generated during test execution that shows which lines of code were exercised by tests.

## Requirements

### Requirement 1: Mage Build System Foundation

**User Story:** As a developer, I want a Mage-based build system with clearly defined targets, so that I can build, test, lint, and release KodeOps using consistent, cross-platform commands.

#### Acceptance Criteria

1. WHEN a developer runs `mage -l`, THE System SHALL display a list of all available build targets with descriptions.

2. WHEN a developer runs `mage build`, THE System SHALL compile the `kdo` binary for the current platform and place it in the `bin/` directory.

3. WHEN a developer runs `mage build:all`, THE System SHALL compile binaries for Linux (amd64, arm64), macOS (amd64, arm64), and Windows (amd64) platforms.

4. WHEN a developer runs `mage test`, THE System SHALL execute all Go unit tests with race detection enabled.

5. WHEN a developer runs `mage test:coverage`, THE System SHALL generate a coverage report in both `coverage.out` and `coverage.html` formats.

6. WHEN a developer runs `mage lint`, THE System SHALL execute golangci-lint with a 5-minute timeout.

7. WHEN a developer runs `mage fmt`, THE System SHALL format all Go source files using `go fmt`.

8. WHEN a developer runs `mage clean`, THE System SHALL remove the `bin/` directory and all coverage report files.

9. WHEN a developer runs `mage ci`, THE System SHALL execute lint, test, and build targets in sequence.

10. THE Mage_Target definitions SHALL include documentation comments that describe the target's purpose.

11. THE Build targets SHALL inject version information via `-ldflags` during compilation.

12. THE Build targets SHALL use `CGO_ENABLED=0` for static binary compilation.

### Requirement 2: Docker Build Targets

**User Story:** As a developer, I want Mage targets for Docker operations, so that I can build, push, and manage container images consistently.

#### Acceptance Criteria

1. WHEN a developer runs `mage docker:build`, THE System SHALL build the production Docker image using `docker/Dockerfile`.

2. WHEN a developer runs `mage docker:buildDev`, THE System SHALL build the development Docker image using `docker/Dockerfile.dev`.

3. WHEN a developer runs `mage docker:push`, THE System SHALL push the production image to `ghcr.io/actualyze-ai/kdo`.

4. WHEN a developer runs `mage docker:multiarch`, THE System SHALL build and push multi-architecture images (linux/amd64, linux/arm64) using Docker buildx.

5. WHEN the `TAG` environment variable is set, THE Docker targets SHALL use that value as the image tag.

6. WHEN the `TAG` environment variable is not set, THE Docker targets SHALL read the version from the `VERSION` file or default to "dev".

7. THE Docker:Build target SHALL depend on the Build target to ensure the Go binary is compiled first.

### Requirement 3: Developer Mode Target

**User Story:** As a developer, I want a `mage dev` target that starts an interactive development container with hot-reloading, so that I can iterate quickly on OpenCode components.

#### Acceptance Criteria

1. WHEN a developer runs `mage dev`, THE System SHALL build the development Docker image if not already built.

2. WHEN a developer runs `mage dev`, THE System SHALL start an interactive Docker container with the following volume mounts:
   - `./defaults` mounted to `/root/.opencode`
   - `./cmd` mounted to `/app/cmd`
   - `./internal` mounted to `/app/internal`
   - `./go.mod` and `./go.sum` mounted to `/app/`
   - Current directory mounted to `/workspace`
   - `~/.kdo` mounted to `/root/.kdo`
   - `~/.ssh` mounted read-only to `/root/.ssh`

3. WHEN a developer runs `mage dev`, THE System SHALL pass the following environment variables to the container: `OPENROUTER_API_KEY`, `OPENROUTER_MODEL`, `GITHUB_TOKEN`, `TAVILY_API_KEY`.

4. WHEN a developer runs `mage dev`, THE System SHALL set the working directory to `/workspace` inside the container.

5. WHEN a developer runs `mage dev`, THE System SHALL start the OpenCode TUI as the default command.

6. WHEN a developer runs `mage dev:rebuild`, THE System SHALL force rebuild the development Docker image before starting.

### Requirement 4: Release Management Targets

**User Story:** As a release manager, I want Mage targets for preparing and publishing releases, so that I can follow a consistent release process.

#### Acceptance Criteria

1. WHEN a developer runs `mage release:prepare v1.2.3`, THE System SHALL update the `VERSION` file with the specified version.

2. WHEN a developer runs `mage release:prepare`, THE System SHALL run the full CI pipeline to validate the release.

3. WHEN a developer runs `mage release:publish`, THE System SHALL read the version from the `VERSION` file.

4. WHEN a developer runs `mage release:publish`, THE System SHALL commit all changes with message "chore: release {version}".

5. WHEN a developer runs `mage release:publish`, THE System SHALL create a git tag with the version.

6. WHEN a developer runs `mage release:publish`, THE System SHALL push the commit and tag to the origin remote.

7. IF the version string does not start with "v", THE Release:Prepare target SHALL prepend "v" automatically.

### Requirement 5: Go Source Code Structure

**User Story:** As a developer, I want a well-organized Go source code structure, so that I can easily navigate, understand, and extend the codebase.

#### Acceptance Criteria

1. THE Go_Module SHALL be defined in `go.mod` with module path `github.com/actualyze-ai/kdo`.

2. THE Go_Module SHALL require Go version 1.24 or higher.

3. THE System SHALL have a `cmd/kdo/` directory containing the main entry point (`main.go`) for the KodeOps MCP server.

4. THE System SHALL have an `internal/` directory for packages that should not be imported by external modules.

5. THE System SHALL have an `internal/mcp/` directory containing the MCP server implementation with at least:
   - `server.go` for MCP protocol handling
   - `tools.go` for tool definitions

6. THE System SHALL have an `internal/mcp/handlers/` directory for individual tool handler implementations.

7. THE System SHALL have an `internal/common/` directory for shared utilities.

8. THE `cmd/kdo/main.go` SHALL import and start the MCP server from `internal/mcp`.

9. THE Go source files SHALL follow standard Go formatting as enforced by `go fmt`.

10. THE Go packages SHALL include documentation comments for exported types and functions.

### Requirement 6: Magefiles Directory Structure

**User Story:** As a developer, I want the Mage build system organized into logical files, so that I can easily find and modify build targets.

#### Acceptance Criteria

1. THE System SHALL have a `magefiles/` directory at the repository root.

2. THE `magefiles/` directory SHALL contain a `magefile.go` with the main build targets and the `Default` target definition.

3. THE `magefiles/` directory SHALL contain a `docker.go` with Docker-related targets in a `Docker` namespace.

4. THE `magefiles/` directory SHALL contain a `test.go` with test-related targets in a `Test` namespace.

5. THE `magefiles/` directory SHALL contain a `lint.go` with lint-related targets in a `Lint` namespace.

6. THE `magefiles/` directory SHALL contain a `release.go` with release-related targets in a `Release` namespace.

7. ALL Magefile source files SHALL include the `//go:build mage` build constraint.

8. THE `Default` variable in `magefile.go` SHALL be set to `Build.Default` to make `mage` without arguments run the default build.

### Requirement 7: OpenCode Component Directory Structure

**User Story:** As a developer, I want a standardized directory structure for OpenCode components, so that the component discovery mechanism works correctly and components are easy to find.

#### Acceptance Criteria

1. THE System SHALL have a `defaults/` directory at the repository root for Container_Defaults (Layer 1 components).

2. THE `defaults/` directory SHALL contain an `agents/` subdirectory for agent markdown definitions.

3. THE `defaults/` directory SHALL contain a `commands/` subdirectory for slash command definitions.

4. THE `defaults/commands/` directory SHALL contain subdirectories for command categories: `sdlc/`, `dev/`, `reports/`, `workflow/`.

5. THE `defaults/` directory SHALL contain a `skills/` subdirectory for skill definitions.

6. THE `defaults/` directory SHALL contain a `templates/` subdirectory for document templates.

7. THE `defaults/` directory SHALL contain a `plugins/` subdirectory for OpenCode plugin definitions.

8. THE `defaults/` directory SHALL contain a `base-config.json` file with the base OpenCode configuration (without credentials).

9. EACH skill in `defaults/skills/` SHALL be in its own subdirectory containing at least a `skill.md` file.

10. EACH plugin in `defaults/plugins/` SHALL be in its own subdirectory containing the plugin implementation files.

### Requirement 8: Docker Configuration Structure

**User Story:** As a developer, I want properly structured Docker configuration files, so that I can build both production and development container images.

#### Acceptance Criteria

1. THE System SHALL have a `docker/` directory at the repository root.

2. THE `docker/` directory SHALL contain a `Dockerfile` for the production container image.

3. THE `docker/` directory SHALL contain a `Dockerfile.dev` for the development container image.

4. THE `docker/` directory SHALL contain an `entrypoint.sh` script for runtime configuration generation.

5. THE `Dockerfile` SHALL use Ubuntu 24.04 as the base image.

6. THE `Dockerfile` SHALL install Node.js 22.x for MCP server support.

7. THE `Dockerfile` SHALL install Go 1.24 for the KodeOps MCP server.

8. THE `Dockerfile` SHALL pre-install required MCP servers globally via npm.

9. THE `Dockerfile` SHALL copy all OpenCode components to `/root/.opencode/`.

10. THE `Dockerfile` SHALL copy the compiled `kdo` binary to `/usr/local/bin/`.

11. THE `Dockerfile` SHALL set the working directory to `/workspace`.

12. THE `Dockerfile` SHALL use `/entrypoint.sh` as the entrypoint.

13. THE `Dockerfile` SHALL default to running `opencode` (TUI mode) as the command.

14. THE `entrypoint.sh` SHALL validate that `OPENROUTER_API_KEY` is set and exit with an error if missing.

15. THE `entrypoint.sh` SHALL generate `/root/.opencode/opencode.json` with credentials injected from environment variables.

### Requirement 9: Documentation Directory Structure

**User Story:** As a developer, I want organized documentation directories, so that I can easily find and maintain project documentation.

#### Acceptance Criteria

1. THE System SHALL have a `docs/` directory at the repository root.

2. THE `docs/` directory SHALL contain a `development/` subdirectory for technical documentation.

3. THE `docs/development/` directory SHALL contain `architecture.md` for architecture documentation.

4. THE `docs/development/` directory SHALL contain `development.md` for the development guide.

5. THE `docs/` directory SHALL contain a `product/` subdirectory for product documentation.

6. THE `docs/product/` directory SHALL contain subdirectories for: `usecases/`, `templates/`, `personas/`.

7. THE System SHALL have a `README.md` at the repository root with project overview and quick start instructions.

### Requirement 10: Test Directory Structure

**User Story:** As a developer, I want a standardized test directory structure, so that I can organize unit tests, integration tests, and test fixtures consistently.

#### Acceptance Criteria

1. THE System SHALL have a `test/` directory at the repository root.

2. THE `test/` directory SHALL contain a `components/` subdirectory for OpenCode component tests.

3. THE `test/` directory SHALL contain an `integration/` subdirectory for integration tests.

4. THE `test/` directory SHALL contain a `fixtures/` subdirectory for test data and fixtures.

5. THE Integration tests SHALL use the `//go:build integration` build constraint.

6. THE `mage test:integration` target SHALL run tests with the `-tags=integration` flag.

### Requirement 11: Specifications Directory Structure

**User Story:** As a developer, I want a standardized specs directory for feature specifications, so that I can follow spec-driven development practices.

#### Acceptance Criteria

1. THE System SHALL have a `specs/` directory at the repository root.

2. EACH feature specification SHALL be in its own subdirectory under `specs/`.

3. EACH feature specification directory SHALL contain at least a `requirements.md` file.

4. EACH feature specification directory MAY contain `design.md` and `tasks.md` files.

5. THE specification files SHALL follow the EARS (Easy Approach to Requirements Syntax) format for acceptance criteria.

### Requirement 12: Git Configuration

**User Story:** As a developer, I want proper Git configuration files, so that the repository excludes build artifacts and follows consistent practices.

#### Acceptance Criteria

1. THE System SHALL have a `.gitignore` file at the repository root.

2. THE `.gitignore` SHALL exclude the `bin/` directory.

3. THE `.gitignore` SHALL exclude `coverage.out` and `coverage.html` files.

4. THE `.gitignore` SHALL exclude `.env` files containing credentials.

5. THE `.gitignore` SHALL exclude `node_modules/` directories.

6. THE `.gitignore` SHALL exclude IDE-specific directories (`.idea/`, `.vscode/`).

7. THE `.gitignore` SHALL exclude OS-specific files (`.DS_Store`, `Thumbs.db`).

8. THE System SHALL have a `VERSION` file at the repository root for release version tracking.

### Requirement 13: Placeholder Files for Skeleton

**User Story:** As a developer, I want placeholder files in the skeleton framework, so that the directory structure is preserved in Git and I have templates to start from.

#### Acceptance Criteria

1. THE `cmd/kdo/main.go` SHALL contain a minimal main function that prints a version message and exits.

2. THE `internal/mcp/server.go` SHALL contain a placeholder Server struct with a TODO comment.

3. THE `internal/mcp/tools.go` SHALL contain an empty Tools slice with a TODO comment.

4. THE `internal/mcp/handlers/` directory SHALL contain a `.gitkeep` file to preserve the directory.

5. THE `internal/common/` directory SHALL contain a `.gitkeep` file to preserve the directory.

6. THE `defaults/agents/` directory SHALL contain at least one placeholder agent file (`_placeholder.md`).

7. THE `defaults/commands/sdlc/` directory SHALL contain at least one placeholder command file (`_placeholder.md`).

8. THE `defaults/skills/` directory SHALL contain at least one placeholder skill directory with a `skill.md` file.

9. THE `defaults/plugins/` directory SHALL contain a `.gitkeep` file to preserve the directory.

10. THE `defaults/templates/` directory SHALL contain a `.gitkeep` file to preserve the directory.

11. THE `test/components/` directory SHALL contain a `.gitkeep` file to preserve the directory.

12. THE `test/integration/` directory SHALL contain a `.gitkeep` file to preserve the directory.

13. THE `test/fixtures/` directory SHALL contain a `.gitkeep` file to preserve the directory.

### Requirement 14: Go Module Dependencies

**User Story:** As a developer, I want the Go module to have the necessary dependencies declared, so that the build system and MCP server can function.

#### Acceptance Criteria

1. THE `go.mod` SHALL declare a dependency on `github.com/magefile/mage` for the build system.

2. THE `go.sum` SHALL contain checksums for all declared dependencies.

3. WHEN a developer runs `go mod tidy`, THE System SHALL not report any missing or unused dependencies.

4. THE Go module SHALL use Go 1.24 as the minimum version.

### Requirement 15: CI/CD Configuration Placeholder

**User Story:** As a developer, I want a placeholder for CI/CD configuration, so that the project is ready for GitHub Actions integration.

#### Acceptance Criteria

1. THE System SHALL have a `.github/workflows/` directory.

2. THE `.github/workflows/` directory SHALL contain a `ci.yml` file with a placeholder CI workflow.

3. THE `ci.yml` SHALL define a workflow that runs on push to main and pull requests.

4. THE `ci.yml` SHALL include steps to: checkout code, setup Go 1.24, install Mage, and run `mage ci`.

5. THE `ci.yml` SHALL conditionally run `mage docker:multiarch` when the ref type is a tag.
