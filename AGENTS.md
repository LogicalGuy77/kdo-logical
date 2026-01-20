# AGENTS.md - KodeOps Repository Context

## Project Overview

KodeOps (`kdo`) is an AI-powered SDLC automation platform built on OpenCode. It transforms ideas into prioritized, actionable backlogs and automates the complete software development lifecycle from ideation to delivery.

**Repository**: `github.com/actualyze-ai/kdo`  
**Language**: Go 1.24  
**License**: Apache 2.0

## Architecture

### Three-Pillar Design

1. **SDLC Automation** - Ideation to backlog (PRFAQ → MRD → PRD → GitHub issues)
2. **Development Workflow** - Branch management, code generation, PR coordination
3. **Business Intelligence** - Automated WBR/MBR/QBR reporting

### Key Components

```
kdo/
├── cmd/kdo/              # CLI entry point (MCP server - placeholder)
├── internal/mcp/         # MCP protocol implementation (placeholder)
├── magefiles/            # Build system (Mage) + Isolated MCP Server
│   ├── magefile.go       # Main build targets
│   ├── mcp-server.go     # Isolated MCP server entry point
│   ├── mcp-isolated.go   # MCP server core logic
│   ├── mcp-tools.go      # MCP tool definitions (26 tools)
│   ├── mcp-executor.go   # Build target execution engine
│   └── mcp-handlers.go   # MCP tool handlers
├── defaults/             # OpenCode components
│   ├── agent/            # AI agent definitions → /root/.opencode/agents/
│   ├── command/          # Slash commands → /root/.opencode/commands/
│   ├── skill/            # Reusable knowledge modules → /root/.opencode/skills/
│   ├── docs/             # Documentation for agents
│   └── templates/        # Document templates → /root/.opencode/templates/
├── docker/               # Container configuration
├── test/                 # Test infrastructure
│   ├── integration/      # Integration tests (build tag: integration)
│   ├── components/       # Component tests
│   └── fixtures/         # Test data
├── docs/                 # Documentation
│   ├── development/      # Architecture & dev guides
│   └── product/          # PRFAQs, use cases, personas
└── specs/                # Implementation specifications
```

## Build System

All builds use [Mage](https://magefile.org) - pure Go, cross-platform.

### Essential Commands

```bash
mage              # Build binary (default target)
mage test:unit    # Run unit tests (includes magefiles with -tags=mage)
mage test:integration  # Run integration tests (-tags=integration)
mage test:property     # Run property-based tests (-tags=mage,property)
mage test:coverage     # Generate coverage report
mage test:all     # Run all test types
mage lint:check   # Run golangci-lint
mage ci           # Full pipeline: lint → test:unit → build
mage dev:start    # Start development container
mage dev:rebuild  # Rebuild and start dev container
mage mcpServer    # Start isolated MCP server for AI assistants
mage build:clean  # Remove build artifacts
```

### Build Targets Reference

| Target | Purpose |
|--------|---------|
| `build:binary` | Build binary for current OS/arch |
| `build:all` | Build for all platforms (linux/darwin/windows, amd64/arm64) |
| `docker:build` | Build all Docker images (prod + dev) |
| `docker:buildProd` | Build production Docker image |
| `docker:buildDev` | Build development Docker image |
| `docker:multiarch` | Build and push multi-arch images |
| `dev:start` | Start interactive dev container |
| `dev:rebuild` | Remove dev image and rebuild from scratch |
| `mcpServer` | Start isolated MCP server for AI assistant integration |
| `release:check` | Validate goreleaser configuration |
| `release:dry` | Dry-run release build locally (no publish) |
| `release:local` | Build release artifacts locally (no publish) |
| `release:publish VERSION` | Tag and push to trigger GitHub release workflow |

## Build System Isolation

### Critical Design Principle

The build system must remain functional even when the main codebase has compilation errors. This prevents the "chicken-and-egg" problem where broken builds prevent access to the very tools needed to fix them.

### Isolation Requirements

#### MCP Server Implementation
- **Location**: All MCP server functionality MUST be implemented within `magefiles/`
- **Build Tags**: Use `//go:build mage` to ensure isolation from main codebase
- **Dependencies**: Only import standard library, Mage framework, and MCP protocol libraries
- **No Main Codebase Imports**: Never import from `internal/`, `cmd/`, or other project packages

#### Execution Model
- **CLI-Based**: Execute Mage targets via subprocess calls (`mage <target>`) rather than Go function calls
- **Independence**: MCP server must be buildable and functional regardless of main codebase state
- **Startup**: Use `mage mcpServer` to start MCP server without main codebase dependency

#### Implementation Guidelines
```go
//go:build mage

package main

import (
    // ✅ ALLOWED: Standard library
    "context"
    "os/exec"
    
    // ✅ ALLOWED: Mage framework
    "github.com/magefile/mage/mg"
    
    // ✅ ALLOWED: MCP protocol libraries
    "github.com/mark3labs/mcp-go/server"
    
    // ❌ FORBIDDEN: Main codebase imports
    // "github.com/actualyze-ai/kdo/internal/mcp"
    // "github.com/actualyze-ai/kdo/cmd/kdo"
)

// MCP server implementation that executes Mage targets via CLI
func MCPServer() error {
    // Execute Mage targets as subprocesses
    cmd := exec.Command("mage", "build:binary")
    return cmd.Run()
}
```

### Benefits of Isolation
- **Reliability**: Build tools always available regardless of codebase state
- **Development Continuity**: Can fix broken builds using AI assistance
- **Reduced Friction**: No circular dependencies between build system and codebase
- **Maintainability**: Clear separation of concerns between build automation and application code

## Testing

### Test Types

| Type | Location | Build Tag | Command |
|------|----------|-----------|---------|
| Unit | `test/*.go`, `magefiles/*_test.go` | `mage` (for magefiles) | `mage test:unit` |
| Integration | `test/integration/*_test.go` | `integration` | `mage test:integration` |
| Property | `magefiles/*_property_test.go` | `mage,property` | `mage test:property` |

### Writing Tests

**Unit tests** (no build tag needed for `test/` package):
```go
// test/example_test.go
package test

func TestExample(t *testing.T) { ... }
```

**Magefiles unit tests** (require `mage` build tag):
```go
//go:build mage

package main

func TestMageFunction(t *testing.T) { ... }
```

**Integration tests** (require `integration` build tag):
```go
//go:build integration

package integration

func TestIntegrationScenario(t *testing.T) { ... }
```

**Property tests** (require `mage,property` build tags, use gopter):
```go
//go:build mage && property

package main

import "github.com/leanovate/gopter"

func TestPropertyExample(t *testing.T) { ... }
```

## CI/CD

### GitHub Actions Workflow (`.github/workflows/ci.yml`)

**Triggers**: Push/PR to `main`

**Jobs**:
1. `ci` - Runs `mage ci` (lint → test → build)
2. `docker` - Builds/pushes multi-arch images (only on tags, after CI passes)

### What CI Runs

- golangci-lint v1.62.2 with 5m timeout
- Unit tests with race detection
- Magefiles tests with `-tags=mage`
- Build verification

### What CI Does NOT Run

- Integration tests (require `-tags=integration`)
- Property tests (require `-tags=mage,property`)

## Dependencies

### Go Dependencies

| Package | Purpose |
|---------|---------|
| `github.com/magefile/mage` | Build system |
| `github.com/leanovate/gopter` | Property-based testing |

### Container Dependencies

- Ubuntu 24.04 base
- Node.js 22.x (for MCP servers)
- Go 1.23.4 (placeholder until 1.24 release)
- Pre-installed MCP servers: GitHub, Memory, Context7

## Code Style

### Go

- Run `mage fmt` before committing
- golangci-lint enforces style (see `.golangci.yml` if present)
- No `//nolint` directives without justification
- No type error suppression (`as any`, `@ts-ignore` equivalents)

### Commit Messages

```
type(scope): description

Types: feat, fix, docs, style, refactor, test, chore
```

## Development Workflow

### First-Time Setup

```bash
go install github.com/magefile/mage@latest
mage setup    # Install golangci-lint
```

### Making Changes

1. Create feature branch
2. Make changes
3. Run `mage ci` locally
4. Commit with conventional commit message
5. Push and create PR

### Developer Mode (Container)

```bash
export OPENROUTER_API_KEY="sk-or-v1-xxxxx"
mage dev:start      # Mounts repo into container with hot-reload for markdown components
```

## Key Files

| File | Purpose |
|------|---------|
| `magefiles/magefile.go` | All build targets |
| `docker/Dockerfile` | Production container |
| `docker/Dockerfile.dev` | Development container |
| `docker/entrypoint.sh` | Container startup script |
| `defaults/opencode.json` | OpenCode base configuration |
| `.goreleaser.yml` | GoReleaser configuration |
| `.golangci.yml` | Linter configuration |

## Environment Variables

KodeOps uses a **hybrid naming convention**:
- **External service credentials**: Standard names (e.g., `OPENROUTER_API_KEY`, `GITHUB_TOKEN`)
- **KDO-specific settings**: `KDO_` prefix (e.g., `KDO_INTEGRATION`, `KDO_SESSION_ID`)

### External Service Credentials

| Variable | Required | Purpose |
|----------|----------|---------|
| `OPENROUTER_API_KEY` | Yes | LLM access via OpenRouter |
| `OPENROUTER_MODEL` | No | Model selection (default: `anthropic/claude-sonnet-4`) |
| `GITHUB_TOKEN` | No | GitHub integration |
| `TAVILY_API_KEY` | No | Web search capabilities |

### Build/Container Variables

| Variable | Required | Purpose |
|----------|----------|---------|
| `TAG` | No | Override Docker image tag |

### KDO Internal Settings

| Variable | Required | Purpose |
|----------|----------|---------|
| `KDO_IMAGE_TAG` | No | Container image tag to use (e.g., `v0.1.0-alpha.3`) |
| `KDO_DEFAULT_MODE` | No | Default start mode (`dev` or `prod`) |
| `KDO_INTEGRATION` | No | Enable integration tests (`1` to enable) |
| `KDO_SESSION_ID` | No | Session ID for memory persistence |
| `KDO_VERBOSE` | No | Enable verbose output |
| `KDO_QUIET` | No | Suppress non-essential output |
| `KDO_NO_COLOR` | No | Disable colored output |
| `KDO_GO_VERSION` | No | Override Go version detection (e.g., `1.24.12` or `base`) |
| `KDO_GO_SKIP_SETUP` | No | Skip development setup (mage/make) on container start |

## Current State

The project is in early development. The MCP server (`cmd/kdo`, `internal/mcp`) contains placeholder implementations. The build system and test infrastructure are functional.

### Implemented

- Mage build system with all targets
- Docker configuration (production + development)
- Test infrastructure (unit, integration, property)
- CI/CD pipeline
- OpenCode defaults structure

### Placeholder/TODO

- SDLC automation workflows
- Business intelligence reporting

## Operational Memory

KodeOps includes a two-layer memory system for AI agents to remember operational knowledge across session compactions.

### Storage Locations

| Layer | Location | Purpose |
|-------|----------|---------|
| Session | `$XDG_STATE_HOME/kdo/sessions/<repo-key>/<session-id>.json` | Temporary per-session issues |
| Repository | `.kdo/lessons-learned.md` | Permanent team-shared lessons |

### CLI Commands

```bash
kdo lesson              # List all repo lessons
kdo lesson list         # List all repo lessons
kdo lesson save <title> # Promote session issue to repo
kdo lesson add          # Add a lesson interactively
kdo lesson remove <title> # Remove a lesson
kdo lesson check        # Show statistics
```

### MCP Tools

The following MCP tools are available for AI agents:

| Tool | Purpose |
|------|---------|
| `remember_issue` | Store an issue in session memory |
| `list_issues` | List all issues in session memory |
| `forget_issue` | Remove an issue from session memory |
| `detect_issues` | Search for matching issues/lessons |
| `add_lesson` | Add a lesson to repo lessons |
| `promote_lesson` | Promote session issue to repo lesson |
| `list_lessons` | List all repo lessons |
| `remove_lesson` | Remove a lesson from repo |
| `check_lessons` | Get repo lessons statistics |

### Memory Limits

| Limit | Value |
|-------|-------|
| Max session issues | 20 |
| Max repo lessons | 50 |
| Max lessons file size | 64KB |
| Max title length | 100 chars |
| Max symptom length | 500 chars |
| Max root cause length | 500 chars |
| Max fix steps | 10 |
| Max fix step length | 200 chars |
| Max files | 10 |
| Max commands | 10 |

### Usage Example

```go
// Remember an issue during debugging
store := memory.NewFileSessionStore(worktreePath, sessionID)
issue := memory.Issue{
    Title:     "Docker build fails on M1",
    Symptom:   "exec format error during build",
    RootCause: "Base image built for amd64 only",
    FixSteps:  []string{"Add --platform linux/amd64 to FROM"},
    Files:     []string{"docker/Dockerfile"},
}
store.Remember(issue)

// Promote to repo lessons when confirmed
lessonStore := memory.NewFileLessonStore(repoRoot)
store.Promote("Docker build fails on M1", lessonStore, false)
```
