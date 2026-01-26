---
inclusion: always
---
# Technology Stack

## Language & Runtime

- **Go 1.24+** (toolchain go1.24.12)
- Module: `github.com/actualyze-ai/kdo`
- **Container-First Design**: Zero-dependency Docker deployment with OpenCode inside

## Core Dependencies

### CLI Framework & UI
- `github.com/spf13/cobra` - CLI command structure and argument parsing
- `github.com/charmbracelet/lipgloss` - Terminal styling and layout
- `github.com/muesli/termenv` - Terminal environment detection
- `golang.org/x/term` - Terminal utilities

### Docker Integration
- `github.com/docker/docker` - Docker Engine API client
- `github.com/containerd/errdefs` - Container error definitions
- Container lifecycle management (start, stop, exec, attach, logs)

### Configuration Management (12-Factor Compliant)
- `github.com/spf13/viper` - Configuration with environment variable support
- `gopkg.in/yaml.v3` - YAML configuration parsing
- All configuration via environment variables with sensible defaults

### Model Context Protocol (MCP)
- `github.com/mark3labs/mcp-go` - MCP protocol implementation
- JSON-RPC based tool registration and execution
- Stdio transport for container communication

### Testing & Quality
- `github.com/leanovate/gopter` - Property-based testing library
- `github.com/rogpeppe/go-internal` - Test utilities
- Standard `testing` package with table-driven tests

### Build System
- `github.com/actualyze-ai/mage` - Pure Go build automation

## Build System

The project uses **Mage** for build automation—pure Go, cross-platform, no shell scripts.

### Essential Commands

```bash
# Build binary for current platform
mage build:binary

# Build for all platforms
mage build:all

# Run unit tests (includes magefiles)
mage test:unit

# Run integration tests (requires KDO_INTEGRATION=1)
mage test:integration

# Run property-based tests
mage test:property

# Run linter
mage lint:check

# Full CI pipeline
mage ci

# Build Docker images
mage docker:build

# Start dev container
mage dev:start

# Clean artifacts
mage build:clean
```

### Build Targets Reference

| Namespace | Target | Purpose |
|-----------|--------|---------|
| `build` | `binary` | Build for current OS/arch |
| `build` | `all` | Build for all platforms |
| `build` | `clean` | Remove build artifacts |
| `test` | `unit` | Unit tests with race detection |
| `test` | `integration` | Integration tests |
| `test` | `property` | Property-based tests |
| `test` | `coverage` | Generate coverage report |
| `test` | `all` | Run all test types |
| `lint` | `check` | Run golangci-lint |
| `lint` | `fmt` | Format Go files |
| `lint` | `sanity` | Quick validation (fmt + lint + unit) |
| `docker` | `buildProd` | Production image |
| `docker` | `buildDev` | Development image |
| `docker` | `build` | Both images |
| `docker` | `push` | Push to GHCR |
| `docker` | `multiarch` | Multi-arch build and push |
| `dev` | `start` | Start dev container |
| `dev` | `rebuild` | Rebuild dev image |
| `release` | `check` | Validate goreleaser config |
| `release` | `dry` | Dry-run release |
| `release` | `local` | Build artifacts locally |
| `release` | `publish` | Tag and push for release |
| `release` | `e2e` | End-to-end release validation |

### Build System Isolation (CRITICAL)

**Core Principle**: The build system must remain functional during main codebase build failures.

#### MCP Server Requirements
- **Location**: All MCP server code MUST be in `magefiles/` directory
- **Build Tags**: Use `//go:build mage` for complete isolation
- **Dependencies**: Only standard library + Mage + MCP protocol libraries
- **Execution**: CLI subprocess calls (`mage <target>`) not Go function imports
- **Forbidden**: Never import from `internal/`, `cmd/`, or main codebase packages

#### Implementation Pattern
```go
//go:build mage

package main

// ✅ ALLOWED imports
import (
    "context"
    "os/exec"
    "github.com/actualyze-ai/mage/mg"
    "github.com/mark3labs/mcp-go"
)

// ❌ FORBIDDEN imports
// "github.com/actualyze-ai/kdo/internal/mcp"
// "github.com/actualyze-ai/kdo/cmd/kdo"

func MCPServer() error {
    // Execute via CLI to maintain isolation
    return exec.Command("mage", "build:binary").Run()
}
```

#### Benefits
- **Reliability**: Build tools always available
- **Development Continuity**: Can fix broken builds with AI assistance
- **Zero Circular Dependencies**: Build system independent of codebase state

## Architecture Patterns

### Container-First Design
- Single binary (`kdo`) bootstraps Docker container
- OpenCode runs inside container with all dependencies
- Hot-reload for markdown components (agents, commands, skills)
- Credentials injected at runtime via environment variables

### Three-Pillar Architecture
- **SDLC Automation**: Ideation to backlog (commands in `defaults/command/sdlc/`)
- **Development Workflow**: Code generation and review (commands in `defaults/command/dev/`)
- **Business Intelligence**: Reporting and analytics (commands in `defaults/command/reports/`)

### 12-Factor App Compliance
- **Configuration**: All settings via environment variables
- **Dependencies**: Explicit declaration in go.mod
- **Processes**: Stateless CLI execution
- **Logs**: All output to stdout/stderr
- **Disposability**: Fast startup, graceful shutdown

### CLEAN Architecture
- **Entities**: Domain models in internal packages
- **Use Cases**: Business logic in command handlers
- **Interface Adapters**: Docker client, MCP handlers
- **Frameworks**: Cobra CLI, Docker SDK

## Environment Configuration

KodeOps uses a **hybrid naming convention**:
- **External service credentials**: Standard names (e.g., `OPENROUTER_API_KEY`)
- **KDO-specific settings**: `KDO_` prefix (e.g., `KDO_INTEGRATION`)

### Required Environment Variables
```bash
# AI Provider (via OpenRouter)
OPENROUTER_API_KEY=sk-or-v1-xxxxx    # Required for LLM access

# Optional: Model selection
OPENROUTER_MODEL=anthropic/claude-sonnet-4
```

### Optional Environment Variables
```bash
# GitHub Integration
GITHUB_TOKEN=ghp_xxxxx              # GitHub API access

# Web Search
TAVILY_API_KEY=tvly-xxxxx           # Web search capabilities

# Container Configuration
TAG=latest                          # Docker image tag override

# KDO Internal Settings (use KDO_ prefix)
KDO_IMAGE_TAG=v0.1.0-alpha.3        # Container image tag (for testing pre-releases)
KDO_INTEGRATION=1                   # Enable integration tests
KDO_SESSION_ID=abc123               # Session ID for memory persistence
KDO_DEFAULT_MODE=dev                # Default start mode
KDO_VERBOSE=true                    # Enable verbose output
KDO_QUIET=false                     # Suppress non-essential output
KDO_NO_COLOR=false                  # Disable colored output
KDO_GO_VERSION=1.24.12               # Override Go version detection (or "base" to skip sync)
KDO_GO_SKIP_SETUP=1                 # Skip development setup (mage/make) on container start
```

## Code Quality Tools

### golangci-lint Configuration
Pre-configured linters (see `.golangci.yml`):
- `govet` - Official Go static analysis
- `staticcheck` - Advanced static analysis
- `errcheck` - Unchecked error detection
- `gosimple` - Code simplification
- `ineffassign` - Ineffectual assignment detection
- `unused` - Unused code detection
- `gofmt` - Standard Go formatting
- `goimports` - Import organization
- `revive` - Configurable style checking

Version: v1.62.2 (5 minute timeout)

## Testing Strategy

### Unit Testing
- Table-driven tests for multiple test cases
- Co-located with source files (`*_test.go`)
- Race detection enabled (`-race` flag)
- Magefiles tests require `-tags=mage`

### Property-Based Testing
- Uses gopter library
- Tests in `*_property_test.go` files
- Require `-tags=property` (or `-tags=mage,property` for magefiles)
- Validates invariants across random inputs

### Integration Testing
- Require `KDO_INTEGRATION=1` environment variable
- Require `-tags=integration` build tag
- Test real Docker operations and container lifecycle
- Located in `test/integration/`

## Deployment & Distribution

### Binary Distribution
- Cross-platform builds (linux/darwin/windows, amd64/arm64)
- GoReleaser for automated releases
- GitHub Releases with checksums

### Container Distribution
- Production image: `ghcr.io/actualyze-ai/kdo:TAG`
- Development image: `ghcr.io/actualyze-ai/kdo-dev:TAG`
- Multi-arch support (amd64, arm64)
- Pre-installed MCP servers (GitHub, Memory, Context7, etc.)

### Installation Methods
```bash
# Direct download
curl -sSL https://install.kodeops.dev | sh

# Go install
go install github.com/actualyze-ai/kdo/cmd/kdo@latest

# Docker (container only)
docker pull ghcr.io/actualyze-ai/kdo:latest
```

## Security Considerations

### Credential Management
- All credentials via environment variables
- Never baked into container images
- Injected at runtime via `docker run -e`

### Container Security
- Non-root user where possible
- Minimal base image (Ubuntu 24.04)
- Read-only mounts for sensitive directories (`.ssh:ro`)

### Network Security
- TLS/HTTPS for all external API communications
- OpenRouter as single gateway for AI providers
