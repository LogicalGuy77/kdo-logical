# KodeOps Architecture

> **Document Status**: Living Document  
> **Last Updated**: January 2026  
> **Owner**: KodeOps Team

---

## Table of Contents

1. [Executive Summary](#executive-summary)
2. [Architecture Overview](#architecture-overview)
3. [CLEAN Architecture (Go Codebase)](#clean-architecture-go-codebase)
   - [Layer Hierarchy](#layer-hierarchy)
   - [Directory Structure](#clean-directory-structure)
   - [Entities Layer](#entities-layer)
   - [Use Cases Layer](#use-cases-layer)
   - [Adapters Layer](#adapters-layer)
   - [Frameworks Layer](#frameworks-layer)
   - [Dependency Rule](#dependency-rule)
4. [Deployment Model](#deployment-model)
   - [Design Philosophy](#design-philosophy)
   - [Container Architecture](#container-architecture)
   - [OpenCode Modes: TUI vs CLI](#opencode-modes-tui-vs-cli)
   - [Container Filesystem Structure](#container-filesystem-structure)
   - [OpenCode Configuration Generation](#opencode-configuration-generation)
   - [Component Discovery Mechanism](#component-discovery-mechanism)
   - [Component Loading & Layering](#component-loading--layering)
   - [Bootstrap Process](#bootstrap-process)
4. [Platform Components](#platform-components)
   - [OpenCode Components](#opencode-components)
   - [External MCP Integration](#external-mcp-integration)
   - [KodeOps MCP Server (Go)](#kodeops-mcp-server-go)
   - [OpenCode Plugins](#opencode-plugins)
5. [Key Capabilities](#key-capabilities)
   - [OpenRouter Integration](#openrouter-integration)
   - [Deterministic Task Management](#deterministic-task-management)
6. [Data Flow](#data-flow)
7. [Operations](#operations)
   - [User Onboarding](#user-onboarding)
   - [Configuration Reference](#configuration-reference)
   - [Platform Support](#platform-support)
   - [Developer Mode](#developer-mode)
   - [Security Considerations](#security-considerations)
8. [Appendices](#appendices)
   - [Implementation Roadmap](#implementation-roadmap)
   - [Success Metrics](#success-metrics)
   - [Component Examples](#component-examples)

---

## Executive Summary

KodeOps is an AI-powered SDLC automation platform built as an **OpenCode-first** solution. Rather than building a standalone CLI with embedded AI capabilities, KodeOps maximizes OpenCode's extensibility through agents, commands, skills, plugins, and MCP servers—while leveraging the rich ecosystem of existing external MCPs.

### Design Philosophy

1. **OpenCode-First**: All AI-powered workflows are implemented as OpenCode agents, commands, and skills
2. **External MCP Leverage**: Integrate with proven MCP servers (GitHub, memory, documentation, search) rather than rebuilding
3. **OpenRouter Gateway**: Single API key provides access to 200+ models (Claude, GPT-4, Gemini, Llama, Mistral, etc.)
4. **Go for Infrastructure**: Use Go only for performance-critical, non-AI operations (metrics collection, data processing)
5. **Minimal Custom Code**: Maximize declarative configuration, minimize imperative implementation
6. **Zero-Friction Deployment**: Single binary bootstrap to self-contained Docker dev container
7. **Portable & Reproducible**: Same environment everywhere—local, CI, team members

### Key Decisions

| Decision | Rationale |
|----------|-----------|
| Docker dev container | Zero local dependencies beyond Docker + bash |
| Pre-installed MCPs | Eliminates runtime npm downloads, enables offline use |
| OpenRouter as LLM gateway | Single API key, 200+ models, unified billing, automatic fallbacks |
| Three-layer component hierarchy | Container defaults → User customizations → Project overrides |
| Go MCP server (<3k LOC) | Only for performance-critical operations (git metrics, PDF rendering) |
| Thin plugins, thick MCP | Plugins handle hooks; Go handles heavy lifting |

---

## Architecture Overview

```
┌─────────────────────────────────────────────────────────────────────────────────┐
│                              KodeOps Platform                                    │
│                                                                                  │
│  ┌───────────────────────────────────────────────────────────────────────────┐  │
│  │                         OpenCode Layer (Primary)                           │  │
│  │  ┌─────────────┐ ┌─────────────┐ ┌─────────────┐ ┌─────────────┐         │  │
│  │  │   Agents    │ │  Commands   │ │   Skills    │ │  Plugins    │         │  │
│  │  │ (7 agents)  │ │ (22 cmds)   │ │(10 skills)  │ │(3 plugins)  │         │  │
│  │  └─────────────┘ └─────────────┘ └─────────────┘ └─────────────┘         │  │
│  └───────────────────────────────────────────────────────────────────────────┘  │
│                                      │                                           │
│  ┌───────────────────────────────────┴───────────────────────────────────────┐  │
│  │                      External MCP Servers (Leveraged)                      │  │
│  │  ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────────┐        │  │
│  │  │  GitHub  │ │  Basic   │ │ Context7 │ │  Tavily  │ │Playwright│        │  │
│  │  │   MCP    │ │  Memory  │ │   Docs   │ │  Search  │ │ Browser  │        │  │
│  │  └──────────┘ └──────────┘ └──────────┘ └──────────┘ └──────────┘        │  │
│  │  ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────────┐        │  │
│  │  │  AWS     │ │  grep    │ │   Git    │ │Kubernetes│ │   File   │        │  │
│  │  │  Docs    │ │   App    │ │   Ops    │ │   MCP    │ │  System  │        │  │
│  │  └──────────┘ └──────────┘ └──────────┘ └──────────┘ └──────────┘        │  │
│  └───────────────────────────────────────────────────────────────────────────┘  │
│                                      │                                           │
│  ┌───────────────────────────────────┴───────────────────────────────────────┐  │
│  │                    KodeOps MCP Server (Go - Minimal)                       │  │
│  │  ┌──────────────────┐ ┌──────────────────┐ ┌──────────────────┐           │  │
│  │  │  Git Metrics     │ │  Report Render   │ │  Task Management │           │  │
│  │  │  Collection      │ │  (PDF/HTML)      │ │  (Verification)  │           │  │
│  │  └──────────────────┘ └──────────────────┘ └──────────────────┘           │  │
│  └───────────────────────────────────────────────────────────────────────────┘  │
│                                      │                                           │
│  ┌───────────────────────────────────┴───────────────────────────────────────┐  │
│  │                      LLM Gateway (OpenRouter)                              │  │
│  │                                                                            │  │
│  │    Single API Key → 200+ Models from All Major Providers                  │  │
│  │                                                                            │  │
│  │  ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────────┐        │  │
│  │  │ Claude   │ │  GPT-4o  │ │  Gemini  │ │  Llama   │ │ Mistral  │        │  │
│  │  │ Sonnet/  │ │  GPT-4   │ │  1.5/2.0 │ │  3.1/3.2 │ │  Large   │        │  │
│  │  │ Opus     │ │  o1      │ │  Flash   │ │  405B    │ │  Codestral│       │  │
│  │  └──────────┘ └──────────┘ └──────────┘ └──────────┘ └──────────┘        │  │
│  │                                                                            │  │
│  │  Benefits: Unified billing, automatic fallbacks, usage analytics,         │  │
│  │            rate limit handling, model comparison, cost optimization        │  │
│  └───────────────────────────────────────────────────────────────────────────┘  │
└─────────────────────────────────────────────────────────────────────────────────┘
```

---

## CLEAN Architecture (Go Codebase)

The Go codebase follows Robert C. Martin's CLEAN architecture principles, organizing code into distinct layers with clear boundaries and unidirectional dependencies. This architecture ensures testability, maintainability, and independence from external concerns.

### Layer Hierarchy

Dependencies flow inward only—outer layers depend on inner layers, never the reverse:

```
┌─────────────────────────────────────────────────────────────────┐
│                    Frameworks & Drivers Layer                    │
│  cmd/kdo/ - CLI entry points, Cobra commands, dependency wiring │
└─────────────────────────────────────────────────────────────────┘
                              │
                              ▼
┌─────────────────────────────────────────────────────────────────┐
│                    Interface Adapters Layer                      │
│  internal/adapters/ - Docker, Config, Storage, CLI handlers     │
└─────────────────────────────────────────────────────────────────┘
                              │
                              ▼
┌─────────────────────────────────────────────────────────────────┐
│                       Use Cases Layer                            │
│  internal/usecases/ - Application logic, port interfaces        │
└─────────────────────────────────────────────────────────────────┘
                              │
                              ▼
┌─────────────────────────────────────────────────────────────────┐
│                       Entities Layer                             │
│  internal/entities/ - Domain models, business rules             │
└─────────────────────────────────────────────────────────────────┘
```

### CLEAN Directory Structure

```
internal/
├── entities/                    # Entities Layer - Domain models & business rules
│   ├── container.go             # Container domain model with state transitions
│   ├── lesson.go                # Lesson domain model with validation
│   ├── issue.go                 # Issue domain model with validation
│   ├── session.go               # Session domain model with issue management
│   ├── errors.go                # Domain error types (ValidationError, NotFoundError, etc.)
│   └── *_test.go                # Unit and property tests
│
├── usecases/                    # Use Cases Layer - Application logic
│   ├── ports/                   # Port interfaces (abstractions for external dependencies)
│   │   ├── container.go         # ContainerRepository interface
│   │   ├── config.go            # ConfigProvider interface
│   │   ├── lesson_storage.go    # LessonStorage interface
│   │   └── session_storage.go   # SessionStorage interface
│   │
│   ├── container/               # Container use cases
│   │   ├── start.go             # StartUseCase - container lifecycle
│   │   ├── stop.go              # StopUseCase - graceful shutdown
│   │   ├── list.go              # ListUseCase - container enumeration
│   │   ├── ensure.go            # EnsureUseCase - singleton pattern
│   │   └── *_test.go
│   │
│   ├── lesson/                  # Lesson use cases
│   │   ├── add.go               # AddUseCase - create lessons
│   │   ├── list.go              # ListUseCase - enumerate lessons
│   │   ├── remove.go            # RemoveUseCase - delete lessons
│   │   ├── stats.go             # StatsUseCase - storage statistics
│   │   └── *_test.go
│   │
│   └── session/                 # Session use cases
│       ├── remember.go          # RememberUseCase - store issues
│       ├── promote.go           # PromoteUseCase - issue to lesson
│       └── *_test.go
│
└── adapters/                    # Interface Adapters Layer
    ├── docker/                  # Docker adapter
    │   ├── client.go            # Docker API client wrapper
    │   ├── container.go         # ContainerRepository implementation
    │   ├── mapper.go            # Domain ↔ Docker type mapping
    │   └── *_test.go
    │
    ├── config/                  # Config adapter
    │   ├── viper.go             # Viper-based ConfigProvider
    │   ├── env.go               # Environment variable helpers
    │   └── *_test.go
    │
    ├── storage/                 # Storage adapters
    │   ├── lesson_file.go       # File-based LessonStorage
    │   ├── session_file.go      # File-based SessionStorage
    │   ├── markdown.go          # Markdown parsing/rendering
    │   └── *_test.go
    │
    └── cli/                     # CLI adapters (thin handlers)
        ├── start.go             # Start command handler
        ├── stop.go              # Stop command handler
        ├── status.go            # Status command handler
        ├── lesson.go            # Lesson command handlers
        ├── errors.go            # Error translation
        └── *_test.go
```

### Entities Layer

The innermost layer contains domain models and business rules with **zero external dependencies**.

**Key Entities:**

| Entity | Purpose | Key Methods |
|--------|---------|-------------|
| `Container` | Docker container lifecycle state | `IsRunning()`, `IsManaged()`, `Validate()` |
| `Lesson` | Persistent knowledge record | `Validate()`, `WordCount()`, `Equal()` |
| `Issue` | Ephemeral debugging record | `Validate()`, `ToLesson()` |
| `Session` | AI agent session context | `AddIssue()`, `FindIssue()`, `RemoveIssue()` |

**Domain Errors:**

| Error Type | Description |
|------------|-------------|
| `ValidationError` | Field constraint violation |
| `NotFoundError` | Resource not found |
| `CapacityError` | Storage limit exceeded |

### Use Cases Layer

Contains application-specific business logic and defines port interfaces for external dependencies.

**Port Interfaces:**

| Port | Purpose | Methods |
|------|---------|---------|
| `ContainerRepository` | Container CRUD operations | `Create`, `Start`, `Stop`, `Remove`, `Get`, `List`, `GetRunning` |
| `ConfigProvider` | Configuration access | `GetString`, `GetInt`, `GetBool`, `IsSet` |
| `LessonStorage` | Persistent lesson storage | `Add`, `List`, `Remove`, `Find`, `Stats` |
| `SessionStorage` | Ephemeral session storage | `Load`, `Save` |

**Use Case Pattern:**

```go
// Each use case follows this pattern:
type StartUseCase struct {
    repo   ports.ContainerRepository  // Injected dependency
    config ports.ConfigProvider       // Injected dependency
}

func (uc *StartUseCase) Execute(ctx context.Context, input StartInput) (*StartOutput, error) {
    // 1. Validate input
    // 2. Orchestrate domain operations via ports
    // 3. Return domain result
}
```

### Adapters Layer

Implements port interfaces and handles all external communication.

**Adapter Categories:**

| Category | Adapters | Purpose |
|----------|----------|---------|
| **Docker** | `ContainerAdapter`, `Mapper` | Docker SDK integration, type conversion |
| **Config** | `ViperAdapter`, `EnvHelper` | Viper configuration, environment variables |
| **Storage** | `FileLessonStorage`, `FileSessionStorage` | File-based persistence |
| **CLI** | `StartHandler`, `StopHandler`, etc. | Thin CLI handlers (< 20 lines each) |

**Adapter Responsibilities:**

- Map domain types to/from external formats
- Wrap external errors with context
- Implement port interfaces
- **No business logic** (only data mapping)

### Frameworks Layer

The outermost layer (`cmd/kdo/`) contains:

- Cobra command definitions
- Dependency injection and wiring
- Application entry point
- Signal handling and graceful shutdown

**Dependency Wiring Example:**

```go
// cmd/kdo/start.go
func runStart(cmd *cobra.Command, args []string) error {
    // Wire dependencies
    dockerClient, _ := docker.NewClient()
    containerRepo := docker.NewContainerAdapter(dockerClient)
    configProvider := config.NewViperAdapter()
    startUseCase := container.NewStartUseCase(containerRepo, configProvider)
    handler := cli.NewStartHandler(startUseCase)
    
    // Execute
    return handler.Handle(cmd.Context(), cli.StartArgs{...})
}
```

### Dependency Rule

**Enforced via static analysis tests:**

| Layer | Can Import | Cannot Import |
|-------|------------|---------------|
| Entities | Standard library only | usecases, adapters, cmd |
| Use Cases | entities | adapters, cmd |
| Adapters | entities, usecases/ports | cmd |
| Frameworks | All inner layers | - |

The dependency rule is verified by `test/structure_test.go` which scans import statements to ensure no violations.

---

## Deployment Model

KodeOps uses a **single-binary bootstrap** approach that downloads and runs a completely self-contained Docker dev container. This eliminates installation complexity while ensuring consistent, reproducible environments across all platforms.

### Design Philosophy

1. **Zero Local Dependencies**: Only Docker and bash required on host
2. **Self-Contained Container**: OpenCode (TUI + CLI), all MCPs, Go binaries, and dependencies pre-installed
3. **Dev Container Pattern**: Mounts host filesystem for seamless local development
4. **Credential Isolation**: All secrets passed via environment or config file—never baked into images
5. **Offline-Capable**: Once pulled, works without network (except LLM API calls)
6. **Dual Interface Support**: Both TUI (interactive) and CLI (scriptable) modes available

### Container Architecture

```
┌─────────────────────────────────────────────────────────────────────────────────┐
│                              Host Machine                                        │
│                                                                                  │
│  ┌───────────────────────────────────────────────────────────────────────────┐  │
│  │                         Prerequisites                                      │  │
│  │  ┌─────────────┐ ┌─────────────┐ ┌─────────────────────────────────────┐  │  │
│  │  │   Docker    │ │    Bash     │ │  Credentials (env vars or file)    │  │  │
│  │  │  (Desktop   │ │  (sh/zsh/   │ │  - OPENROUTER_API_KEY (required)   │  │  │
│  │  │   or CLI)   │ │   bash)     │ │  - GITHUB_TOKEN (optional)         │  │  │
│  │  └─────────────┘ └─────────────┘ │  - TAVILY_API_KEY (optional)       │  │  │
│  │                                   └─────────────────────────────────────┘  │  │
│  └───────────────────────────────────────────────────────────────────────────┘  │
│                                      │                                           │
│  ┌───────────────────────────────────┴───────────────────────────────────────┐  │
│  │                     kdo Bootstrap Binary/Script                            │  │
│  │                                                                            │  │
│  │  • Downloads kodeops/kdo:latest container (one-time)                      │  │
│  │  • Mounts current directory as /workspace                                  │  │
│  │  • Injects credentials from environment or ~/.kdo/config.yaml             │  │
│  │  • Starts OpenCode TUI (default) or CLI mode                              │  │
│  └───────────────────────────────────────────────────────────────────────────┘  │
│                                      │                                           │
│  ┌───────────────────────────────────┴───────────────────────────────────────┐  │
│  │                    Docker Container (kodeops/kdo)                          │  │
│  │                                                                            │  │
│  │  ┌─────────────────────────────────────────────────────────────────────┐  │  │
│  │  │                         Pre-installed Components                     │  │  │
│  │  │                                                                      │  │  │
│  │  │  ┌────────────┐ ┌────────────┐ ┌────────────┐ ┌────────────┐       │  │  │
│  │  │  │  OpenCode  │ │ KodeOps Go │ │   Node.js  │ │    Git     │       │  │  │
│  │  │  │ TUI + CLI  │ │  Binaries  │ │  (for MCP) │ │  (2.40+)   │       │  │  │
│  │  │  └────────────┘ └────────────┘ └────────────┘ └────────────┘       │  │  │
│  │  │                                                                      │  │  │
│  │  │  ┌─────────────────────────────────────────────────────────────┐   │  │  │
│  │  │  │                    Pre-installed MCP Servers                 │   │  │  │
│  │  │  │  ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────────┐       │   │  │  │
│  │  │  │  │  GitHub  │ │  Basic   │ │ Context7 │ │  Tavily  │       │   │  │  │
│  │  │  │  │   MCP    │ │  Memory  │ │   Docs   │ │  Search  │       │   │  │  │
│  │  │  │  └──────────┘ └──────────┘ └──────────┘ └──────────┘       │   │  │  │
│  │  │  │  ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────────┐       │   │  │  │
│  │  │  │  │  AWS     │ │  grep    │ │Playwright│ │ KodeOps  │       │   │  │  │
│  │  │  │  │  Docs    │ │   App    │ │ Browser  │ │   MCP    │       │   │  │  │
│  │  │  │  └──────────┘ └──────────┘ └──────────┘ └──────────┘       │   │  │  │
│  │  │  └─────────────────────────────────────────────────────────────┘   │  │  │
│  │  │                                                                      │  │  │
│  │  │  ┌─────────────────────────────────────────────────────────────┐   │  │  │
│  │  │  │                    Volume Mounts                             │   │  │  │
│  │  │  │  /workspace  ←──────────── Host project directory           │   │  │  │
│  │  │  │  /root/.kdo  ←──────────── Host ~/.kdo (config, cache)      │   │  │  │
│  │  │  │  /root/.opencode ←──────── OpenCode components              │   │  │  │
│  │  │  └─────────────────────────────────────────────────────────────┘   │  │  │
│  │  │                                                                      │  │  │
│  │  │  ┌─────────────────────────────────────────────────────────────┐   │  │  │
│  │  │  │              Component Layering (Dynamic Loading)           │   │  │  │
│  │  │  │                                                              │   │  │  │
│  │  │  │  Priority 1: /workspace/.opencode/  (project - highest)     │   │  │  │
│  │  │  │       ↓ overrides                                            │   │  │  │
│  │  │  │  Priority 2: /root/.kdo/opencode/   (user)                  │   │  │  │
│  │  │  │       ↓ overrides                                            │   │  │  │
│  │  │  │  Priority 3: /root/.opencode/       (container - lowest)    │   │  │  │
│  │  │  └─────────────────────────────────────────────────────────────┘   │  │  │
│  │  └─────────────────────────────────────────────────────────────────────┘  │  │
│  └───────────────────────────────────────────────────────────────────────────┘  │
└─────────────────────────────────────────────────────────────────────────────────┘
```

### Container Contents

The Docker image is built with all dependencies pre-installed:

```dockerfile
# Dockerfile (build-time - users don't see this)
FROM ubuntu:24.04

# System dependencies
RUN apt-get update && apt-get install -y \
    curl git ca-certificates \
    && rm -rf /var/lib/apt/lists/*

# Node.js (for MCP servers)
RUN curl -fsSL https://deb.nodesource.com/setup_22.x | bash - \
    && apt-get install -y nodejs

# Go runtime (for KodeOps MCP)
COPY --from=golang:1.24 /usr/local/go /usr/local/go
ENV PATH="/usr/local/go/bin:${PATH}"

# OpenCode CLI and TUI
RUN curl -fsSL https://opencode.dev/install.sh | bash
# Installs both:
#   - opencode     (TUI - interactive terminal interface)
#   - opencode-cli (CLI - non-interactive for scripts/CI)

# Pre-install MCP servers (eliminates runtime npx downloads)
RUN npm install -g \
    @modelcontextprotocol/server-github \
    @anthropic/basic-memory-mcp \
    @context7/mcp-server \
    @tavily/mcp-server \
    @anthropic/grep-app-mcp \
    @aws/docs-mcp \
    playwright

# Install Playwright browsers
RUN npx playwright install --with-deps chromium

# KodeOps Go binaries
COPY kdo /usr/local/bin/kdo
RUN chmod +x /usr/local/bin/kdo

# KodeOps Default Components (Layer 1 - Container Defaults)
COPY embedded/defaults/ /root/.opencode/

# Entrypoint handles credential injection, layer merging, workspace setup
COPY entrypoint.sh /entrypoint.sh
RUN chmod +x /entrypoint.sh

WORKDIR /workspace
ENTRYPOINT ["/entrypoint.sh"]
CMD ["opencode"]  # Default: TUI mode. Use "opencode-cli" for non-interactive
```

### OpenCode Modes: TUI vs CLI

The container includes both OpenCode interfaces to support different workflows:

| Mode | Binary | Use Case | Invocation |
|------|--------|----------|------------|
| **TUI** (default) | `opencode` | Interactive development sessions | `kdo` or `kdo opencode` |
| **CLI** | `opencode-cli` | Scripts, CI/CD pipelines, automation | `kdo opencode-cli <command>` |

#### TUI Mode (Terminal User Interface)

The TUI provides a rich interactive experience:

```bash
# Start interactive session (default)
$ kdo

# Explicit TUI invocation
$ kdo opencode
```

Features:
- Full-screen terminal interface with panels
- Real-time streaming of LLM responses
- Interactive file selection and preview
- Session history and context persistence
- Keyboard shortcuts for common actions

#### CLI Mode (Command Line Interface)

The CLI is designed for non-interactive, scriptable usage:

```bash
# Run a single command and exit
$ kdo opencode-cli /sdlc/prfaq "Build a task management app"

# Pipe input for automation
$ echo "Generate unit tests for auth.go" | kdo opencode-cli

# Use in CI/CD pipelines
$ kdo opencode-cli /dev/review --pr 123

# Generate reports non-interactively
$ kdo opencode-cli /reports/wbr --output weekly-report.pdf
```

Features:
- Single command execution with exit
- Stdin/stdout for piping and redirection
- Machine-parseable output formats (JSON, markdown)
- No TTY required (works in CI environments)
- Quiet mode for scripting (`--quiet`)

#### Mode Selection in Scripts

```bash
#!/usr/bin/env bash
# Example: Automated PRFAQ generation in CI

# Non-interactive execution
kdo opencode-cli /sdlc/prfaq "$FEATURE_DESCRIPTION" \
    --output docs/prfaq.md \
    --format markdown

# Check exit code
if [[ $? -eq 0 ]]; then
    echo "PRFAQ generated successfully"
    git add docs/prfaq.md
    git commit -m "docs: generate PRFAQ for $FEATURE_NAME"
fi
```

### Container Filesystem Structure

The deployed container has a well-defined filesystem layout:

```
/
├── usr/
│   ├── local/bin/
│   │   ├── opencode                    # OpenCode TUI (interactive terminal interface)
│   │   ├── opencode-cli                # OpenCode CLI (non-interactive for scripts/CI)
│   │   └── kdo                         # KodeOps MCP server binary
│   └── lib/node_modules/               # Pre-installed MCP servers (global)
│       ├── @modelcontextprotocol/
│       │   └── server-github/          # GitHub MCP server
│       ├── @anthropic/
│       │   └── basic-memory-mcp/       # Basic Memory MCP
│       ├── @context7/
│       │   └── mcp-server/             # Context7 docs MCP
│       ├── @tavily/
│       │   └── mcp-server/             # Tavily search MCP
│       ├── @anthropic/
│       │   └── grep-app-mcp/           # grep.app MCP
│       ├── @aws/
│       │   └── docs-mcp/               # AWS Docs MCP
│       └── playwright/                  # Playwright browser automation
│
├── etc/
│   └── opencode/                        # Layer 1: Container Defaults (IMMUTABLE)
│       ├── agents/
│       │   ├── product-strategist.md
│       │   ├── requirements-analyst.md
│       │   ├── software-architect.md
│       │   ├── implementer.md
│       │   ├── reviewer.md
│       │   ├── program-manager.md
│       │   └── roadmap.md
│       ├── commands/
│       │   ├── sdlc/
│       │   ├── dev/
│       │   └── reports/
│       ├── skills/
│       │   ├── amazon-prfaq/
│       │   ├── amazon-hld/
│       │   └── requirements-gathering/
│       ├── templates/
│       │   ├── prfaq.md
│       │   ├── prd.md
│       │   └── wbr.md
│       └── base-config.json             # Base MCP config (NO credentials)
│
├── root/
│   ├── .config/
│   │   └── opencode/
│   │       └── opencode.json            # GENERATED at runtime by entrypoint.sh
│   └── .kdo/                            # Volume mount ← Host ~/.kdo
│       ├── config.yaml                  # User credentials & preferences
│       ├── opencode/                    # Layer 2: User Customizations
│       │   ├── agents/
│       │   ├── commands/
│       │   └── skills/
│       └── cache/
│
├── workspace/                           # Volume mount ← Host project directory
│   └── .opencode/                       # Layer 3: Project Overrides (if exists)
│       ├── agents/
│       ├── commands/
│       ├── skills/
│       ├── plugins/
│       └── opencode.json                # Project-specific config (merged)
│
└── entrypoint.sh                        # Runtime config generation script
```

### OpenCode Configuration Generation

OpenCode requires an `opencode.json` configuration file with LLM provider settings and MCP server definitions. Since credentials must never be baked into container images, the **entrypoint script generates this configuration at runtime** from environment variables.

#### Configuration Flow

```
┌─────────────────────────────────────────────────────────────────────────────────┐
│                          Configuration Generation Flow                           │
└─────────────────────────────────────────────────────────────────────────────────┘

  ┌──────────────────────┐     ┌──────────────────────┐     ┌──────────────────────┐
  │   Environment Vars   │     │   ~/.kdo/config.yaml │     │  /root/.config/      │
  │   (Runtime Inject)   │     │   (Host Mounted)     │     │  opencode/           │
  │                      │     │                      │     │  (Template)          │
  │  ANTHROPIC_API_KEY   │     │  provider:           │     │                      │
  │  GITHUB_TOKEN        │     │    default: openai   │     │  MCP server paths    │
  │  TAVILY_API_KEY      │     │    openai:           │     │  Component paths     │
  │  OPENAI_API_KEY      │     │      api_key: xxx    │     │  Default settings    │
  └──────────┬───────────┘     └──────────┬───────────┘     └──────────┬───────────┘
             │                            │                            │
             └────────────────┬───────────┴────────────────────────────┘
                              │
                              ▼
                 ┌────────────────────────┐
                 │    entrypoint.sh       │
                 │                        │
                 │  1. Read base config   │
                 │  2. Read user config   │
                 │  3. Inject credentials │
                 │  4. Merge MCP servers  │
                 │  5. Set component paths│
                 │  6. Write final config │
                 └────────────┬───────────┘
                              │
                              ▼
                 ┌────────────────────────┐
                 │  /root/.config/        │
                 │  opencode/opencode.json│
                 │                        │
                 │  (Complete config with │
                 │   credentials injected)│
                 └────────────────────────┘
```

#### Entrypoint Script

```bash
#!/usr/bin/env bash
# /entrypoint.sh - Generates OpenCode config at container startup

set -euo pipefail

CONFIG_DIR="/root/.opencode"
OUTPUT_FILE="${CONFIG_DIR}/opencode.json"
BASE_CONFIG="/root/.opencode/base-config.json"
USER_CONFIG="/root/.kdo/config.yaml"

mkdir -p "${CONFIG_DIR}"

# Function to read YAML value (simple parser for common cases)
yaml_get() {
    local file="$1" key="$2"
    grep "^${key}:" "$file" 2>/dev/null | cut -d':' -f2- | xargs
}

# Validate OpenRouter API key
validate_openrouter() {
    if [[ -z "${OPENROUTER_API_KEY:-}" ]]; then
        if [[ -f "$USER_CONFIG" ]]; then
            local key
            key=$(yaml_get "$USER_CONFIG" "openrouter.api_key")
            if [[ -n "$key" ]]; then
                export OPENROUTER_API_KEY="$key"
            fi
        fi
    fi
    
    if [[ -z "${OPENROUTER_API_KEY:-}" ]]; then
        echo "ERROR: OPENROUTER_API_KEY is required." >&2
        echo "Get your API key at: https://openrouter.ai/keys" >&2
        exit 1
    fi
}

# Generate the OpenCode configuration
generate_config() {
    validate_openrouter
    
    # Default model can be overridden via env or config
    local default_model="${OPENROUTER_MODEL:-anthropic/claude-sonnet-4-20250514}"
    
    cat > "${OUTPUT_FILE}" << EOF
{
  "provider": {
    "default": "openrouter",
    "openrouter": {
      "api_key": "${OPENROUTER_API_KEY}",
      "base_url": "https://openrouter.ai/api/v1",
      "model": "${default_model}",
      "site_url": "https://kodeops.dev",
      "site_name": "KodeOps"
    }
  },
  "mcp": {
    "github": {
      "type": "stdio",
      "command": ["node", "/usr/lib/node_modules/@modelcontextprotocol/server-github/dist/index.js"],
      "env": {
        "GITHUB_TOKEN": "${GITHUB_TOKEN:-}"
      }
    },
    "memory": {
      "type": "stdio",
      "command": ["node", "/usr/lib/node_modules/@anthropic/basic-memory-mcp/dist/index.js"],
      "env": {
        "MEMORY_PATH": "/root/.kdo/memory"
      }
    },
    "context7": {
      "type": "stdio",
      "command": ["node", "/usr/lib/node_modules/@context7/mcp-server/dist/index.js"]
    },
    "tavily": {
      "type": "stdio",
      "command": ["node", "/usr/lib/node_modules/@tavily/mcp-server/dist/index.js"],
      "env": {
        "TAVILY_API_KEY": "${TAVILY_API_KEY:-}"
      }
    },
    "grep-app": {
      "type": "stdio",
      "command": ["node", "/usr/lib/node_modules/@anthropic/grep-app-mcp/dist/index.js"]
    },
    "aws-docs": {
      "type": "stdio",
      "command": ["node", "/usr/lib/node_modules/@aws/docs-mcp/dist/index.js"]
    },
    "playwright": {
      "type": "stdio",
      "command": ["node", "/usr/lib/node_modules/playwright/mcp/index.js"]
    },
    "kodeops": {
      "type": "stdio",
      "command": ["/usr/local/bin/kdo", "mcp", "serve"]
    }
  },
  "components": {
    "paths": [
      "/workspace/.opencode",
      "/root/.kdo/opencode",
      "/root/.opencode"
    ]
  },
  "plugins": [
    "/root/.opencode/plugins/context-persistence",
    "/root/.opencode/plugins/verification-gates",
    "/root/.opencode/plugins/spec-tracking"
  ]
}
EOF

    # Merge project-level config if exists
    if [[ -f "/workspace/.opencode/opencode.json" ]]; then
        merge_project_config
    fi
}

# Merge project-level overrides
merge_project_config() {
    # Use jq to deep-merge project config over generated config
    # Project can add MCPs, override provider settings, add plugins
    local tmp_file="${OUTPUT_FILE}.tmp"
    jq -s '.[0] * .[1]' "${OUTPUT_FILE}" "/workspace/.opencode/opencode.json" > "${tmp_file}"
    mv "${tmp_file}" "${OUTPUT_FILE}"
}

# Main execution
generate_config

# Execute the command passed to docker run
exec "$@"
```

#### Generated Configuration Example

After entrypoint runs, `/root/.opencode/opencode.json` contains:

```json
{
  "provider": {
    "default": "openrouter",
    "openrouter": {
      "api_key": "sk-or-v1-xxxxx",
      "base_url": "https://openrouter.ai/api/v1",
      "model": "anthropic/claude-sonnet-4-20250514",
      "site_url": "https://kodeops.dev",
      "site_name": "KodeOps"
    }
  },
  "mcp": {
    "github": {
      "type": "stdio",
      "command": ["node", "/usr/lib/node_modules/@modelcontextprotocol/server-github/dist/index.js"],
      "env": {
        "GITHUB_TOKEN": "ghp_xxxxx"
      }
    },
    "memory": {
      "type": "stdio",
      "command": ["node", "/usr/lib/node_modules/@anthropic/basic-memory-mcp/dist/index.js"],
      "env": {
        "MEMORY_PATH": "/root/.kdo/memory"
      }
    },
    "context7": {
      "type": "stdio",
      "command": ["node", "/usr/lib/node_modules/@context7/mcp-server/dist/index.js"]
    },
    "kodeops": {
      "type": "stdio",
      "command": ["/usr/local/bin/kdo", "mcp", "serve"]
    }
  },
  "components": {
    "paths": [
      "/workspace/.opencode",
      "/root/.kdo/opencode", 
      "/root/.opencode"
    ]
  },
  "plugins": [
    "/root/.opencode/plugins/context-persistence",
    "/root/.opencode/plugins/verification-gates"
  ]
}
```

### Component Discovery Mechanism

OpenCode discovers agents, commands, skills, and plugins from multiple paths. KodeOps configures a **search path** where higher-priority locations override lower ones.

#### Path-Based Discovery

The `components.paths` array in `opencode.json` defines the search order:

```json
{
  "components": {
    "paths": [
      "/workspace/.opencode",      // Priority 1: Project (highest)
      "/root/.kdo/opencode",       // Priority 2: User
      "/root/.opencode"            // Priority 3: Container (lowest)
    ]
  }
}
```

#### Discovery Algorithm

```
For each component type (agents, commands, skills):
    
    1. Scan all paths in priority order
    2. Build component registry: {name → {path, priority}}
    3. When name conflicts: higher priority wins
    4. Result: merged view of all available components

Example - Finding "implementer" agent:

    /workspace/.opencode/agents/implementer.md     ✓ FOUND (priority 1) → USE THIS
    /root/.kdo/opencode/agents/implementer.md      ✗ SKIP (overridden)
    /root/.opencode/agents/implementer.md          ✗ SKIP (overridden)

Example - Finding "domain-expert" agent:

    /workspace/.opencode/agents/domain-expert.md   ✓ FOUND (priority 1) → USE THIS
    /root/.kdo/opencode/agents/domain-expert.md    ✗ NOT FOUND
    /root/.opencode/agents/domain-expert.md        ✗ NOT FOUND
```

#### Effective Component List

At runtime, OpenCode sees a **merged view** of all components:

| Component | Source | Path |
|-----------|--------|------|
| `implementer` (agent) | Project override | `/workspace/.opencode/agents/implementer.md` |
| `domain-expert` (agent) | Project addition | `/workspace/.opencode/agents/domain-expert.md` |
| `product-strategist` (agent) | Container default | `/root/.opencode/agents/product-strategist.md` |
| `my-custom-agent` (agent) | User addition | `/root/.kdo/opencode/agents/my-custom-agent.md` |
| `/sdlc/prfaq` (command) | Container default | `/root/.opencode/commands/sdlc/prfaq.md` |
| `/deploy` (command) | Project addition | `/workspace/.opencode/commands/deploy.md` |
| `amazon-prfaq` (skill) | Container default | `/root/.opencode/skills/amazon-prfaq/skill.md` |

#### Environment Variable Alternative

For environments where OpenCode doesn't support path arrays in config, the entrypoint can set environment variables:

```bash
# Alternative: Environment-based component discovery
export OPENCODE_AGENTS_PATH="/workspace/.opencode/agents:/root/.kdo/opencode/agents:/root/.opencode/agents"
export OPENCODE_COMMANDS_PATH="/workspace/.opencode/commands:/root/.kdo/opencode/commands:/root/.opencode/commands"
export OPENCODE_SKILLS_PATH="/workspace/.opencode/skills:/root/.kdo/opencode/skills:/root/.opencode/skills"
export OPENCODE_PLUGINS_PATH="/workspace/.opencode/plugins:/root/.opencode/plugins"
```

### Component Loading & Layering

OpenCode dynamically discovers and loads agents, commands, skills, and plugins from multiple locations. KodeOps uses a **three-layer hierarchy** where project-level definitions can extend or override container defaults.

#### Layer Hierarchy

```
┌─────────────────────────────────────────────────────────────────────────────────┐
│                         Component Resolution Order                               │
│                         (Higher layers override lower)                           │
└─────────────────────────────────────────────────────────────────────────────────┘

┌─────────────────────────────────────────────────────────────────────────────────┐
│  Layer 3: Project-Level (Highest Priority)                                       │
│  Location: /workspace/.opencode/  (mounted from host)                           │
│                                                                                  │
│  • Project-specific agents, commands, skills, plugins                           │
│  • Can OVERRIDE container defaults by using same name                           │
│  • Can EXTEND with new components unique to project                             │
│  • Persists across container restarts (lives on host filesystem)                │
└─────────────────────────────────────────────────────────────────────────────────┘
                                      │
                                      ▼ overrides
┌─────────────────────────────────────────────────────────────────────────────────┐
│  Layer 2: User-Level (Medium Priority)                                          │
│  Location: ~/.kdo/opencode/  (mounted from host ~/.kdo)                         │
│                                                                                  │
│  • User's personal customizations across all projects                           │
│  • Custom agents, commands for personal workflows                               │
│  • Shared skills used across multiple projects                                  │
│  • Persists across container restarts                                           │
└─────────────────────────────────────────────────────────────────────────────────┘
                                      │
                                      ▼ overrides
┌─────────────────────────────────────────────────────────────────────────────────┐
│  Layer 1: Container Defaults (Lowest Priority)                                  │
│  Location: /root/.opencode/  (baked into container image)                       │
│                                                                                  │
│  • KodeOps standard agents (product-strategist, implementer, etc.)             │
│  • KodeOps standard commands (/sdlc/*, /dev/*, /reports/*)                     │
│  • KodeOps standard skills (amazon-prfaq, requirements-gathering, etc.)        │
│  • Cannot be modified at runtime (immutable)                                    │
└─────────────────────────────────────────────────────────────────────────────────┘
```

#### Resolution Rules

| Scenario | Behavior |
|----------|----------|
| Same name at multiple layers | Higher layer wins (project > user > container) |
| Unique name at project layer | Added to available components |
| Component only in container | Used as-is (default behavior) |
| Project removes component | Not possible—can only override with different impl |

#### Directory Structure (All Layers)

```
# Container defaults (immutable, baked in)
/root/.opencode/
├── agents/
│   ├── product-strategist.md
│   ├── requirements-analyst.md
│   ├── software-architect.md
│   ├── implementer.md
│   ├── reviewer.md
│   ├── program-manager.md
│   └── roadmap.md
├── commands/
│   ├── sdlc/
│   │   ├── prfaq.md, prd.md, mrd.md, backlog.md
│   │   ├── concept.md, persona.md, usecase.md
│   │   ├── hla.md, hld.md, lld.md, roadmap.md
│   ├── dev/
│   │   ├── spec.md, design.md, tasks.md
│   │   ├── implement.md, implement-all.md
│   │   ├── feature.md, review.md, status.md
│   └── reports/
│       ├── wbr.md, mbr.md, qbr.md
├── skills/
│   ├── concept/skill.md
│   ├── hla/skill.md
│   ├── hld/skill.md
│   ├── lld/skill.md
│   ├── persona/skill.md
│   ├── prfaq/skill.md
│   ├── requirements-gathering/skill.md
│   ├── task-breakdown/skill.md
│   ├── technical-design/skill.md
│   └── use-case/skill.md
├── templates/
│   ├── prfaq.md, prd.md, mrd.md
│   ├── persona.md, usecase.md
│   ├── epic.md, feature.md, roadmap.md
├── docs/
└── opencode.json

# User customizations (mounted from ~/.kdo/opencode/)
/root/.kdo/opencode/
├── agents/
│   └── my-custom-agent.md        # User's personal agent
├── commands/
│   └── my-workflow.md            # User's personal command
└── skills/
    └── my-company-style/skill.md # Company-specific patterns

# Project customizations (mounted from /workspace/.opencode/)
/workspace/.opencode/
├── agents/
│   ├── implementer.md            # OVERRIDES container default
│   └── domain-expert.md          # Project-specific agent
├── commands/
│   └── deploy.md                 # Project-specific command
├── skills/
│   └── our-api-patterns/skill.md # Project-specific patterns
├── plugins/
│   └── ci-integration/plugin.ts  # Project-specific plugin
├── templates/
│   └── prd.md                    # OVERRIDES container default
└── opencode.json                 # Project configuration
```

#### Configuration Merging

Project-level `opencode.json` is merged with container defaults:

```json
// /workspace/.opencode/opencode.json
{
  // MCP config is MERGED (project can add MCPs, override settings)
  "mcp": {
    "my-custom-mcp": {
      "type": "stdio",
      "command": ["node", "/workspace/tools/my-mcp/index.js"]
    }
  },
  
  // Plugins are MERGED (project plugins added to container defaults)
  "plugins": [
    "./.opencode/plugins/ci-integration"
  ],
  
  // Provider can be overridden at project level
  "provider": {
    "default": "openai"
  }
}
```

### Bootstrap Process

Users download a single script that orchestrates everything:

```bash
#!/usr/bin/env bash
# kdo - KodeOps bootstrap script

set -euo pipefail

VERSION="${KDO_VERSION:-latest}"
IMAGE="ghcr.io/actualyze-ai/kdo:${VERSION}"
CONFIG_DIR="${KDO_CONFIG_DIR:-$HOME/.kdo}"

# Check prerequisites
check_prerequisites() {
    if ! command -v docker &> /dev/null; then
        echo "Error: Docker is required but not installed."
        exit 1
    fi
}

# First-time setup wizard
first_time_setup() {
    echo "KodeOps uses OpenRouter to access 200+ AI models."
    echo "Get your API key at: https://openrouter.ai/keys"
    echo ""
    read -p "Enter your OpenRouter API key: " OPENROUTER_API_KEY
    
    echo "Select your default model:"
    echo "  1) anthropic/claude-sonnet-4 - Recommended"
    echo "  2) openai/gpt-4o"
    echo "  3) google/gemini-1.5-pro"
    echo "  4) meta-llama/llama-3.1-405b"
    # ... save to config ...
}

# Build and run docker command
main() {
    check_prerequisites
    docker pull "$IMAGE" 2>/dev/null || echo "Using cached image"
    load_credentials
    
    # Default to TUI mode, but support CLI mode for scripts
    local cmd="${1:-opencode}"
    shift 2>/dev/null || true
    
    docker run --rm -it \
        -v "$(pwd):/workspace" \
        -v "$CONFIG_DIR:/root/.kdo" \
        -v "$HOME/.ssh:/root/.ssh:ro" \
        -e "OPENROUTER_API_KEY" \
        -e "OPENROUTER_MODEL" \
        -e "GITHUB_TOKEN" \
        -e "TAVILY_API_KEY" \
        "$IMAGE" "$cmd" "$@"
}

# Usage:
#   kdo              → Launches OpenCode TUI (interactive)
#   kdo opencode     → Launches OpenCode TUI (explicit)
#   kdo opencode-cli → Launches OpenCode CLI (non-interactive, for scripts/CI)
#   kdo opencode-cli /sdlc/prfaq "My idea" → Run command non-interactively

main "$@"
```

---

## Platform Components

### OpenCode Components

#### Directory Structure

```
.opencode/
├── agents/                      # AI Agent Definitions (7 agents)
│   ├── product-strategist.md    # PRFAQ, MRD, PRD generation
│   ├── requirements-analyst.md  # EARS requirements specification
│   ├── software-architect.md    # Technical design & architecture
│   ├── implementer.md           # Task execution
│   ├── reviewer.md              # Code review & validation
│   ├── program-manager.md       # Business reviews (WBR/MBR/QBR)
│   └── roadmap.md               # Product roadmap planning
│
├── commands/                    # Slash Commands (22 commands)
│   ├── sdlc/
│   │   ├── prfaq.md            # /sdlc/prfaq - Generate PRFAQ
│   │   ├── mrd.md              # /sdlc/mrd - Generate MRD
│   │   ├── prd.md              # /sdlc/prd - Generate PRD
│   │   ├── usecase.md          # /sdlc/usecase - Generate use case
│   │   ├── persona.md          # /sdlc/persona - Generate persona
│   │   ├── breakdown.md        # /sdlc/breakdown - Work breakdown
│   │   └── backlog.md          # /sdlc/backlog - Populate GitHub
│   ├── dev/
│   │   ├── spec.md             # /dev/spec - Requirements spec
│   │   ├── design.md           # /dev/design - Technical design
│   │   ├── tasks.md            # /dev/tasks - Task breakdown
│   │   ├── implement.md        # /dev/implement - Execute task
│   │   ├── review.md           # /dev/review - Code review
│   │   └── feature.md          # /dev/feature - Full workflow
│   ├── workflow/
│   │   ├── branch.md           # /workflow/branch - Branch management
│   │   ├── pr.md               # /workflow/pr - PR creation
│   │   ├── release.md          # /workflow/release - Release management
│   │   └── sync.md             # /workflow/sync - Sync with upstream
│   └── reports/
│       ├── wbr.md              # /reports/wbr - Weekly Business Review
│       ├── mbr.md              # /reports/mbr - Monthly Business Review
│       └── qbr.md              # /reports/qbr - Quarterly Business Review
│
├── skills/                      # Reusable Knowledge Modules
│   ├── amazon-prfaq/skill.md   # Working backwards methodology
│   ├── amazon-hld/skill.md     # High-level design format
│   ├── amazon-lld/skill.md     # Low-level design format
│   ├── requirements-gathering/skill.md  # EARS syntax patterns
│   ├── technical-design/skill.md        # Correctness properties
│   ├── task-breakdown/skill.md          # Task decomposition patterns
│   ├── code-review/skill.md             # Review checklist & criteria
│   ├── git-workflow/skill.md            # Branch naming, commit messages
│   ├── business-metrics/skill.md        # KPI definitions, calculations
│   └── report-writing/skill.md          # Narrative structure, data viz
│
├── plugins/                     # OpenCode Plugins
│   ├── context-persistence/     # Persist context across sessions
│   ├── verification-gates/      # Validation checkpoints
│   └── spec-tracking/           # Track spec-to-implementation
│
└── templates/                   # Document Templates
    ├── prfaq.md, mrd.md, prd.md
    ├── usecase.md, persona.md
    ├── hld.md, lld.md
    └── wbr.md, mbr.md, qbr.md
```

### External MCP Integration

KodeOps leverages existing, battle-tested MCP servers rather than rebuilding functionality.

#### Core MCP Dependencies

| MCP Server | Purpose | KodeOps Usage |
|------------|---------|---------------|
| **GitHub MCP** | Repository operations | Issue creation, PR management, branch ops, release coordination |
| **Basic Memory** | Persistent knowledge | Project context, conversation history, decision records |
| **Context7** | Documentation lookup | Library docs, API references, best practices |
| **Tavily Search** | Web search | Market research, competitive analysis, technical lookups |
| **grep.app** | Code search | Open source examples, pattern discovery |
| **AWS Docs** | AWS documentation | Cloud architecture references |
| **Playwright** | Browser automation | UI testing, screenshot capture, verification |
| **File System** | Local file operations | Document generation, template rendering |

#### MCP Configuration

```json
{
  "mcp": {
    "github": {
      "type": "stdio",
      "command": ["node", "/usr/lib/node_modules/@modelcontextprotocol/server-github/dist/index.js"],
      "env": { "GITHUB_TOKEN": "${GITHUB_TOKEN}" }
    },
    "memory": {
      "type": "stdio",
      "command": ["node", "/usr/lib/node_modules/@anthropic/basic-memory-mcp/dist/index.js"]
    },
    "context7": {
      "type": "stdio",
      "command": ["node", "/usr/lib/node_modules/@context7/mcp-server/dist/index.js"]
    },
    "tavily": {
      "type": "stdio",
      "command": ["node", "/usr/lib/node_modules/@tavily/mcp-server/dist/index.js"],
      "env": { "TAVILY_API_KEY": "${TAVILY_API_KEY}" }
    },
    "kodeops": {
      "type": "stdio",
      "command": ["/usr/local/bin/kdo", "mcp", "serve"]
    }
  }
}
```

### KodeOps MCP Server (Go)

The KodeOps MCP server provides **only** functionality that cannot be achieved through existing MCPs or OpenCode capabilities.

#### Scope (Minimal)

| Tool | Purpose | Why Not External? |
|------|---------|-------------------|
| `collect_git_metrics` | Aggregate git statistics | Requires efficient git log parsing |
| `render_report` | PDF/HTML from markdown | Requires headless rendering |
| `parse_tasks_file` | Parse tasks.md structure | Deterministic parsing needed |
| `update_task_status` | Atomic task status updates | File locking, atomic writes |
| `run_verification_gate` | Execute checkpoint commands | Process management, timeout handling |

#### Implementation

```go
// cmd/kdo/main.go
package main

import (
    "os"
    "github.com/actualyze-ai/kdo/internal/mcp"
    "github.com/spf13/cobra"
)

func main() {
    rootCmd := &cobra.Command{Use: "kdo", Short: "KodeOps MCP server"}
    
    rootCmd.AddCommand(&cobra.Command{
        Use:   "mcp serve",
        Short: "Start MCP server for OpenCode integration",
        Run: func(cmd *cobra.Command, args []string) {
            server := mcp.NewServer()
            server.Serve(os.Stdin, os.Stdout)
        },
    })
    
    rootCmd.Execute()
}
```

### OpenCode Plugins

Plugins are **thin orchestration layers** that hook into OpenCode's lifecycle events and delegate heavy operations to the Go MCP server.

#### Design Principle: Thin Plugin, Thick MCP

| Responsibility | Plugin (TypeScript) | MCP Server (Go) |
|----------------|---------------------|-----------------|
| Session lifecycle hooks | ✅ | ❌ |
| Tool execution interception | ✅ | ❌ |
| File change detection | ✅ | ❌ |
| MCP tool invocation | ✅ | ❌ |
| Task file parsing | ❌ | ✅ |
| Gate command execution | ❌ | ✅ |
| Atomic file updates | ❌ | ✅ |
| Process/timeout management | ❌ | ✅ |
| Git log parsing | ❌ | ✅ |
| PDF rendering | ❌ | ✅ |

#### Plugin Summary

| Plugin | Purpose | LOC | Hooks Used |
|--------|---------|-----|------------|
| `context-persistence` | Save/restore session context via Basic Memory | ~50 | `onSessionStart`, `onSessionEnd`, `onToolExecution` |
| `verification-gates` | Trigger checkpoint gates via KodeOps MCP | ~80 | `onToolExecution` |
| `spec-tracking` | Warn on untracked file modifications | ~40 | `onToolExecution`, `onSessionIdle` |

---

## Key Capabilities

### OpenRouter Integration

KodeOps uses **OpenRouter** as its LLM gateway, providing access to 200+ models from all major providers through a single API key.

#### Why OpenRouter?

| Benefit | Description |
|---------|-------------|
| **Single API Key** | One key for Claude, GPT-4, Gemini, Llama, Mistral, and 200+ more models |
| **Unified Billing** | Single invoice instead of managing multiple provider accounts |
| **Automatic Fallbacks** | If a model is unavailable, OpenRouter can route to alternatives |
| **Rate Limit Handling** | Built-in retry logic and queue management across providers |
| **Usage Analytics** | Detailed per-model, per-request cost and latency tracking |
| **No Vendor Lock-in** | Switch models instantly without code changes |
| **Cost Optimization** | Compare model costs and choose the best price/performance ratio |

#### Available Models (Examples)

| Provider | Models | Use Case |
|----------|--------|----------|
| **Anthropic** | claude-sonnet-4, claude-opus-4, claude-haiku | Primary reasoning, code generation |
| **OpenAI** | gpt-4o, gpt-4-turbo, o1, o1-mini | Alternative reasoning, structured output |
| **Google** | gemini-1.5-pro, gemini-2.0-flash | Long context, multimodal |
| **Meta** | llama-3.1-405b, llama-3.2-90b | Open source, self-hosting compatible |
| **Mistral** | mistral-large, codestral | European provider, code specialist |
| **DeepSeek** | deepseek-v3, deepseek-coder | Cost-effective coding |

Full model list: https://openrouter.ai/models

#### Per-Agent Model Selection

Agents can specify optimal models for their task type:

```markdown
<!-- .opencode/agents/software-architect.md -->
---
name: software-architect
model: anthropic/claude-sonnet-4-20250514  # Complex reasoning
---
```

```markdown
<!-- .opencode/agents/backlog-manager.md -->
---
name: backlog-manager
model: anthropic/claude-3-5-haiku-20241022  # Fast, structured output
---
```

#### User Override

Users can override the default model or per-agent models:

```json
{
  "provider": {
    "openrouter": {
      "model": "openai/gpt-4o"
    }
  },
  "agents": {
    "software-architect": { "model": "openai/o1" },
    "backlog-manager": { "model": "meta-llama/llama-3.1-70b-instruct" }
  }
}
```

#### Model Routing Examples

```bash
# Use default model (Claude Sonnet 4)
$ kdo

# Override for this session via environment
$ OPENROUTER_MODEL="openai/gpt-4o" kdo

# Use a specific model for cost optimization
$ OPENROUTER_MODEL="meta-llama/llama-3.1-70b-instruct" kdo
```

#### Fallback Configuration

Configure automatic fallbacks for reliability:

```json
{
  "provider": {
    "openrouter": {
      "model": "anthropic/claude-sonnet-4-20250514",
      "fallbacks": [
        "openai/gpt-4o",
        "google/gemini-1.5-pro"
      ]
    }
  }
}
```

### Deterministic Task Management

KodeOps implements a **Kiro-like task management system** that ensures tasks in `tasks.md` complete correctly with automated verification gates.

#### Task File Format

```markdown
<!-- specs/auth-feature/tasks.md -->
# Tasks: Authentication Feature

**Status**: In Progress
**Spec**: [requirements.md](./requirements.md)

## Implementation Tasks

- [x] 1. Set up OAuth2 client configuration
  - **Verifies**: REQ-AUTH-001
  - **Files**: `internal/auth/oauth.go`
  
- [ ] 2. Add user session management
  - **Verifies**: REQ-AUTH-004
  - **Depends**: 1

- [ ] 3. **CHECKPOINT: Unit Tests**
  - **Gate**: `go test ./internal/auth/...`
  - **On Failure**: Block until fixed
```

#### Task States

| State | Marker | Meaning |
|-------|--------|---------|
| Pending | `- [ ]` | Not started |
| In Progress | `- [-]` | Currently executing |
| Complete | `- [x]` | Finished and verified |
| Failed | `- [!]` | Failed verification, needs fix |
| Blocked | `- [~]` | Waiting on dependency |

#### Checkpoint Types

| Checkpoint | Purpose | Gate Command |
|------------|---------|--------------|
| **Unit Tests** | Verify individual components | `go test ./...` |
| **Integration Tests** | Verify component interactions | `go test -tags=integration` |
| **Build** | Ensure compilation succeeds | `go build ./...` |
| **Lint** | Code quality standards | `golangci-lint run` |

---

## Data Flow

### SDLC Automation Flow

```
User                    OpenCode                External MCPs           KodeOps MCP
  │                        │                         │                      │
  │ /sdlc/prfaq "idea"     │                         │                      │
  ├───────────────────────▶│                         │                      │
  │                        │ search_notes            │                      │
  │                        ├────────────────────────▶│ Basic Memory         │
  │                        │◀────────────────────────┤                      │
  │                        │ tavily-search           │                      │
  │                        ├────────────────────────▶│ Tavily               │
  │                        │◀────────────────────────┤                      │
  │                        │ [LLM: Generate PRFAQ]   │                      │
  │                        │ write_note              │                      │
  │                        ├────────────────────────▶│ Basic Memory         │
  │  ✓ PRFAQ generated     │                         │                      │
  │◀───────────────────────┤                         │                      │
```

### Business Intelligence Flow

```
User                    OpenCode                External MCPs           KodeOps MCP
  │                        │                         │                      │
  │ /reports/wbr           │                         │                      │
  ├───────────────────────▶│                         │                      │
  │                        │ collect_git_metrics     │                      │
  │                        ├─────────────────────────│─────────────────────▶│
  │                        │◀────────────────────────│─────────────────────┤│
  │                        │ list_commits            │                      │
  │                        ├────────────────────────▶│ GitHub MCP           │
  │                        │ [LLM: Generate report]  │                      │
  │                        │ render_report           │                      │
  │                        ├─────────────────────────│─────────────────────▶│
  │  ✓ WBR generated       │                         │                      │
  │◀───────────────────────┤                         │                      │
```

---

## Operations

### User Onboarding

#### First-Time Setup

```
$ curl -fsSL https://kodeops.dev/install.sh | bash

  ✓ Downloaded kdo binary to /usr/local/bin/kdo

$ cd my-project
$ kdo

  Checking for updates...
  ✓ Downloaded kodeops/kdo:latest (first time, ~2GB)
  
  No credentials found. Let's set up KodeOps.
  
  KodeOps uses OpenRouter to access 200+ AI models with a single API key.
  
  Get your OpenRouter API key at: https://openrouter.ai/keys
  
  Enter your OpenRouter API key: sk-or-v1-xxxxx
  
  Select your default model:
    1) anthropic/claude-sonnet-4 - Recommended (best reasoning)
    2) openai/gpt-4o - Alternative (fast, multimodal)
    3) google/gemini-1.5-pro - Long context specialist
    4) meta-llama/llama-3.1-405b - Open source
  
  Choice [1]: 1
  
  Enter GitHub token (optional, for GitHub integration): ghp_xxxxx
  
  ✓ Configuration saved to ~/.kdo/config.yaml
  
  Starting KodeOps in /path/to/my-project...
```

#### Project Initialization

```
$ kdo init

  Initializing KodeOps for: my-project
  
  Creating .opencode/ directory structure...
  
  ├── .opencode/
  │   ├── agents/, commands/, skills/, templates/
  │   └── opencode.json
  
  ✓ KodeOps initialized!
  
  Quick start:
    kdo                    # Start interactive session
    kdo /sdlc/prfaq        # Generate a PRFAQ
    kdo /dev/feature       # Start spec-driven development
```

### Configuration Reference

#### Config File Location

```
~/.kdo/
├── config.yaml           # User credentials and preferences
├── cache/                # Image and MCP cache
└── memory/               # Basic Memory data (optional local storage)
```

#### config.yaml Schema

```yaml
# ~/.kdo/config.yaml

# OpenRouter Configuration (required)
openrouter:
  api_key: "sk-or-v1-xxxxx"           # Get yours at https://openrouter.ai/keys
  model: "anthropic/claude-sonnet-4-20250514"  # Default model
  fallbacks:                           # Optional fallback models
    - "openai/gpt-4o"
    - "google/gemini-1.5-pro"

# Per-agent model overrides (optional)
agents:
  software-architect:
    model: "openai/o1"                 # Use o1 for complex architecture
  backlog-manager:
    model: "anthropic/claude-3-5-haiku-20241022"  # Fast model for bulk ops
  reviewer:
    model: "anthropic/claude-sonnet-4-20250514"

# External service credentials
github:
  token: "ghp_xxxxx"
  
tavily:
  api_key: "xxxxx"

# Container settings
container:
  image: "ghcr.io/actualyze-ai/kdo:latest"
  auto_update: true

# Behavior settings
behavior:
  context_persistence: true
  verification_gates: true
  spec_tracking: true
```

#### Environment Variable Overrides

```bash
# Required: OpenRouter API key
export OPENROUTER_API_KEY="sk-or-v1-xxxxx"

# Optional: Override default model
export OPENROUTER_MODEL="openai/gpt-4o"

# External services
export GITHUB_TOKEN="ghp_xxxxx"
export TAVILY_API_KEY="xxxxx"

# Container version
export KDO_VERSION="v1.2.3"  # Pin to specific version
```

### Platform Support

| Platform | Status | Notes |
|----------|--------|-------|
| **macOS (Apple Silicon)** | ✅ Full support | Docker Desktop required |
| **macOS (Intel)** | ✅ Full support | Docker Desktop required |
| **Linux (x86_64)** | ✅ Full support | Docker CLI or Desktop |
| **Linux (ARM64)** | ✅ Full support | Docker CLI or Desktop |
| **Windows (WSL2)** | ✅ Full support | Docker Desktop with WSL2 backend |
| **Windows (native)** | ⚠️ Partial | Requires WSL2 |

#### Container Image Variants

```
ghcr.io/actualyze-ai/kdo:latest          # Multi-arch (auto-selects)
ghcr.io/actualyze-ai/kdo:latest-amd64    # x86_64 specific
ghcr.io/actualyze-ai/kdo:latest-arm64    # ARM64 specific
ghcr.io/actualyze-ai/kdo:v1.2.3          # Version-pinned
ghcr.io/actualyze-ai/kdo:slim            # Minimal (no Playwright)
```

#### Offline Mode

```bash
# Pull image while online
$ kdo --update-only

# Later, work offline (only LLM calls need network)
$ kdo  # Uses cached image

# For fully offline operation, use Ollama
$ export KDO_PROVIDER="ollama"
$ kdo  # All processing local
```

### Developer Mode

Developer mode enables contributors to work on KodeOps itself—modifying container defaults with hot reloading.

#### Use Cases

| Mode | User | Purpose |
|------|------|---------|
| **Normal Mode** | End users | Use KodeOps with project-level customizations |
| **Developer Mode** | KodeOps contributors | Modify KodeOps itself (agents, commands, Go MCP) |

#### Entering Developer Mode

```bash
$ git clone https://github.com/actualyze-ai/kdo.git
$ cd kdo
$ ./scripts/dev.sh
```

#### Hot Reloading Behavior

| Component | Hot Reload? | How It Works |
|-----------|-------------|--------------|
| **Agents** (`.md`) | ✅ Instant | OpenCode re-reads on each invocation |
| **Commands** (`.md`) | ✅ Instant | OpenCode re-reads on each invocation |
| **Skills** (`.md`) | ✅ Instant | OpenCode re-reads on each invocation |
| **Templates** (`.md`) | ✅ Instant | Read at generation time |
| **Plugins** (`.ts`) | ⚠️ Session restart | Requires `exit` and re-run `./scripts/dev.sh` |
| **Go MCP** (`.go`) | ⚠️ Rebuild required | Run `kdo-rebuild` inside container |

#### Developer Workflow

```
1. Clone & Start
   $ git clone https://github.com/actualyze-ai/kdo.git && cd kdo
   $ ./scripts/dev.sh

2. Edit Components (on host, in your editor)
   $ vim embedded/defaults/agents/implementer.md
   # Changes are immediately visible in the container

3. Test Changes (in container)
   > /dev/implement 1 test-feature

4. Edit Go Code (on host)
   $ vim cmd/kdo/main.go

5. Rebuild Go (in container)
   > !kdo-rebuild
   > exit
   $ ./scripts/dev.sh  # Restart

6. Commit & PR
   $ git commit -am "feat: improve implementer agent"
   $ gh pr create
```

### Security Considerations

#### Credential Management

Credentials are managed via environment variables or config file—**never baked into container images**:

```bash
# Option 1: Environment variables (recommended for CI/CD)
export OPENROUTER_API_KEY=sk-or-v1-xxx
export GITHUB_TOKEN=ghp_xxx

# Option 2: Config file (recommended for local development)
# ~/.kdo/config.yaml - permissions set to 600
```

**Security guarantees:**
- Container images contain NO credentials
- Config file permissions are set to 600 (owner-only)
- Credentials are injected at runtime via volume mount or environment
- No credential persistence inside container filesystem

#### Container Isolation

```
┌─────────────────────────────────────────────────────────────────┐
│                    Docker Container                              │
│                                                                  │
│  ┌─────────────┐    ┌─────────────┐    ┌─────────────┐         │
│  │  OpenCode   │────│  MCP        │────│  KodeOps    │         │
│  │  Process    │    │  Servers    │    │  Go MCP     │         │
│  └─────────────┘    └─────────────┘    └─────────────┘         │
│         │                                     │                  │
│  ┌─────────────────────────────────────────────────────────────┐│
│  │                   Volume Mounts (Host ↔ Container)          ││
│  │  /workspace     ←→  Host project directory (read-write)    ││
│  │  /root/.kdo     ←→  Host ~/.kdo (config, memory)           ││
│  │  /root/.ssh     ←→  Host ~/.ssh (read-only, for git)       ││
│  └─────────────────────────────────────────────────────────────┘│
│                                                                  │
│  Network: Only outbound HTTPS to LLM/GitHub APIs                │
└─────────────────────────────────────────────────────────────────┘
```

#### Permission Model

```markdown
<!-- Agent permissions are explicit and minimal -->
---
name: reviewer
tools:
  allow:
    - Read
    - Glob
    - Grep
  deny:
    - Write   # Reviewers don't modify code
    - Edit
    - Bash
    - mcp_github_create_*
---
```

---

## Appendices

### Implementation Roadmap

#### Phase 0: Container & Distribution (Q4 2025)

**Goal**: Zero-friction deployment via self-contained Docker dev container

| Week | Deliverable |
|------|-------------|
| 1-2 | Base Dockerfile: Ubuntu 24.04 + Node.js + Go + Git |
| 3-4 | MCP pre-installation: All MCP servers globally installed |
| 5-6 | Bootstrap script with first-time setup wizard |
| 7-8 | Multi-arch builds, install script, testing |

**Success Criteria**:
- `curl | bash && kdo` works on fresh machine
- Container size < 3GB
- First-time setup < 5 minutes

#### Phase 1: OpenCode Foundation (Q1 2026)

**Goal**: Establish OpenCode-first architecture with external MCP leverage

| Week | Deliverable |
|------|-------------|
| 1-2 | Project scaffolding: `.opencode/` structure, MCP config |
| 3-4 | Core agents: product-strategist, requirements-analyst, backlog-manager |
| 5-6 | SDLC commands: /sdlc/prfaq, /sdlc/prd, /sdlc/backlog |
| 7-8 | Skills library: amazon-prfaq, requirements-gathering |
| 9-12 | Basic Memory & GitHub integration |

#### Phase 2: Development Workflow (Q2 2026)

**Goal**: Spec-driven development automation

| Week | Deliverable |
|------|-------------|
| 1-4 | Dev commands: /dev/spec, /dev/design, /dev/tasks, /dev/implement |
| 5-8 | Verification gates: KodeOps MCP tools, gates plugin |
| 9-12 | Workflow commands: /workflow/branch, /workflow/pr |

#### Phase 3: Business Intelligence (Q3 2026)

**Goal**: Automated reporting with minimal custom code

| Week | Deliverable |
|------|-------------|
| 1-4 | KodeOps MCP (Go): Git metrics, PDF rendering |
| 5-8 | Report commands: /reports/wbr, /reports/mbr, /reports/qbr |
| 9-12 | Dashboard commands, predictive analytics |

### Success Metrics

| Category | Metric | Target |
|----------|--------|--------|
| **Deployment** | Time to First Session | <5 min |
| | Prerequisites | 2 (Docker + bash) |
| | Container Size | <3GB |
| | Offline Capability | 100% (except LLM API) |
| **Architecture** | LLM Provider Agnostic | 100% |
| | External MCP Usage | >80% |
| | Custom Go Code | <3k LOC |
| | OpenCode Components | 40+ |
| **User Value** | Planning Time Reduction | 95% |
| | Report Generation | <5 min |

### Component Examples

For detailed component examples (agents, commands, skills, plugins), see:
- [Agent Examples](#agent-examples) - Full agent definition syntax
- [Command Examples](#command-examples) - Slash command workflows
- [Skill Examples](#skill-examples) - Reusable knowledge modules
- [Plugin Examples](#plugin-examples) - OpenCode lifecycle hooks

---

## Conclusion

This architecture maximizes KodeOps value by:

1. **OpenCode-First**: All AI workflows as agents, commands, skills
2. **External MCP Leverage**: GitHub, memory, search from proven servers
3. **LLM Provider Agnostic**: Per-agent model recommendations, fully user-overridable
4. **Minimal Custom Code**: Go only for performance-critical operations
5. **Declarative Configuration**: Markdown over TypeScript where possible
6. **Zero-Friction Deployment**: Single binary bootstrap to self-contained Docker dev container
7. **Portable & Reproducible**: Same environment everywhere—local, CI, team members

The result is a maintainable, extensible system that:
- Evolves with the OpenCode ecosystem rather than fighting against it
- Requires only Docker and bash as prerequisites
- Works offline once the container is pulled
- Keeps all credentials externalized and user-controlled
- Provides consistent developer experience across all platforms
