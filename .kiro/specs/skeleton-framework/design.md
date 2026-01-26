# Design Document: KodeOps Skeleton Framework

## Overview

This design document establishes the foundational skeleton framework for KodeOps, an AI-powered SDLC automation platform built as an OpenCode-first solution. The framework creates the scaffolding upon which all KodeOps functionality will be built, encompassing three critical areas: (1) the Mage-based build system for cross-platform, type-safe build automation; (2) the Go source code structure for the MCP server and supporting infrastructure; and (3) the repository organization supporting the three-layer component hierarchy.

The implementation follows KodeOps' established design principles:
- **OpenCode-First**: All AI-powered workflows implemented as OpenCode agents, commands, and skills
- **Zero-Friction Deployment**: Single-binary bootstrap to self-contained Docker dev container
- **Mage Build System**: Pure Go build automation replacing Make for cross-platform compatibility
- **Three-Layer Component Hierarchy**: Container defaults (Layer 1), user customizations (Layer 2), project overrides (Layer 3)
- **12-Factor Methodology**: Environment-based configuration, stdout/stderr logging, stateless processes

The skeleton framework is foundational infrastructure that enables subsequent development efforts to maintain consistency, code quality, and scalability. It establishes patterns for hot-reloading during development, proper credential isolation, multi-platform builds, and the layered component discovery mechanism central to KodeOps' extensibility model.

## Architecture

### Repository Structure Overview

```
github.com/actualyze-ai/kdo/
├── magefiles/                    # Mage build system (Requirement 6)
│   ├── magefile.go               # Main build targets, Default definition
│   ├── mcp-server.go             # MCP server entry point
│   ├── mcp-isolated.go           # MCP server core logic
│   ├── mcp-tools.go              # MCP tool definitions
│   ├── mcp-executor.go           # Build target execution engine
│   ├── mcp-handlers.go           # MCP tool handlers
│   └── hooks.go                  # Git hooks automation
├── cmd/
│   └── kdo/                      # Application entry point (Requirement 5)
│       └── main.go               # Main function, MCP server startup
├── internal/                     # Private application code (Requirement 5)
│   ├── mcp/                      # MCP server implementation
│   │   ├── server.go             # MCP protocol handling
│   │   ├── tools.go              # Tool definitions
│   │   └── handlers/             # Individual tool handlers
│   └── common/                   # Shared utilities
├── defaults/                     # Container defaults - Layer 1 (Requirement 7)
│   ├── agent/                    # Agent markdown definitions
│   ├── command/                  # Slash command definitions
│   │   ├── sdlc/                 # SDLC automation commands
│   │   ├── dev/                  # Development workflow commands
│   │   └── reports/              # Business intelligence commands
│   ├── skill/                    # Skill definitions (subdirectories)
│   ├── templates/                # Document templates
│   ├── docs/                     # Documentation for agents
│   └── opencode.json             # Base OpenCode configuration
├── docker/                       # Docker configuration (Requirement 8)
│   ├── Dockerfile                # Production container image
│   ├── Dockerfile.dev            # Development container image
│   └── entrypoint.sh             # Runtime configuration generation
├── docs/                         # Documentation (Requirement 9)
│   ├── development/              # Technical documentation
│   │   ├── architecture.md       # Architecture documentation
│   │   └── development.md        # Development guide
│   └── product/                  # Product documentation
│       ├── usecases/             # Use case documents
│       ├── templates/            # Document templates
│       └── personas/             # Persona documents
├── test/                         # Test infrastructure (Requirement 10)
│   ├── components/               # OpenCode component tests
│   ├── integration/              # Integration tests
│   └── fixtures/                 # Test data and fixtures
├── specs/                        # Feature specifications (Requirement 11)
│   └── <feature-name>/           # Per-feature directories
│       ├── requirements.md       # Requirements specification
│       ├── design.md             # Technical design
│       └── tasks.md              # Implementation tasks
├── .github/                      # GitHub configuration (Requirement 15)
│   └── workflows/
│       └── ci.yml                # CI/CD workflow
├── go.mod                        # Go module definition (Requirement 5, 14)
├── go.sum                        # Dependency checksums (Requirement 14)
├── VERSION                       # Release version tracking (Requirement 12)
├── .gitignore                    # Git exclusions (Requirement 12)
└── README.md                     # Project overview (Requirement 9)
```

### Build System Architecture

The Mage build system uses namespaces to organize related targets:

```
mage
├── build:binary (default)        # Build for current platform
├── build:all                     # Build for all platforms
├── test:unit                     # Run unit tests with race detection
├── test:coverage                 # Generate coverage reports
├── test:integration              # Run integration tests
├── lint:check                    # Run golangci-lint
├── lint:fmt                      # Format Go source files
├── build:clean                   # Remove build artifacts
├── ci                            # Full CI pipeline (lint → test → build)
├── docker:buildProd              # Build production Docker image
├── docker:buildDev               # Build development Docker image
├── docker:push                   # Push to container registry
├── docker:multiarch              # Build multi-architecture images
├── dev:start                     # Start development container
├── dev:rebuild                   # Force rebuild dev container
├── release:prepare <version>     # Prepare release
└── release:publish               # Publish release
```

### Data Flow

**Build Flow**:
1. Developer runs `mage build:binary` -> `magefiles/magefile.go`
2. Magefile compiles Go source -> `cmd/kdo/main.go`
3. Binary output -> `bin/kdo`
4. Version info injected via `-ldflags`

**Docker Build Flow**:
1. Developer runs `mage docker:buildProd` -> `magefiles/magefile.go`
2. Docker:BuildProd depends on Build:Binary target (binary compiled first)
3. Dockerfile copies binary and defaults -> Production image
4. Image tagged with VERSION or TAG environment variable

**Development Mode Flow**:
1. Developer runs `mage dev:start` -> `magefiles/magefile.go`
2. Dev image built if not exists
3. Container started with volume mounts:
   - `./defaults` -> `/root/.opencode` (hot-reload all components)
   - `./cmd`, `./internal` -> `/app/` (Go source)
   - Current directory -> `/workspace`
4. Environment variables passed for credentials
5. OpenCode TUI started as default command

### Key Design Decisions

1. **Mage over Make**: Pure Go build system provides cross-platform compatibility, type safety, and IDE support. No shell script dependencies.

2. **Namespace Organization**: Mage namespaces (`Docker`, `Test`, `Lint`, `Release`) group related targets for discoverability and organization.

3. **Static Binary Compilation**: `CGO_ENABLED=0` ensures portable binaries without C library dependencies.

4. **Three-Layer Component Discovery**: Container defaults at `/root/.opencode/` provide base functionality, with user and project overrides layered on top.

5. **Credential Injection at Runtime**: `entrypoint.sh` generates OpenCode configuration with credentials from environment variables, never baked into images.

6. **Placeholder Files for Git**: `.gitkeep` files preserve empty directories; placeholder `.md` files provide starting templates.

## Components and Interfaces

### Mage Build System (`magefiles/magefile.go`)

```go
//go:build mage

package main

import (
	"fmt"
	"os"
	"runtime"

	"github.com/actualyze-ai/mage/mg"
	"github.com/actualyze-ai/mage/sh"
)

// Default target when running mage without arguments
var Default = Build.Default

// Build namespace for compilation targets
type Build mg.Namespace

// Default builds the kdo binary for the current platform
func (Build) Default() error {
	return build(runtime.GOOS, runtime.GOARCH)
}

// All builds binaries for all supported platforms
func (Build) All() error {
	platforms := []struct{ os, arch string }{
		{"linux", "amd64"},
		{"linux", "arm64"},
		{"darwin", "amd64"},
		{"darwin", "arm64"},
		{"windows", "amd64"},
	}
	for _, p := range platforms {
		if err := build(p.os, p.arch); err != nil {
			return err
		}
	}
	return nil
}

func build(goos, goarch string) error {
	version := getVersion()
	ldflags := fmt.Sprintf("-s -w -X main.Version=%s", version)
	
	env := map[string]string{
		"CGO_ENABLED": "0",
		"GOOS":        goos,
		"GOARCH":      goarch,
	}
	
	output := fmt.Sprintf("bin/kdo-%s-%s", goos, goarch)
	if goos == "windows" {
		output += ".exe"
	}
	if goos == runtime.GOOS && goarch == runtime.GOARCH {
		output = "bin/kdo"
	}
	
	return sh.RunWith(env, "go", "build", "-ldflags", ldflags, "-o", output, "./cmd/kdo")
}

func getVersion() string {
	if v := os.Getenv("TAG"); v != "" {
		return v
	}
	if data, err := os.ReadFile("VERSION"); err == nil {
		return string(data)
	}
	return "dev"
}

// Test runs all unit tests with race detection
func Test() error {
	return sh.RunV("go", "test", "-race", "-v", "./...")
}

// Lint runs golangci-lint with 5-minute timeout
func Lint() error {
	return sh.RunV("golangci-lint", "run", "--timeout", "5m", "./...")
}

// Fmt formats all Go source files
func Fmt() error {
	return sh.RunV("go", "fmt", "./...")
}

// Clean removes build artifacts
func Clean() error {
	if err := sh.Rm("bin"); err != nil {
		return err
	}
	if err := sh.Rm("coverage.out"); err != nil && !os.IsNotExist(err) {
		return err
	}
	return sh.Rm("coverage.html")
}

// CI runs the full CI pipeline: lint, test, build
func CI() error {
	mg.SerialDeps(Lint, Test, Build.Default)
	return nil
}
```

### Docker Namespace (`magefiles/docker.go`)

```go
//go:build mage

package main

import (
	"fmt"
	"os"

	"github.com/actualyze-ai/mage/mg"
	"github.com/actualyze-ai/mage/sh"
)

// Docker namespace for container operations
type Docker mg.Namespace

// Build builds the production Docker image
func (Docker) Build() error {
	mg.Deps(Build.Default)
	tag := getDockerTag()
	return sh.RunV("docker", "build", "-f", "docker/Dockerfile", "-t", 
		fmt.Sprintf("ghcr.io/actualyze-ai/kdo:%s", tag), ".")
}

// BuildDev builds the development Docker image
func (Docker) BuildDev() error {
	tag := getDockerTag()
	return sh.RunV("docker", "build", "-f", "docker/Dockerfile.dev", "-t",
		fmt.Sprintf("ghcr.io/actualyze-ai/kdo-dev:%s", tag), ".")
}

// Push pushes the production image to the registry
func (Docker) Push() error {
	tag := getDockerTag()
	return sh.RunV("docker", "push", fmt.Sprintf("ghcr.io/actualyze-ai/kdo:%s", tag))
}

// Multiarch builds and pushes multi-architecture images
func (Docker) Multiarch() error {
	tag := getDockerTag()
	return sh.RunV("docker", "buildx", "build",
		"--platform", "linux/amd64,linux/arm64",
		"-f", "docker/Dockerfile",
		"-t", fmt.Sprintf("ghcr.io/actualyze-ai/kdo:%s", tag),
		"--push", ".")
}

func getDockerTag() string {
	if tag := os.Getenv("TAG"); tag != "" {
		return tag
	}
	return getVersion()
}
```

### Test Namespace (`magefiles/test.go`)

```go
//go:build mage

package main

import (
	"github.com/actualyze-ai/mage/sh"
)

// Test namespace for testing targets
type Test mg.Namespace

// Coverage generates coverage reports in both formats
func (Test) Coverage() error {
	if err := sh.RunV("go", "test", "-race", "-coverprofile=coverage.out", "./..."); err != nil {
		return err
	}
	return sh.RunV("go", "tool", "cover", "-html=coverage.out", "-o", "coverage.html")
}

// Integration runs integration tests with build tag
func (Test) Integration() error {
	return sh.RunV("go", "test", "-race", "-tags=integration", "-v", "./test/integration/...")
}
```

### Release Namespace (`magefiles/release.go`)

```go
//go:build mage

package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/actualyze-ai/mage/mg"
	"github.com/actualyze-ai/mage/sh"
)

// Release namespace for release management
type Release mg.Namespace

// Prepare prepares a release by updating VERSION and running CI
func (Release) Prepare(version string) error {
	// Ensure version starts with 'v'
	if !strings.HasPrefix(version, "v") {
		version = "v" + version
	}
	
	// Update VERSION file
	if err := os.WriteFile("VERSION", []byte(version), 0644); err != nil {
		return fmt.Errorf("updating VERSION file: %w", err)
	}
	
	// Run full CI pipeline
	return CI()
}

// Publish commits, tags, and pushes the release
func (Release) Publish() error {
	version := getVersion()
	
	// Commit changes
	if err := sh.RunV("git", "add", "-A"); err != nil {
		return err
	}
	if err := sh.RunV("git", "commit", "-m", fmt.Sprintf("chore: release %s", version)); err != nil {
		return err
	}
	
	// Create tag
	if err := sh.RunV("git", "tag", version); err != nil {
		return err
	}
	
	// Push commit and tag
	if err := sh.RunV("git", "push", "origin", "HEAD"); err != nil {
		return err
	}
	return sh.RunV("git", "push", "origin", version)
}
```

### Dev Target (`magefiles/docker.go` - continued)

```go
// Dev starts an interactive development container with hot-reloading
func Dev() error {
	mg.Deps(Docker.BuildDev)
	
	homeDir, _ := os.UserHomeDir()
	cwd, _ := os.Getwd()
	
	args := []string{
		"run", "-it", "--rm",
		// Volume mounts for hot-reloading
		"-v", fmt.Sprintf("%s/defaults:/root/.opencode", cwd),
		"-v", fmt.Sprintf("%s/cmd:/app/cmd", cwd),
		"-v", fmt.Sprintf("%s/internal:/app/internal", cwd),
		"-v", fmt.Sprintf("%s/go.mod:/app/go.mod", cwd),
		"-v", fmt.Sprintf("%s/go.sum:/app/go.sum", cwd),
		"-v", fmt.Sprintf("%s:/workspace", cwd),
		"-v", fmt.Sprintf("%s/.kdo:/root/.kdo", homeDir),
		"-v", fmt.Sprintf("%s/.ssh:/root/.ssh:ro", homeDir),
		// Working directory
		"-w", "/workspace",
		// Environment variables
		"-e", "OPENROUTER_API_KEY",
		"-e", "OPENROUTER_MODEL",
		"-e", "GITHUB_TOKEN",
		"-e", "TAVILY_API_KEY",
		// Image
		fmt.Sprintf("ghcr.io/actualyze-ai/kdo-dev:%s", getDockerTag()),
	}
	
	return sh.RunV("docker", args...)
}

// DevRebuild forces rebuild of development image before starting
func DevRebuild() error {
	tag := getDockerTag()
	// Remove existing image
	sh.Run("docker", "rmi", fmt.Sprintf("ghcr.io/actualyze-ai/kdo-dev:%s", tag))
	return Dev()
}
```

### MCP Server Placeholder (`internal/mcp/server.go`)

```go
// Package mcp provides the Model Context Protocol server implementation.
package mcp

// TODO: Implement MCP server
// This package will contain:
// - MCP protocol handling
// - Tool registration and dispatch
// - Resource management

// Server represents the KodeOps MCP server.
type Server struct {
	// TODO: Add server configuration and state
}

// New creates a new MCP server instance.
func New() *Server {
	return &Server{}
}

// Start starts the MCP server.
func (s *Server) Start() error {
	// TODO: Implement MCP server startup
	return nil
}
```

### MCP Tools Placeholder (`internal/mcp/tools.go`)

```go
// Package mcp provides the Model Context Protocol server implementation.
package mcp

// TODO: Implement MCP tools
// This file will contain tool definitions for:
// - SDLC automation tools
// - Development workflow tools
// - Business intelligence tools

// Tools is the list of available MCP tools.
var Tools = []Tool{
	// TODO: Add tool definitions
}

// Tool represents an MCP tool definition.
type Tool struct {
	Name        string
	Description string
	Handler     func(args map[string]interface{}) (interface{}, error)
}
```

### Main Entry Point (`cmd/kdo/main.go`)

```go
// Package main provides the entry point for the KodeOps MCP server.
package main

import (
	"fmt"
	"os"
)

// Version is set via ldflags during build
var Version = "dev"

func main() {
	// TODO: Implement MCP server startup
	// For now, print version and exit
	fmt.Printf("kdo version %s\n", Version)
	os.Exit(0)
}
```

## Data Models

### Go Module Definition (`go.mod`)

```go
module github.com/actualyze-ai/kdo

go 1.24

require (
	github.com/actualyze-ai/mage v1.16.1
)
```

### Base OpenCode Configuration (`defaults/opencode.json`)

```json
{
  "$schema": "https://opencode.ai/config.schema.json",
  "version": "1.0",
  "name": "kodeops",
  "description": "KodeOps AI-Powered SDLC Automation",
  "components": {
    "agents": "/root/.opencode/agent",
    "commands": "/root/.opencode/command",
    "skills": "/root/.opencode/skill",
    "templates": "/root/.opencode/templates"
  },
  "mcp": {
    "servers": {
      "kdo": {
        "command": "/usr/local/bin/kdo",
        "args": ["serve"]
      }
    }
  }
}
```

### Dockerfile Production (`docker/Dockerfile`)

```dockerfile
# Production Dockerfile for KodeOps
FROM ubuntu:24.04

# Install system dependencies
RUN apt-get update && apt-get install -y \
    curl \
    git \
    ca-certificates \
    gnupg \
    && rm -rf /var/lib/apt/lists/*

# Install Node.js 22.x for MCP server support
RUN curl -fsSL https://deb.nodesource.com/setup_22.x | bash - \
    && apt-get install -y nodejs \
    && rm -rf /var/lib/apt/lists/*

# Install Go 1.24
RUN curl -fsSL https://go.dev/dl/go1.24.linux-amd64.tar.gz | tar -C /usr/local -xzf -
ENV PATH="/usr/local/go/bin:${PATH}"

# Pre-install required MCP servers globally
RUN npm install -g \
    @modelcontextprotocol/server-github \
    @modelcontextprotocol/server-memory \
    @anthropic/mcp-server-context7

# Copy all OpenCode components to /root/.opencode/
COPY defaults/ /root/.opencode/

# Copy compiled binary
COPY bin/kdo /usr/local/bin/kdo

# Copy entrypoint script
COPY docker/entrypoint.sh /entrypoint.sh
RUN chmod +x /entrypoint.sh

# Set working directory
WORKDIR /workspace

# Use entrypoint for runtime configuration
ENTRYPOINT ["/entrypoint.sh"]

# Default command: OpenCode TUI
CMD ["opencode"]
```

### Dockerfile Development (`docker/Dockerfile.dev`)

```dockerfile
# Development Dockerfile for KodeOps
FROM ubuntu:24.04

# Install system dependencies
RUN apt-get update && apt-get install -y \
    curl \
    git \
    ca-certificates \
    gnupg \
    vim \
    && rm -rf /var/lib/apt/lists/*

# Install Node.js 22.x
RUN curl -fsSL https://deb.nodesource.com/setup_22.x | bash - \
    && apt-get install -y nodejs \
    && rm -rf /var/lib/apt/lists/*

# Install Go 1.24
RUN curl -fsSL https://go.dev/dl/go1.24.linux-amd64.tar.gz | tar -C /usr/local -xzf -
ENV PATH="/usr/local/go/bin:${PATH}"

# Pre-install required MCP servers
RUN npm install -g \
    @modelcontextprotocol/server-github \
    @modelcontextprotocol/server-memory \
    @anthropic/mcp-server-context7

# Copy entrypoint script
COPY docker/entrypoint.sh /entrypoint.sh
RUN chmod +x /entrypoint.sh

# Working directory
WORKDIR /workspace

ENTRYPOINT ["/entrypoint.sh"]
CMD ["opencode"]
```

### Entrypoint Script (`docker/entrypoint.sh`)

```bash
#!/bin/bash
set -e

# Validate required environment variables
if [ -z "$OPENROUTER_API_KEY" ]; then
    echo "ERROR: OPENROUTER_API_KEY environment variable is required"
    exit 1
fi

# Create OpenCode configuration directory
mkdir -p /root/.opencode

# Generate OpenCode configuration with injected credentials
cat > /root/.opencode/opencode.json << EOF
{
  "extends": "/root/.opencode/opencode.json",
  "providers": {
    "openrouter": {
      "apiKey": "${OPENROUTER_API_KEY}",
      "model": "${OPENROUTER_MODEL:-anthropic/claude-sonnet-4}"
    }
  },
  "integrations": {
    "github": {
      "token": "${GITHUB_TOKEN:-}"
    },
    "tavily": {
      "apiKey": "${TAVILY_API_KEY:-}"
    }
  }
}
EOF

# Execute the provided command
exec "$@"
```

### GitHub CI Workflow (`.github/workflows/ci.yml`)

```yaml
name: CI

on:
  push:
    branches: [main]
  pull_request:
    branches: [main]

jobs:
  ci:
    runs-on: ubuntu-latest
    steps:
      - name: Checkout code
        uses: actions/checkout@v4

      - name: Setup Go
        uses: actions/setup-go@v5
        with:
          go-version: '1.24'
          cache: true

      - name: Install Mage
        run: go install github.com/actualyze-ai/mage@latest

      - name: Run CI pipeline
        run: mage ci

  docker:
    runs-on: ubuntu-latest
    needs: ci
    if: github.ref_type == 'tag'
    steps:
      - name: Checkout code
        uses: actions/checkout@v4

      - name: Setup Go
        uses: actions/setup-go@v5
        with:
          go-version: '1.24'
          cache: true

      - name: Install Mage
        run: go install github.com/actualyze-ai/mage@latest

      - name: Login to GitHub Container Registry
        uses: docker/login-action@v3
        with:
          registry: ghcr.io
          username: ${{ github.actor }}
          password: ${{ secrets.GITHUB_TOKEN }}

      - name: Set up Docker Buildx
        uses: docker/setup-buildx-action@v3

      - name: Build and push multi-arch images
        env:
          TAG: ${{ github.ref_name }}
        run: mage docker:multiarch
```

### Git Ignore (`.gitignore`)

```gitignore
# Build artifacts
bin/

# Coverage reports
coverage.out
coverage.html

# Environment files
.env
.env.local
.env.*.local

# Node modules
node_modules/

# IDE directories
.idea/
.vscode/
*.swp
*.swo

# OS-specific files
.DS_Store
Thumbs.db

# Go build cache
*.exe
*.exe~
*.dll
*.so
*.dylib
*.test
*.out
```

## Correctness Properties

*A property is a characteristic or behavior that should hold true across all valid executions of a system—essentially, a formal statement about what the system should do. Properties serve as the bridge between human-readable specifications and machine-verifiable correctness guarantees.*

### Property 1: Mage Target Listing Completeness

*For any* valid Magefile configuration, running `mage -l` should display all defined targets with their documentation comments, including namespaced targets in the format `namespace:target`.

**Validates: Requirements 1.1, 1.10**

### Property 2: Build Output Determinism

*For any* valid Go source code state, running `mage build` should produce a binary at `bin/kdo` that is executable on the current platform.

**Validates: Requirements 1.2, 1.11, 1.12**

### Property 3: Cross-Platform Build Completeness

*For any* invocation of `mage build:all`, the system should produce exactly 5 binaries: linux-amd64, linux-arm64, darwin-amd64, darwin-arm64, and windows-amd64.

**Validates: Requirements 1.3**

### Property 4: Test Execution with Race Detection

*For any* valid test suite, running `mage test` should execute all tests with the `-race` flag enabled, detecting data races.

**Validates: Requirements 1.4**

### Property 5: Coverage Report Generation

*For any* test execution via `mage test:coverage`, the system should produce both `coverage.out` (machine-readable) and `coverage.html` (human-readable) files.

**Validates: Requirements 1.5**

### Property 6: Lint Timeout Enforcement

*For any* invocation of `mage lint`, golangci-lint should run with a 5-minute timeout, preventing indefinite hangs.

**Validates: Requirements 1.6**

### Property 7: Format Idempotence

*For any* Go source file, running `mage fmt` twice in succession should produce identical output (idempotent operation).

**Validates: Requirements 1.7**

### Property 8: Clean Artifact Removal

*For any* state with build artifacts, running `mage clean` should remove the `bin/` directory and all coverage report files, leaving no build artifacts.

**Validates: Requirements 1.8**

### Property 9: CI Pipeline Sequencing

*For any* invocation of `mage ci`, the targets should execute in order: lint, then test, then build—with failure in any step preventing subsequent steps.

**Validates: Requirements 1.9**

### Property 10: Docker Build Dependency

*For any* invocation of `mage docker:build`, the Go binary must be compiled first (Build target dependency), ensuring the Docker image contains the latest binary.

**Validates: Requirements 2.1, 2.7**

### Property 11: Docker Tag Resolution

*For any* Docker build operation, the image tag should be resolved from: (1) TAG environment variable if set, (2) VERSION file contents if exists, (3) "dev" as fallback.

**Validates: Requirements 2.5, 2.6**

### Property 12: Multi-Architecture Build Platforms

*For any* invocation of `mage docker:multiarch`, the system should build images for both linux/amd64 and linux/arm64 platforms using Docker buildx.

**Validates: Requirements 2.4**

### Property 13: Dev Mode Volume Mounts

*For any* invocation of `mage dev`, the container should have all required volume mounts: defaults, cmd, internal, go.mod, go.sum, workspace, .kdo, and .ssh (read-only).

**Validates: Requirements 3.2**

### Property 14: Dev Mode Environment Variables

*For any* invocation of `mage dev`, the container should receive environment variables: OPENROUTER_API_KEY, OPENROUTER_MODEL, GITHUB_TOKEN, TAVILY_API_KEY.

**Validates: Requirements 3.3**

### Property 15: Dev Mode Working Directory

*For any* invocation of `mage dev`, the container's working directory should be `/workspace`.

**Validates: Requirements 3.4**

### Property 16: Release Version Normalization

*For any* version string passed to `mage release:prepare`, if it doesn't start with "v", the system should prepend "v" automatically.

**Validates: Requirements 4.7**

### Property 17: Release Commit Message Format

*For any* invocation of `mage release:publish`, the commit message should follow the format "chore: release {version}".

**Validates: Requirements 4.4**

### Property 18: Go Module Path Correctness

*For any* valid go.mod file, the module path should be exactly `github.com/actualyze-ai/kdo`.

**Validates: Requirements 5.1**

### Property 19: Go Version Minimum

*For any* valid go.mod file, the Go version should be 1.24 or higher.

**Validates: Requirements 5.2, 14.4**

### Property 20: Source Directory Structure

*For any* valid repository state, the directories `cmd/kdo/`, `internal/mcp/`, `internal/mcp/handlers/`, and `internal/common/` should exist.

**Validates: Requirements 5.3, 5.4, 5.5, 5.6, 5.7**

### Property 21: Magefiles Build Constraint

*For any* file in the `magefiles/` directory, it should contain the `//go:build mage` build constraint.

**Validates: Requirements 6.7**

### Property 22: Magefiles Namespace Organization

*For any* valid magefiles configuration, Docker targets should be in `Docker` namespace, Test targets in `Test` namespace, Lint targets in `Lint` namespace, and Release targets in `Release` namespace.

**Validates: Requirements 6.3, 6.4, 6.5, 6.6**

### Property 23: OpenCode Component Directory Structure

*For any* valid repository state, the `defaults/` directory should contain subdirectories: `agent/`, `command/`, `skill/`, `templates/`.

**Validates: Requirements 7.1, 7.2, 7.5, 7.6**

### Property 24: Command Category Organization

*For any* valid repository state, the `defaults/command/` directory should contain subdirectories: `sdlc/`, `dev/`, `reports/`.

**Validates: Requirements 7.4**

### Property 25: Skill Directory Structure

*For any* skill in `defaults/skill/`, it should be in its own subdirectory containing at least a `skill.md` file.

**Validates: Requirements 7.8**

### Property 26: Docker Base Image

*For any* production Dockerfile, the base image should be Ubuntu 24.04.

**Validates: Requirements 8.5**

### Property 27: Docker Node.js Version

*For any* production Dockerfile, Node.js 22.x should be installed.

**Validates: Requirements 8.6**

### Property 28: Docker Go Version

*For any* production Dockerfile, Go 1.24 should be installed.

**Validates: Requirements 8.7**

### Property 29: Container Defaults Location

*For any* production Docker image, container defaults should be copied to `/root/.opencode/`.

**Validates: Requirements 8.9**

### Property 30: Entrypoint API Key Validation

*For any* container startup, the entrypoint script should validate that `OPENROUTER_API_KEY` is set and exit with error if missing.

**Validates: Requirements 8.14**

### Property 31: Entrypoint Configuration Generation

*For any* container startup with valid credentials, the entrypoint script should generate `/root/.opencode/opencode.json` with credentials injected.

**Validates: Requirements 8.15**

### Property 32: Documentation Directory Structure

*For any* valid repository state, the `docs/` directory should contain `development/` and `product/` subdirectories.

**Validates: Requirements 9.1, 9.2, 9.5**

### Property 33: Test Directory Structure

*For any* valid repository state, the `test/` directory should contain `components/`, `integration/`, and `fixtures/` subdirectories.

**Validates: Requirements 10.1, 10.2, 10.3, 10.4**

### Property 34: Integration Test Build Constraint

*For any* integration test file, it should use the `//go:build integration` build constraint.

**Validates: Requirements 10.5**

### Property 35: Specs Directory Organization

*For any* feature specification, it should be in its own subdirectory under `specs/` containing at least a `requirements.md` file.

**Validates: Requirements 11.1, 11.2, 11.3**

### Property 36: Git Ignore Completeness

*For any* valid `.gitignore` file, it should exclude: `bin/`, `coverage.out`, `coverage.html`, `.env`, `node_modules/`, `.idea/`, `.vscode/`, `.DS_Store`, `Thumbs.db`.

**Validates: Requirements 12.1, 12.2, 12.3, 12.4, 12.5, 12.6, 12.7**

### Property 37: Placeholder File Preservation

*For any* directory that should be preserved in Git but is otherwise empty, it should contain a `.gitkeep` file.

**Validates: Requirements 13.4, 13.5, 13.9, 13.10, 13.11, 13.12, 13.13**

### Property 38: Placeholder Code Functionality

*For any* placeholder Go file, it should compile successfully and contain TODO comments indicating future implementation.

**Validates: Requirements 13.1, 13.2, 13.3**

### Property 39: CI Workflow Triggers

*For any* CI workflow configuration, it should trigger on push to main and pull requests to main.

**Validates: Requirements 15.3**

### Property 40: CI Workflow Steps

*For any* CI workflow execution, it should: checkout code, setup Go 1.24, install Mage, and run `mage ci`.

**Validates: Requirements 15.4**

### Property 41: Conditional Docker Build

*For any* CI workflow execution where the ref type is a tag, it should run `mage docker:multiarch`.

**Validates: Requirements 15.5**

### Property 42: Mage Dependency Declaration

*For any* valid go.mod file, it should declare a dependency on `github.com/actualyze-ai/mage`.

**Validates: Requirements 14.1**

### Property 43: Go Sum Integrity

*For any* valid go.sum file, it should contain checksums for all declared dependencies.

**Validates: Requirements 14.2**

### Property 44: Module Tidiness

*For any* valid project state, running `go mod tidy` should not report any missing or unused dependencies.

**Validates: Requirements 14.3**

## Error Handling

### Error Types

```go
// BuildError represents errors during build operations
type BuildError struct {
	Target  string
	Message string
	Cause   error
}

func (e *BuildError) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("build target %s failed: %s: %v", e.Target, e.Message, e.Cause)
	}
	return fmt.Sprintf("build target %s failed: %s", e.Target, e.Message)
}

// DockerError represents errors during Docker operations
type DockerError struct {
	Operation string
	Image     string
	Cause     error
}

func (e *DockerError) Error() string {
	return fmt.Sprintf("docker %s for %s failed: %v", e.Operation, e.Image, e.Cause)
}

// ConfigError represents configuration errors
type ConfigError struct {
	Variable string
	Message  string
}

func (e *ConfigError) Error() string {
	return fmt.Sprintf("configuration error: %s - %s", e.Variable, e.Message)
}
```

### Exit Code Mapping

| Exit Code | Meaning | Example |
|-----------|---------|---------|
| 0 | Success | Build completed successfully |
| 1 | General error | Build failed, test failed |
| 2 | Configuration error | Missing required environment variable |
| 126 | Command not executable | Binary permissions issue |
| 127 | Command not found | Mage or Go not installed |

### Entrypoint Error Handling

```bash
# Exit codes in entrypoint.sh
# 0 - Success
# 1 - Missing required environment variable
# 2 - Configuration generation failed
```

## Testing Strategy

### Test Layer Assignment (MANDATORY)

| Property | Test Layer | Test File | Rationale |
|----------|------------|-----------|-----------|
| Property 1: Mage Target Listing | Integration | `test/integration/mage_test.go` | Requires mage binary execution |
| Property 2: Build Output Determinism | Integration | `test/integration/build_test.go` | Requires Go toolchain |
| Property 3: Cross-Platform Build | Integration | `test/integration/build_test.go` | Requires cross-compilation |
| Property 4: Test Race Detection | Unit | `magefiles/magefile_test.go` | Verify flag construction |
| Property 5: Coverage Report Generation | Integration | `test/integration/coverage_test.go` | Requires test execution |
| Property 6: Lint Timeout | Unit | `magefiles/lint_test.go` | Verify timeout argument |
| Property 7: Format Idempotence | Integration | `test/integration/fmt_test.go` | Requires go fmt execution |
| Property 8: Clean Artifact Removal | Integration | `test/integration/clean_test.go` | Requires filesystem operations |
| Property 9: CI Pipeline Sequencing | Unit | `magefiles/magefile_test.go` | Verify mg.SerialDeps usage |
| Property 10: Docker Build Dependency | Unit | `magefiles/docker_test.go` | Verify mg.Deps usage |
| Property 11: Docker Tag Resolution | Unit | `magefiles/docker_test.go` | Pure function testing |
| Property 12: Multi-Arch Platforms | Unit | `magefiles/docker_test.go` | Verify platform arguments |
| Property 13-15: Dev Mode Config | Unit | `magefiles/docker_test.go` | Verify argument construction |
| Property 16-17: Release Operations | Unit | `magefiles/release_test.go` | Verify version handling |
| Property 18-20: Go Module Structure | Unit | `test/structure_test.go` | File existence checks |
| Property 21-22: Magefiles Structure | Unit | `test/structure_test.go` | File content checks |
| Property 23-25: Component Structure | Unit | `test/structure_test.go` | Directory existence checks |
| Property 26-31: Docker Configuration | Unit | `test/docker_test.go` | Dockerfile parsing |
| Property 32-35: Directory Structure | Unit | `test/structure_test.go` | Directory existence checks |
| Property 36-37: Git Configuration | Unit | `test/git_test.go` | File content checks |
| Property 38: Placeholder Compilation | Integration | `test/integration/compile_test.go` | Requires Go compiler |
| Property 39-41: CI Workflow | Unit | `test/ci_test.go` | YAML parsing |
| Property 42-44: Go Module Integrity | Integration | `test/integration/module_test.go` | Requires go mod tidy |

### Unit Tests (Standard Go Testing)

Test pure logic and configuration validation:

- **Magefiles Logic**: `magefiles/*_test.go`
  - Version resolution logic
  - Argument construction
  - Dependency declarations

- **Structure Validation**: `test/structure_test.go`
  - Directory existence
  - File content patterns
  - Build constraints

### Property-Based Tests (gopter)

Test universal properties across random inputs:

**Property Test 1: Version Normalization**
- **File**: `magefiles/release_property_test.go`
- Generate random version strings
- Apply normalization
- Assert all results start with "v"
- **Validates: Property 16, Requirements 4.7**

**Property Test 2: Docker Tag Resolution**
- **File**: `magefiles/docker_property_test.go`
- Generate random TAG/VERSION combinations
- Resolve tag
- Assert deterministic resolution order
- **Validates: Property 11, Requirements 2.5, 2.6**

### Integration Tests (Shell/Go)

Test actual command execution:

| Target | Test File | Scenarios |
|--------|-----------|-----------|
| `mage build` | `test/integration/build_test.go` | Success, missing source |
| `mage test` | `test/integration/test_test.go` | Pass, fail, race detection |
| `mage lint` | `test/integration/lint_test.go` | Pass, violations |
| `mage clean` | `test/integration/clean_test.go` | With artifacts, without |
| `mage ci` | `test/integration/ci_test.go` | Full pipeline |

### E2E Tests

N/A - No Kubernetes-specific features in skeleton framework.

## Implementation Notes

### Configuration

All configuration via environment variables (12-factor principles):

```bash
# Required for container operation
OPENROUTER_API_KEY=sk-or-v1-xxxxx

# Optional configuration
OPENROUTER_MODEL=anthropic/claude-sonnet-4
GITHUB_TOKEN=ghp_xxxxx
TAVILY_API_KEY=tvly-xxxxx

# Build configuration
TAG=v1.0.0  # Override version for Docker tags
```

### Security Considerations

- **Credential Isolation**: API keys never baked into Docker images; injected at runtime via environment variables
- **Read-Only SSH Mount**: SSH keys mounted read-only in dev mode to prevent accidental modification
- **No Hardcoded Secrets**: All sensitive values loaded from environment
- **Minimal Base Image**: Ubuntu 24.04 provides security updates and minimal attack surface

### Performance Considerations

- **Static Binary Compilation**: `CGO_ENABLED=0` produces portable binaries without runtime dependencies
- **Multi-Stage Docker Builds**: Could be added for smaller production images
- **Parallel Test Execution**: Go's default test parallelism utilized
- **Docker Layer Caching**: Dockerfile ordered for optimal layer caching

## Dependencies

### External Libraries

- **github.com/actualyze-ai/mage**: Build system framework for Go-based build automation

### System Dependencies (Container)

- **Ubuntu 24.04**: Base operating system
- **Node.js 22.x**: MCP server runtime
- **Go 1.24**: Go toolchain for KodeOps MCP server
- **golangci-lint**: Go linting tool (installed in CI)

### MCP Server Dependencies (npm)

- **@modelcontextprotocol/server-github**: GitHub integration
- **@modelcontextprotocol/server-memory**: Persistent memory
- **@anthropic/mcp-server-context7**: Documentation context

---

## 📝 Suggested Memory Persistence

**Type**: Architecture Decision
**Path**: `.basic-memory/decisions/adr-2026-01-11-skeleton-framework-design.md`
**Summary**: Established Mage-based build system with namespaced targets, three-layer OpenCode component hierarchy, and Docker-based development workflow with hot-reloading support. Key decisions include static binary compilation (CGO_ENABLED=0), credential injection at runtime via entrypoint.sh, and magefiles directory organization with build constraints.
