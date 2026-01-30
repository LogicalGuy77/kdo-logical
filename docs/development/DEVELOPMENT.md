# KodeOps Development Guide

> **Document Status**: Living Document  
> **Last Updated**: January 2026  
> **Owner**: KodeOps Team

---

## Table of Contents

1. [Introduction](#introduction)
2. [Prerequisites](#prerequisites)
3. [Development Environment Setup](#development-environment-setup)
   - [Quick Start](#quick-start)
   - [Repository Structure](#repository-structure)
   - [Mage Build System](#mage-build-system)
   - [Isolated MCP Server](#isolated-mcp-server)
   - [Git Hooks](#git-hooks)
   - [Developer Mode](#developer-mode)
4. [Component Development](#component-development)
   - [Agents](#agents)
   - [Commands](#commands)
   - [Skills](#skills)
   - [Plugins (Future)](#plugins-future)
   - [Go MCP Server](#go-mcp-server)
5. [Testing](#testing)
   - [Testing OpenCode Components](#testing-opencode-components)
   - [Testing Go Code](#testing-go-code)
   - [Integration Testing](#integration-testing)
6. [Build & Release](#build--release)
   - [Building the Docker Image](#building-the-docker-image)
   - [Local Development Build](#local-development-build)
   - [CI/CD Pipeline](#cicd-pipeline)
   - [Release Process](#release-process)
7. [Contributing Guidelines](#contributing-guidelines)
   - [Code Style](#code-style)
   - [Commit Messages](#commit-messages)
   - [Pull Request Process](#pull-request-process)
8. [Troubleshooting](#troubleshooting)

---

## Introduction

KodeOps is built as an **OpenCode-first** platform. This means most functionality is implemented as declarative OpenCode components (agents, commands, skills) rather than imperative code. Only performance-critical operations are implemented in Go.

**Development Mindset:**
- Prefer markdown-based components over code when possible
- Leverage existing MCP servers instead of building new ones
- Keep the Go MCP server minimal (<3k LOC)
- Test components in isolation before integration
- **Mage-first**: All build, test, lint, and CI tasks are driven by Go via Mage

### Why Mage?

KodeOps uses [Mage](https://magefile.org) as its build system instead of Make or shell scripts:

| Benefit | Description |
|---------|-------------|
| **Pure Go** | Build logic is Go code, not shell scripts |
| **Type Safety** | Compile-time checks for build targets |
| **Cross-Platform** | Works identically on macOS, Linux, Windows |
| **Dependency Management** | Uses `mg.Deps()` for parallel, deduplicated task execution |
| **IDE Support** | Full autocomplete and refactoring support |
| **Testable** | Build logic can be unit tested |
| **No External Tools** | Only requires Go—no make, bash, or other dependencies |

---

## Prerequisites

### Required Tools

| Tool | Version | Purpose |
|------|---------|---------|
| **Go** | 1.25+ | Build system (Mage) and Go MCP server |
| **Docker** | 20.10+ | Container runtime for dev environment |
| **Git** | 2.40+ | Version control |

**Note:** Node.js is only needed inside the container for MCP servers. It's pre-installed in the dev container.

### Required Accounts & API Keys

| Service | Purpose | Required |
|---------|---------|----------|
| **OpenRouter** | LLM API access | Yes |
| **GitHub** | Repository access, GitHub MCP | Recommended |
| **Tavily** | Web search capabilities | Optional |

### Verify Prerequisites

```bash
# Check Go (required for Mage build system)
go version
# go version go1.25.6 or higher

# Check Docker
docker --version
# Docker version 24.0.0 or higher

# Check Git
git --version
# git version 2.40.0 or higher

# Install Mage (if not already installed)
go install github.com/actualyze-ai/mage@latest

# Verify Mage
mage -version
# Mage Build Tool v1.15.0

# Install development dependencies (golangci-lint, etc.)
mage setup
```

---

## Development Environment Setup

### OpenCode Development Setup

KodeOps is built on OpenCode, and you can use OpenCode to develop kdo itself by configuring it to use the repository's default templates.

#### Configuring OPENCODE_CONFIG_DIR

The `OPENCODE_CONFIG_DIR` environment variable tells OpenCode where to find its configuration and templates. For kdo development, point it to the `embedded/defaults/` directory:

```bash
# Navigate to kdo repository
cd /path/to/kdo

# Set OpenCode configuration directory
export OPENCODE_CONFIG_DIR="$(pwd)/embedded/defaults"

# Add to your shell profile for persistence
echo 'export OPENCODE_CONFIG_DIR="/path/to/kdo/embedded/defaults"' >> ~/.bashrc  # or ~/.zshrc
```

#### What This Enables

When `OPENCODE_CONFIG_DIR` points to `embedded/defaults/`, OpenCode loads:

| Component | Location | Available As |
|-----------|----------|--------------|
| **Agents** | `embedded/defaults/agents/*.md` | `@implementer`, `@reviewer`, `@software-architect`, etc. |
| **Commands** | `embedded/defaults/commands/**/*.md` | `/dev/implement`, `/dev/review`, `/sdlc/design`, etc. |
| **Skills** | `embedded/defaults/skills/*/skill.md` | Referenced by agents and commands |
| **Templates** | `embedded/defaults/templates/*.md` | Used for document generation |
| **Config** | `embedded/defaults/opencode.json` | Base OpenCode configuration |

#### Development Workflow with OpenCode

```bash
# 1. Set up OpenCode configuration
export OPENCODE_CONFIG_DIR="$(pwd)/embedded/defaults"

# 2. Start your OpenCode-enabled editor or CLI
# (Kiro, Cursor, or other OpenCode-compatible tool)

# 3. Use kdo's agents for development
@implementer Implement the authentication feature from specs/auth.md

# 4. Use kdo's commands
/dev/review                    # Review code changes
/dev/design "rate limiting"    # Generate technical design
/dev/implement 1 my-feature    # Implement a specific task

# 5. Use kdo's SDLC commands
/sdlc/prfaq "new feature idea"
/sdlc/design
```

#### Dogfooding Benefits

Using kdo to develop kdo provides several advantages:

1. **Real-world testing**: Validate that kdo's workflows work for actual development
2. **Rapid iteration**: Test changes to agents/commands immediately
3. **Better UX**: Experience what users experience
4. **Documentation**: Living examples of how to use kdo
5. **Quality**: Catch issues before users do

#### Directory Structure

```
embedded/defaults/            # OpenCode configuration root (embedded in binary)
├── opencode.json            # Base configuration
├── agents/                  # AI agent definitions
│   ├── implementer.md       # Code implementation agent
│   ├── reviewer.md          # Code review agent
│   ├── software-architect.md # Architecture agent
│   ├── product-strategist.md
│   ├── requirements-analyst.md
│   ├── program-manager.md
│   └── roadmap.md
├── commands/                # Slash commands
│   ├── dev/                 # Development workflow commands
│   │   ├── implement.md
│   │   ├── implement-all.md
│   │   ├── review.md
│   │   ├── design.md
│   │   ├── spec.md
│   │   ├── feature.md
│   │   ├── tasks.md
│   │   └── status.md
│   ├── sdlc/                # SDLC automation commands
│   │   ├── prfaq.md
│   │   ├── concept.md
│   │   ├── persona.md
│   │   ├── usecase.md
│   │   ├── hla.md
│   │   ├── hld.md
│   │   ├── lld.md
│   │   └── roadmap.md
│   └── reports/             # Business intelligence commands
│       ├── wbr.md
│       ├── mbr.md
│       └── qbr.md
├── skills/                  # Reusable knowledge modules
│   ├── concept/
│   ├── prfaq/
│   ├── persona/
│   ├── use-case/
│   ├── hla/
│   ├── hld/
│   ├── lld/
│   ├── requirements-gathering/
│   ├── task-breakdown/
│   └── technical-design/
└── templates/               # Document templates
    ├── prfaq.md
    ├── mrd.md
    ├── prd.md
    ├── persona.md
    ├── usecase.md
    ├── roadmap.md
    ├── epic.md
    └── feature.md
```

#### Differences: embedded/defaults/ vs .opencode/

| Directory | Purpose | Audience | Customization |
|-----------|---------|----------|---------------|
| `embedded/defaults/` | Generic templates that ship with kdo (embedded in binary) | kdo users | Generic, broadly applicable |
| `.opencode/` (planned) | kdo-specific development templates | kdo contributors | Tailored for Go/CLI/Docker development |

The `embedded/defaults/` directory contains templates designed for general use and are embedded into the kdo binary. Future kdo-specific development workflows will be added to optimize for Go/CLI/Docker development patterns.

#### Troubleshooting

**OpenCode not finding templates:**
```bash
# Verify OPENCODE_CONFIG_DIR is set
echo $OPENCODE_CONFIG_DIR

# Verify it points to the correct directory
ls -la $OPENCODE_CONFIG_DIR

# Should show: agents/, commands/, skills/, templates/, opencode.json
```

**Templates not updating:**
```bash
# OpenCode caches templates - restart your editor/CLI
# Or clear the cache (location varies by tool)
```

**Wrong templates loading:**
```bash
# Check for conflicting OPENCODE_CONFIG_DIR in shell profile
grep OPENCODE_CONFIG_DIR ~/.bashrc ~/.zshrc

# Unset and reset
unset OPENCODE_CONFIG_DIR
export OPENCODE_CONFIG_DIR="$(pwd)/embedded/defaults"
```

### Quick Start

```bash
# 1. Clone the repository
git clone https://github.com/actualyze-ai/kdo.git
cd kdo

# 2. Install development dependencies (one-time setup)
go install github.com/actualyze-ai/mage@latest
mage setup

# 3. Set up credentials
export OPENROUTER_API_KEY="sk-or-v1-xxxxx"
export GITHUB_TOKEN="ghp_xxxxx"  # Optional but recommended

# 4. List available Mage targets
mage -l

# 5. Start developer mode
mage dev:start

# You're now inside the KodeOps container with hot-reloading enabled
```

### Repository Structure

```
kdo/
├── magefiles/                    # Mage build system
│   ├── magefile.go              # Main build targets
│   ├── mcp-server.go            # Isolated MCP server entry point
│   ├── mcp-isolated.go          # MCP server core logic
│   ├── mcp-tools.go             # MCP tool definitions
│   ├── mcp-executor.go          # Build target execution engine
│   └── mcp-handlers.go          # MCP tool handlers
│
├── cmd/
│   └── kdo/
│       └── main.go              # Go CLI entry point
│
├── internal/                     # Go internal packages
│   ├── mcp/                     # MCP server implementation
│   │   ├── server.go            # MCP protocol handling
│   │   ├── tools.go             # Tool definitions
│   │   └── handlers/            # Tool handlers
│   │       ├── git_metrics.go
│   │       ├── render_report.go
│   │       └── task_management.go
│   └── common/                  # Shared utilities
│
├── embedded/defaults/            # Container default components (Layer 1, embedded in binary)
│   ├── agents/                  # Default agent definitions (7 agents)
│   │   ├── product-strategist.md
│   │   ├── requirements-analyst.md
│   │   ├── software-architect.md
│   │   ├── implementer.md
│   │   ├── reviewer.md
│   │   ├── program-manager.md
│   │   └── roadmap.md
│   ├── command/                 # Default slash commands
│   │   ├── sdlc/
│   │   ├── dev/
│   │   └── reports/
│   ├── skill/                   # Default skills
│   │   ├── prfaq/
│   │   ├── hld/
│   │   └── requirements-gathering/
│   └── templates/               # Document templates
│
├── docker/
│   ├── Dockerfile               # Multi-target container build (production + development)
│   └── entrypoint.sh            # Container entrypoint script
│
├── docs/
│   ├── development/
│   │   ├── architecture.md      # Architecture documentation
│   │   └── development.md       # This file
│   └── product/                 # Product documentation
│
├── test/
│   ├── components/              # Component tests
│   ├── integration/             # Integration tests
│   └── fixtures/                # Test fixtures
│
├── go.mod                       # Go module definition
└── go.sum                       # Go dependencies
```

### Mage Build System

All build, test, lint, and release operations are defined in Go using Mage.

#### Available Targets

```bash
# List all available targets
mage -l

Targets:
  build:binary*    Build the kdo binary for current OS/arch
  build:all        Build for all platforms
  build:clean      Remove build artifacts
  
  dev:start        Start developer mode (interactive container)
  dev:rebuild      Rebuild dev container image
  
  mcpServer        Start isolated MCP server for AI assistants
  
  docker:build     Build all Docker images (prod + dev)
  docker:buildProd Build production Docker image
  docker:buildDev  Build development Docker image
  docker:push      Push image to registry
  docker:multiarch Build multi-architecture image
  
  test:unit        Run unit tests only
  test:integration Run integration tests
  test:property    Run property-based tests
  test:coverage    Run tests with coverage report
  test:all         Run all test types
  
  lint:check       Run all linters
  lint:fmt         Format Go code
  lint:sanity      Quick validation (fmt + lint + unit)
  
  release:check    Validate goreleaser config
  release:dry      Dry-run release
  release:local    Build artifacts locally
  release:publish  Tag and push for release
  
  hooks:install    Install pre-commit and pre-push hooks
  hooks:uninstall  Remove kdo-managed hooks
  hooks:status     Display hook installation status
  
  ci               Run full CI pipeline (lint, test, build)
  setup            Install development dependencies
```

#### Running Targets

```bash
# Run a single target
mage build:binary

# Run a namespaced target
mage docker:build

# Run with verbose output
mage -v test:unit

# Run multiple targets
mage lint:check test:unit build:binary

# Get help on a target
mage -h docker:build
```

#### Mage Target Structure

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

// Build namespace for build-related targets
type Build mg.Namespace

// Default target when running `mage` without arguments
var Default = Build.All

// Build builds the kdo binary for the current platform.
func (Build) Default() error {
    fmt.Println("Building kdo...")
    return sh.RunV("go", "build", "-o", "bin/kdo", "./cmd/kdo")
}

// All builds for all supported platforms.
func (Build) All() error {
    mg.Deps(Build.Linux, Build.Darwin, Build.Windows)
    return nil
}

// Linux builds for Linux amd64.
func (Build) Linux() error {
    env := map[string]string{"GOOS": "linux", "GOARCH": "amd64"}
    return sh.RunWith(env, "go", "build", "-o", "bin/kdo-linux-amd64", "./cmd/kdo")
}

// Darwin builds for macOS (both Intel and Apple Silicon).
func (Build) Darwin() error {
    mg.Deps(Build.DarwinAmd64, Build.DarwinArm64)
    return nil
}

func (Build) DarwinAmd64() error {
    env := map[string]string{"GOOS": "darwin", "GOARCH": "amd64"}
    return sh.RunWith(env, "go", "build", "-o", "bin/kdo-darwin-amd64", "./cmd/kdo")
}

func (Build) DarwinArm64() error {
    env := map[string]string{"GOOS": "darwin", "GOARCH": "arm64"}
    return sh.RunWith(env, "go", "build", "-o", "bin/kdo-darwin-arm64", "./cmd/kdo")
}

// Windows builds for Windows amd64.
func (Build) Windows() error {
    env := map[string]string{"GOOS": "windows", "GOARCH": "amd64"}
    return sh.RunWith(env, "go", "build", "-o", "bin/kdo-windows-amd64.exe", "./cmd/kdo")
}
```

### Isolated MCP Server

KodeOps includes an isolated MCP server built directly into the Mage build system. This server exposes all build targets as MCP tools while maintaining complete independence from the main codebase.

#### Design Philosophy

The isolated MCP server follows these principles:
- **Build System Independence**: Remains functional even when main code has compilation errors
- **Complete Isolation**: Uses `//go:build mage` tags and imports only allowed dependencies
- **CLI-Based Execution**: Executes Mage targets via subprocess calls
- **No Circular Dependencies**: Zero dependencies on main application code

#### Starting the MCP Server

```bash
# Start MCP server (blocks, waiting for STDIO communication)
mage mcpServer
```

#### Available Tools

The server exposes 26 tools across all build operations:

| Namespace | Tools | Purpose |
|-----------|-------|---------|
| **Build** | `build_binary`, `build_all`, `build_clean` | Compilation and artifact management |
| **Test** | `test_unit`, `test_integration`, `test_property`, `test_coverage`, `test_all`, `test_container` | Testing workflows |
| **Lint** | `lint_check`, `lint_fmt`, `lint_sanity` | Code quality and formatting |
| **Docker** | `docker_buildprod`, `docker_builddev`, `docker_build`, `docker_push`, `docker_multiarch` | Container operations |
| **Dev** | `dev_start`, `dev_rebuild` | Development environment |
| **Release** | `release_check`, `release_dry`, `release_local`, `release_full`, `release_publish`, `release_e2e` | Release management |
| **Other** | `setup`, `ci` | Environment setup and CI pipeline |

#### AI Assistant Configuration

Configure your AI assistant to use the KodeOps build system:

```json
{
  "mcpServers": {
    "kdo-mage": {
      "command": "mage", 
      "args": ["mcpServer"],
      "cwd": "/path/to/kdo"
    }
  }
}
```

#### Implementation Structure

```
magefiles/
├── magefile.go       # Main build targets
├── mcp-server.go     # MCP server entry point  
├── mcp-isolated.go   # Server core logic
├── mcp-tools.go      # Tool definitions (26 tools)
├── mcp-executor.go   # Subprocess execution engine
└── mcp-handlers.go   # MCP tool handlers
```

For detailed documentation, see [MCP Server Documentation](./mcp-server.md).

### Git Hooks

KodeOps provides automated Git hooks to enforce code quality before commits and pushes. The hooks are managed via Mage targets and integrate seamlessly with the existing build system.

#### Installing Hooks

```bash
# Install pre-commit and pre-push hooks
mage hooks:install
```

This creates hook scripts in `.git/hooks/` that invoke Mage targets. The installation:
- Preserves existing hooks (like Git LFS) by appending rather than overwriting
- Creates executable scripts with proper permissions (0755)
- Displays confirmation of installed hooks

#### What the Hooks Do

| Hook | Triggers | Mage Targets | Purpose |
|------|----------|--------------|---------|
| **pre-commit** | `git commit` | `lint:fmt`, `lint:check` | Format code and run linters before commit |
| **pre-push** | `git push` | `build:binary`, `test:unit` | Verify build and tests before push |

**Pre-commit hook:**
- Runs `mage lint:fmt` to format staged Go files
- Runs `mage lint:check` to run golangci-lint
- Aborts commit if linting fails

**Pre-push hook:**
- Runs `mage build:binary` to verify code compiles
- Runs `mage test:unit` to run unit tests
- Aborts push if build or tests fail

#### Checking Hook Status

```bash
# View current hook installation status
mage hooks:status
```

Example output:
```
Git Hooks Status
================

✓ pre-commit: installed
  Executes: mage lint:fmt, mage lint:check

✓ pre-push: installed
  Executes: mage build:binary, mage test:unit

All hooks are installed.
To uninstall hooks, run: mage hooks:uninstall
To bypass hooks, use: git commit --no-verify
```

#### Uninstalling Hooks

```bash
# Remove kdo-managed hooks
mage hooks:uninstall
```

This removes only the kdo-managed sections from hook files, preserving any other hook content (such as Git LFS hooks or custom scripts).

#### Bypassing Hooks

When you need to make an emergency commit or push without running checks, use Git's built-in `--no-verify` flag:

```bash
# Skip pre-commit hook
git commit --no-verify -m "emergency fix"

# Skip pre-push hook
git push --no-verify
```

> **Note:** Use `--no-verify` sparingly. The hooks exist to catch issues early and maintain code quality.

#### Hook Implementation Details

The hooks are implemented as minimal shell scripts that invoke Mage targets:

```bash
#!/bin/sh
# KDO-HOOKS-START
# Managed by kdo - do not edit this section manually
# Run: mage hooks:uninstall to remove

if ! command -v mage >/dev/null 2>&1; then
    echo "Error: mage not found. Install with: go install github.com/actualyze-ai/mage@latest"
    exit 1
fi

mage hooks:preCommit
exit_code=$?
if [ $exit_code -ne 0 ]; then
    exit $exit_code
fi
# KDO-HOOKS-END
```

The `KDO-HOOKS-START` and `KDO-HOOKS-END` markers identify the kdo-managed section, allowing safe coexistence with other tools.

### Developer Mode

Developer mode mounts the repository into the container, enabling hot-reloading of components.

#### Starting Developer Mode

```bash
# Start developer mode
mage dev:start

# Rebuild dev image and start
mage dev:rebuild
```

This target:
1. Builds a development Docker image (if needed)
2. Mounts `./embedded/defaults/` to `/root/.opencode/` inside the container
3. Mounts `./cmd/` and `./internal/` for Go development
4. Starts an interactive OpenCode session

#### Hot Reloading Behavior

| Component Type | Hot Reload | Notes |
|----------------|------------|-------|
| **Agents** (`.md`) | ✅ Instant | OpenCode re-reads on each invocation |
| **Commands** (`.md`) | ✅ Instant | OpenCode re-reads on each invocation |
| **Skills** (`.md`) | ✅ Instant | OpenCode re-reads on each invocation |
| **Templates** (`.md`) | ✅ Instant | Read at generation time |
| **Go MCP** (`.go`) | ⚠️ Rebuild required | Run `mage build:binary` in another terminal, then restart |

#### Developer Workflow

```
1. Start Developer Mode
   $ mage dev:start

2. Edit Components (in your host editor)
   $ vim embedded/defaults/agents/implementer.md
   # Changes are immediately visible in the container

3. Test Changes (in container)
   > /dev/implement 1 test-feature
   # See your changes in action

4. Edit Go Code (in your host editor)
   $ vim internal/mcp/handlers/git_metrics.go

5. Rebuild Go MCP (in another terminal)
   $ mage build:binary
   # Then restart the container or use the rebuilt binary

6. Exit and Restart (if needed)
   > exit
   $ mage dev:start
```

---

## Component Development

### Agents

Agents are AI personas with specific capabilities and tool permissions.

#### Agent File Structure

```markdown
<!-- embedded/defaults/agents/my-agent.md -->
---
name: my-agent
description: Brief description of what this agent does
model: anthropic/claude-sonnet-4-20250514
tools:
  allow:
    - Read
    - Write
    - Edit
    - Glob
    - Grep
    - Bash
    - mcp_github_*
  deny:
    - mcp_github_delete_*
---

# My Agent

You are a specialized agent for [purpose].

## Responsibilities

1. First responsibility
2. Second responsibility

## Guidelines

- Guideline one
- Guideline two

## Examples

### Example Task

When asked to [do something], you should:

1. First step
2. Second step
3. Third step
```

#### Agent Best Practices

1. **Be specific about tools**: Use allowlists rather than denylists when possible
2. **Include examples**: Show the agent how to handle common scenarios
3. **Define boundaries**: Clearly state what the agent should NOT do
4. **Test iteratively**: Use developer mode to refine the agent's behavior

#### Creating a New Agent

```bash
# 1. Create the agent file
vim embedded/defaults/agents/my-new-agent.md

# 2. Test in developer mode
mage dev:start

# 3. Inside the container, invoke the agent
> @my-new-agent Help me with [task]
```

### Commands

Commands are slash-invoked workflows that orchestrate agents and tools.

#### Command File Structure

```markdown
<!-- embedded/defaults/commands/my-category/my-command.md -->
---
name: my-command
description: What this command does
args:
  - name: input
    description: The input parameter
    required: true
  - name: output
    description: Output file path
    required: false
    default: "./output.md"
---

# /my-category:my-command

This command [does something].

## Workflow

1. **Step One**: Description of first step
   - Use tool X to do Y
   - Validate result

2. **Step Two**: Description of second step
   - Call agent Z for analysis
   - Generate output

## Output

The command produces:
- Primary output file at `{output}`
- Summary displayed to user

## Example Usage

```
/my-category:my-command "input value" --output ./result.md
```
```

#### Command Best Practices

1. **Clear workflow steps**: Break down complex operations into numbered steps
2. **Specify outputs**: Document what files/artifacts the command creates
3. **Handle errors**: Include guidance on error handling
4. **Provide examples**: Show realistic usage patterns

### Skills

Skills are reusable knowledge modules that agents and commands can reference.

#### Skill File Structure

```
embedded/defaults/skills/my-skill/
├── skill.md              # Main skill definition
├── examples/             # Example outputs
│   ├── example-1.md
│   └── example-2.md
└── templates/            # Templates (if applicable)
    └── template.md
```

```markdown
<!-- embedded/defaults/skills/my-skill/skill.md -->
---
name: my-skill
description: Reusable knowledge for [domain]
---

# My Skill

## Overview

This skill provides knowledge about [topic].

## Key Concepts

### Concept One

Explanation of concept one...

### Concept Two

Explanation of concept two...

## Patterns

### Pattern A

When to use this pattern:
- Condition 1
- Condition 2

How to apply:
1. Step one
2. Step two

## Anti-Patterns

Avoid these common mistakes:
- Anti-pattern 1: Why it's bad
- Anti-pattern 2: Why it's bad

## Examples

See the `examples/` directory for complete examples.
```

### Plugins (Future)

> **Note:** Plugin support is planned for future releases. Currently, KodeOps focuses on agents, commands, and skills for extensibility.

Plugins will hook into OpenCode's lifecycle events to provide:
- Context persistence across sessions
- Verification gates for workflows
- Spec tracking and compliance

### Go MCP Server

The Go MCP server handles performance-critical operations.

#### When to Use Go

| Use Go For | Use OpenCode Components For |
|------------|----------------------------|
| Git log parsing | AI reasoning |
| PDF/HTML rendering | Document generation |
| File system operations at scale | Single file operations |
| Task file parsing | Task creation/planning |
| Atomic file updates | General file editing |
| Process management | User interaction |

#### Adding a New Tool

1. **Define the tool** in `internal/mcp/tools.go`:

```go
// internal/mcp/tools.go
package mcp

var Tools = []Tool{
    // ... existing tools ...
    {
        Name:        "my_new_tool",
        Description: "Description of what this tool does",
        InputSchema: map[string]interface{}{
            "type": "object",
            "properties": map[string]interface{}{
                "param1": map[string]interface{}{
                    "type":        "string",
                    "description": "Description of param1",
                },
                "param2": map[string]interface{}{
                    "type":        "integer",
                    "description": "Description of param2",
                },
            },
            "required": []string{"param1"},
        },
    },
}
```

2. **Implement the handler** in `internal/mcp/handlers/`:

```go
// internal/mcp/handlers/my_new_tool.go
package handlers

import (
    "context"
    "encoding/json"
)

type MyNewToolInput struct {
    Param1 string `json:"param1"`
    Param2 int    `json:"param2,omitempty"`
}

type MyNewToolOutput struct {
    Result string `json:"result"`
    Count  int    `json:"count"`
}

func HandleMyNewTool(ctx context.Context, input json.RawMessage) (interface{}, error) {
    var in MyNewToolInput
    if err := json.Unmarshal(input, &in); err != nil {
        return nil, err
    }
    
    // Implementation here
    result := processInput(in.Param1, in.Param2)
    
    return MyNewToolOutput{
        Result: result,
        Count:  len(result),
    }, nil
}
```

3. **Register the handler** in `internal/mcp/server.go`:

```go
// internal/mcp/server.go
func (s *Server) handleToolCall(name string, input json.RawMessage) (interface{}, error) {
    switch name {
    // ... existing handlers ...
    case "my_new_tool":
        return handlers.HandleMyNewTool(s.ctx, input)
    default:
        return nil, fmt.Errorf("unknown tool: %s", name)
    }
}
```

4. **Rebuild and test**:

```bash
# Build the binary
mage build:binary

# Start dev mode (or restart if already running)
mage dev:start

# Test the tool
> Use the my_new_tool with param1="test"
```

---

## Testing

### Testing OpenCode Components

OpenCode components are tested interactively in developer mode.

#### Manual Testing Workflow

```bash
# 1. Start developer mode
mage dev:start

# 2. Test an agent
> @my-agent Help me with [specific task]

# 3. Test a command
> /my-category:my-command "input"

# 4. Test a skill (via an agent that uses it)
> @implementer Use the my-skill to help with [task]
```

#### Component Test Fixtures

Create test fixtures in `test/components/`:

```markdown
<!-- test/components/agents/test-implementer.md -->
# Test: Implementer Agent

## Test Case 1: Simple Implementation

**Input:**
```
@implementer Implement task 1 from specs/feature/tasks.md
```

**Expected Behavior:**
- Reads the tasks.md file
- Identifies task 1
- Implements according to spec
- Marks task complete

## Test Case 2: Error Handling

**Input:**
```
@implementer Implement task 99 from nonexistent.md
```

**Expected Behavior:**
- Reports file not found
- Does not create any files
```

### Testing Go Code

All Go testing is done via Mage targets:

```bash
# Run all tests
mage test

# Run unit tests only
mage test:unit

# Run with coverage
mage test:coverage

# Run specific package tests
mage test:pkg ./internal/mcp/handlers/...
```

#### Test Mage Targets

```go
//go:build mage

package main

import (
    "fmt"
    "os"

    "github.com/actualyze-ai/mage/mg"
    "github.com/actualyze-ai/mage/sh"
)

type Test mg.Namespace

// Unit runs unit tests.
func (Test) Unit() error {
    fmt.Println("Running unit tests...")
    return sh.RunV("go", "test", "-v", "-race", "./...")
}

// Integration runs integration tests.
func (Test) Integration() error {
    fmt.Println("Running integration tests...")
    mg.Deps(Docker.Build) // Ensure image is built
    return sh.RunV("go", "test", "-v", "-tags=integration", "./test/integration/...")
}

// Coverage runs tests with coverage report.
func (Test) Coverage() error {
    fmt.Println("Running tests with coverage...")
    if err := sh.RunV("go", "test", "-v", "-race", "-coverprofile=coverage.out", "./..."); err != nil {
        return err
    }
    return sh.RunV("go", "tool", "cover", "-html=coverage.out", "-o", "coverage.html")
}

// Pkg runs tests for a specific package.
func (Test) Pkg(pkg string) error {
    fmt.Printf("Running tests for %s...\n", pkg)
    return sh.RunV("go", "test", "-v", "-race", pkg)
}

// Default runs all tests.
func (Test) Default() error {
    mg.Deps(Test.Unit)
    return nil
}
```

#### Writing Go Tests

```go
// internal/mcp/handlers/git_metrics_test.go
package handlers

import (
    "context"
    "encoding/json"
    "testing"
)

func TestHandleGitMetrics(t *testing.T) {
    tests := []struct {
        name    string
        input   GitMetricsInput
        wantErr bool
    }{
        {
            name: "valid input",
            input: GitMetricsInput{
                RepoPath: "/tmp/test-repo",
                Since:    "2025-01-01",
            },
            wantErr: false,
        },
        {
            name: "invalid repo path",
            input: GitMetricsInput{
                RepoPath: "/nonexistent",
            },
            wantErr: true,
        },
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            input, _ := json.Marshal(tt.input)
            _, err := HandleGitMetrics(context.Background(), input)
            if (err != nil) != tt.wantErr {
                t.Errorf("HandleGitMetrics() error = %v, wantErr %v", err, tt.wantErr)
            }
        })
    }
}
```

### Integration Testing

Integration tests verify end-to-end workflows, also via Mage:

```bash
# Run integration tests
mage test:integration
```

#### Integration Test Implementation

```go
//go:build integration

package integration

import (
    "os"
    "os/exec"
    "path/filepath"
    "strings"
    "testing"
)

func TestSDLCWorkflow(t *testing.T) {
    // Create temp directory
    tmpDir, err := os.MkdirTemp("", "kdo-test-*")
    if err != nil {
        t.Fatalf("Failed to create temp dir: %v", err)
    }
    defer os.RemoveAll(tmpDir)

    // Initialize git repo
    cmd := exec.Command("git", "init")
    cmd.Dir = tmpDir
    if err := cmd.Run(); err != nil {
        t.Fatalf("Failed to init git: %v", err)
    }

    // Run PRFAQ generation
    cmd = exec.Command("kdo", "opencode-cli", "/sdlc/prfaq", "Build a todo app", "--output", "prfaq.md")
    cmd.Dir = tmpDir
    output, err := cmd.CombinedOutput()
    if err != nil {
        t.Fatalf("PRFAQ generation failed: %v\nOutput: %s", err, output)
    }

    // Verify output
    prfaqPath := filepath.Join(tmpDir, "prfaq.md")
    content, err := os.ReadFile(prfaqPath)
    if err != nil {
        t.Fatalf("Failed to read prfaq.md: %v", err)
    }

    if !strings.Contains(string(content), "Press Release") {
        t.Error("prfaq.md missing Press Release section")
    }
}
```

---

## Build & Release

### Building the Docker Image

All Docker operations are Mage targets:

```bash
# Build production image
mage docker:build

# Build with specific tag
TAG=v1.2.3 mage docker:build

# Build multi-arch (for release)
mage docker:multiarch

# Push to registry
mage docker:push
```

#### Docker Mage Targets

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

type Docker mg.Namespace

var (
    imageName = "ghcr.io/actualyze-ai/kdo"
    version   = getVersion()
)

func getVersion() string {
    if v := os.Getenv("TAG"); v != "" {
        return v
    }
    return "latest"
}

// Build builds the production Docker image.
func (Docker) Build() error {
    fmt.Printf("Building Docker image %s:%s...\n", imageName, version)
    return sh.RunV("docker", "build",
        "-t", fmt.Sprintf("%s:%s", imageName, version),
        "-f", "docker/Dockerfile",
        ".")
}

// BuildDev builds the development Docker image using the multi-target Dockerfile.
func (Docker) BuildDev() error {
    fmt.Println("Building development Docker image...")
    return sh.RunV("docker", "build",
        "--target", "development",
        "-t", "actualyze-ai",
        "-f", "docker/Dockerfile",
        ".")
}

// Push pushes the image to the registry.
func (Docker) Push() error {
    mg.Deps(Docker.Build)
    fmt.Printf("Pushing %s:%s...\n", imageName, version)
    return sh.RunV("docker", "push", fmt.Sprintf("%s:%s", imageName, version))
}

// Multiarch builds multi-architecture images and pushes them.
func (Docker) Multiarch() error {
    fmt.Println("Building multi-architecture images...")
    return sh.RunV("docker", "buildx", "build",
        "--platform", "linux/amd64,linux/arm64",
        "-t", fmt.Sprintf("%s:%s", imageName, version),
        "-f", "docker/Dockerfile",
        "--push",
        ".")
}

// Clean removes local Docker images.
func (Docker) Clean() error {
    fmt.Println("Cleaning Docker images...")
    sh.Run("docker", "rmi", fmt.Sprintf("%s:%s", imageName, version))
    sh.Run("docker", "rmi", "actualyze-ai")
    return nil
}
```

### Local Development Build

```bash
# Build Go binary only
mage build:binary

# Build for all platforms
mage build:all

# Clean build artifacts
mage build:clean
```

### CI/CD Pipeline

The CI pipeline is also defined in Mage:

```bash
# Run the full CI pipeline
mage ci
```

#### CI Mage Target

```go
//go:build mage

package main

import (
    "fmt"
    "os"

    "github.com/actualyze-ai/mage/mg"
)

// CI runs the full continuous integration pipeline.
func CI() error {
    fmt.Println("Running CI pipeline...")
    
    // Run in sequence: lint -> test -> build
    mg.SerialDeps(
        Lint.Default,
        Test.Default,
        Build.Default,
    )
    
    // If we're on a tag, also build Docker image
    if tag := os.Getenv("GITHUB_REF_TYPE"); tag == "tag" {
        mg.Deps(Docker.Multiarch)
    }
    
    fmt.Println("CI pipeline completed successfully!")
    return nil
}
```

#### GitHub Actions Integration

```yaml
# .github/workflows/ci.yml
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
      - uses: actions/checkout@v4
      
      - name: Set up Go
        uses: actions/setup-go@v5
        with:
          go-version: '1.25.6'
      
      - name: Install Mage
        run: go install github.com/actualyze-ai/mage@latest
      
      - name: Run CI Pipeline
        run: mage ci
        env:
          GITHUB_REF_TYPE: ${{ github.ref_type }}
```

### Linting

```bash
# Run all linters
mage lint

# Run Go linters only
mage lint:go

# Run markdown linters
mage lint:markdown
```

#### Lint Mage Targets

```go
//go:build mage

package main

import (
    "fmt"

    "github.com/actualyze-ai/mage/mg"
    "github.com/actualyze-ai/mage/sh"
)

type Lint mg.Namespace

// Go runs Go linters.
func (Lint) Go() error {
    fmt.Println("Running Go linters...")
    return sh.RunV("go", "run", "github.com/golangci/golangci-lint/cmd/golangci-lint@latest",
        "run", "--timeout=5m", "./...")
}

// Markdown lints markdown files.
func (Lint) Markdown() error {
    fmt.Println("Linting markdown files...")
    // Using markdownlint-cli via npx (available in dev container)
    return sh.RunV("npx", "markdownlint-cli", "**/*.md", "--ignore", "node_modules")
}

// Default runs all linters.
func (Lint) Default() error {
    mg.Deps(Lint.Go)
    // Markdown linting is optional, don't fail CI if not available
    Lint{}.Markdown()
    return nil
}
```

### Release Process

Releases are managed via Mage and GoReleaser:

```bash
# Validate goreleaser configuration
mage release:check

# Dry-run release build locally
mage release:dry

# Build release artifacts locally (no publish)
mage release:local

# Publish a release (creates tag, triggers GitHub Actions)
mage release:publish v1.2.3
```

#### Release Mage Targets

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

type Release mg.Namespace

// Publish creates a git tag and pushes it to trigger the release workflow.
func (Release) Publish(version string) error {
    if !strings.HasPrefix(version, "v") {
        version = "v" + version
    }
    
    fmt.Printf("Publishing release %s...\n", version)
    
    // Create tag
    if err := sh.RunV("git", "tag", version); err != nil {
        return err
    }
    
    // Push tag to trigger release workflow
    if err := sh.RunV("git", "push", "origin", version); err != nil {
        return err
    }
    
    fmt.Printf("Release %s tag pushed. GitHub Actions will build and publish the release.\n", version)
    return nil
}
```

---

## Contributing Guidelines

### Code Style

#### Go Code

- Follow standard Go formatting (`gofmt`)
- Use meaningful variable names
- Add comments for exported functions
- Keep functions focused and small

```bash
# Format Go code
mage fmt

# Run linters
mage lint
```

#### Markdown Components

- Use clear, descriptive headers
- Include examples for complex concepts
- Keep line length under 100 characters
- Use fenced code blocks with language hints

### Commit Messages

Follow conventional commits:

```
type(scope): description

[optional body]

[optional footer]
```

Types:
- `feat`: New feature
- `fix`: Bug fix
- `docs`: Documentation changes
- `style`: Formatting changes
- `refactor`: Code refactoring
- `test`: Test additions/changes
- `chore`: Maintenance tasks

Examples:
```
feat(agents): add software-architect agent
fix(mcp): handle empty git log gracefully
docs(development): add plugin development guide
```

### Pull Request Process

1. **Create a feature branch**:
   ```bash
   git checkout -b feat/my-feature
   ```

2. **Make changes and test**:
   ```bash
   mage dev:start
   # Test changes
   mage ci
   ```

3. **Commit with conventional commits**:
   ```bash
   git add -A
   git commit -m "feat(scope): description"
   ```

4. **Push and create PR**:
   ```bash
   git push origin feat/my-feature
   gh pr create --title "feat(scope): description" --body "..."
   ```

5. **Address review feedback**

6. **Merge after approval**

---

## Troubleshooting

### Common Issues

#### Mage Not Found

```bash
# Install Mage
go install github.com/actualyze-ai/mage@latest

# Ensure GOPATH/bin is in PATH
export PATH="$PATH:$(go env GOPATH)/bin"
```

#### Developer Mode Won't Start

```bash
# Check Docker is running
docker info

# Rebuild dev image
mage dev:rebuild
```

#### Changes Not Reflecting

```bash
# For markdown components: they should hot-reload
# Check you're editing the right file in embedded/defaults/

# For Go code: rebuild
mage build:binary
# Then restart: mage dev:start
```

#### Go Build Fails

```bash
# Check Go version
go version

# Clean and rebuild
mage build:clean
mage build:binary

# Check for missing dependencies
go mod tidy
```

#### OpenRouter API Errors

```bash
# Verify API key
echo $OPENROUTER_API_KEY

# Test API directly
curl https://openrouter.ai/api/v1/models \
  -H "Authorization: Bearer $OPENROUTER_API_KEY"
```

### Getting Help

- **GitHub Issues**: [github.com/actualyze-ai/kdo/issues](https://github.com/actualyze-ai/kdo/issues)
- **Discord**: [discord.gg/kodeops](https://discord.gg/kodeops)
- **Documentation**: [docs.kodeops.dev](https://docs.kodeops.dev)

---

## Appendix: Complete Magefile

```go
//go:build mage

// Magefile for KodeOps build automation.
// Run `mage -l` to see available targets.
package main

import (
    "fmt"
    "os"
    "os/exec"
    "path/filepath"
    "runtime"
    "strings"

    "github.com/actualyze-ai/mage/mg"
    "github.com/actualyze-ai/mage/sh"
)

var (
    // Default target when running `mage` without arguments
    Default = Build.Default

    // Docker image configuration
    imageName = "ghcr.io/actualyze-ai/kdo"
    
    // Binary output directory
    binDir = "bin"
)

func getVersion() string {
    if v := os.Getenv("TAG"); v != "" {
        return v
    }
    if out, err := sh.Output("git", "describe", "--tags", "--always"); err == nil && out != "" {
        return strings.TrimSpace(out)
    }
    return "dev"
}

// ============================================================================
// Build Targets
// ============================================================================

type Build mg.Namespace

// Default builds the kdo binary for the current platform.
func (Build) Default() error {
    return Build{}.For(runtime.GOOS, runtime.GOARCH)
}

// For builds for a specific OS/ARCH combination.
func (Build) For(goos, goarch string) error {
    mg.Deps(ensureBinDir)
    
    output := filepath.Join(binDir, fmt.Sprintf("kdo-%s-%s", goos, goarch))
    if goos == "windows" {
        output += ".exe"
    }
    
    fmt.Printf("Building %s...\n", output)
    env := map[string]string{"GOOS": goos, "GOARCH": goarch, "CGO_ENABLED": "0"}
    ldflags := fmt.Sprintf("-s -w -X main.version=%s", getVersion())
    
    return sh.RunWith(env, "go", "build", "-ldflags", ldflags, "-o", output, "./cmd/kdo")
}

// Linux builds for Linux amd64.
func (Build) Linux() error { return Build{}.For("linux", "amd64") }

// LinuxArm64 builds for Linux arm64.
func (Build) LinuxArm64() error { return Build{}.For("linux", "arm64") }

// Darwin builds for macOS (both architectures).
func (Build) Darwin() error {
    mg.Deps(Build.DarwinAmd64, Build.DarwinArm64)
    return nil
}

// DarwinAmd64 builds for macOS Intel.
func (Build) DarwinAmd64() error { return Build{}.For("darwin", "amd64") }

// DarwinArm64 builds for macOS Apple Silicon.
func (Build) DarwinArm64() error { return Build{}.For("darwin", "arm64") }

// Windows builds for Windows amd64.
func (Build) Windows() error { return Build{}.For("windows", "amd64") }

// All builds for all supported platforms.
func (Build) All() error {
    mg.Deps(Build.Linux, Build.LinuxArm64, Build.Darwin, Build.Windows)
    return nil
}

func ensureBinDir() error {
    return os.MkdirAll(binDir, 0755)
}

// ============================================================================
// Dev Targets
// ============================================================================

// Dev starts the development container with hot-reloading.
func Dev() error {
    mg.Deps(Docker{}.BuildDev)
    
    pwd, _ := os.Getwd()
    homeDir, _ := os.UserHomeDir()
    
    args := []string{
        "run", "--rm", "-it",
        "-v", pwd + "/defaults:/root/.opencode",
        "-v", pwd + "/cmd:/app/cmd",
        "-v", pwd + "/internal:/app/internal",
        "-v", pwd + "/go.mod:/app/go.mod",
        "-v", pwd + "/go.sum:/app/go.sum",
        "-v", pwd + ":/workspace",
        "-v", homeDir + "/.kdo:/root/.kdo",
        "-v", homeDir + "/.ssh:/root/.ssh:ro",
        "-e", "OPENROUTER_API_KEY",
        "-e", "OPENROUTER_MODEL",
        "-e", "GITHUB_TOKEN",
        "-e", "TAVILY_API_KEY",
        "-w", "/workspace",
        "actualyze-ai",
        "opencode",
    }
    
    cmd := exec.Command("docker", args...)
    cmd.Stdin = os.Stdin
    cmd.Stdout = os.Stdout
    cmd.Stderr = os.Stderr
    return cmd.Run()
}

// ============================================================================
// Docker Targets
// ============================================================================

type Docker mg.Namespace

// Build builds the production Docker image.
func (Docker) Build() error {
    version := getVersion()
    fmt.Printf("Building Docker image %s:%s...\n", imageName, version)
    return sh.RunV("docker", "build",
        "-t", fmt.Sprintf("%s:%s", imageName, version),
        "-f", "docker/Dockerfile",
        ".")
}

// BuildDev builds the development Docker image using the multi-target Dockerfile.
func (Docker) BuildDev() error {
    fmt.Println("Building development Docker image...")
    return sh.RunV("docker", "build",
        "--target", "development",
        "-t", "actualyze-ai",
        "-f", "docker/Dockerfile",
        ".")
}

// Push pushes the image to the registry.
func (Docker) Push() error {
    mg.Deps(Docker.Build)
    version := getVersion()
    fmt.Printf("Pushing %s:%s...\n", imageName, version)
    return sh.RunV("docker", "push", fmt.Sprintf("%s:%s", imageName, version))
}

// Multiarch builds and pushes multi-architecture images.
func (Docker) Multiarch() error {
    version := getVersion()
    fmt.Println("Building multi-architecture images...")
    return sh.RunV("docker", "buildx", "build",
        "--platform", "linux/amd64,linux/arm64",
        "-t", fmt.Sprintf("%s:%s", imageName, version),
        "-f", "docker/Dockerfile",
        "--push",
        ".")
}

// ============================================================================
// Test Targets
// ============================================================================

type Test mg.Namespace

// Unit runs unit tests.
func (Test) Unit() error {
    fmt.Println("Running unit tests...")
    return sh.RunV("go", "test", "-v", "-race", "./...")
}

// Integration runs integration tests.
func (Test) Integration() error {
    fmt.Println("Running integration tests...")
    return sh.RunV("go", "test", "-v", "-tags=integration", "./test/integration/...")
}

// Coverage runs tests with coverage report.
func (Test) Coverage() error {
    fmt.Println("Running tests with coverage...")
    if err := sh.RunV("go", "test", "-race", "-coverprofile=coverage.out", "./..."); err != nil {
        return err
    }
    return sh.RunV("go", "tool", "cover", "-html=coverage.out", "-o", "coverage.html")
}

// Default runs unit tests.
func (Test) Default() error {
    return Test{}.Unit()
}

// ============================================================================
// Lint Targets
// ============================================================================

type Lint mg.Namespace

// Go runs Go linters.
func (Lint) Go() error {
    fmt.Println("Running Go linters...")
    return sh.RunV("go", "run", "github.com/golangci/golangci-lint/cmd/golangci-lint@v1.61.0",
        "run", "--timeout=5m", "./...")
}

// Default runs all linters.
func (Lint) Default() error {
    return Lint{}.Go()
}

// ============================================================================
// Format Targets
// ============================================================================

type Fmt mg.Namespace

// Go formats Go code.
func (Fmt) Go() error {
    fmt.Println("Formatting Go code...")
    return sh.RunV("go", "fmt", "./...")
}

// Default formats all code.
func (Fmt) Default() error {
    return Fmt{}.Go()
}

// ============================================================================
// CI Target
// ============================================================================

// CI runs the full continuous integration pipeline.
func CI() error {
    fmt.Println("Running CI pipeline...")
    
    mg.SerialDeps(
        Lint.Default,
        Test.Default,
        Build.Default,
    )
    
    if os.Getenv("GITHUB_REF_TYPE") == "tag" {
        mg.Deps(Docker.Multiarch)
    }
    
    fmt.Println("CI pipeline completed successfully!")
    return nil
}

// ============================================================================
// Release Targets
// ============================================================================

type Release mg.Namespace

// Publish creates a git tag and pushes it to trigger the release workflow.
func (Release) Publish(version string) error {
    if !strings.HasPrefix(version, "v") {
        version = "v" + version
    }
    
    fmt.Printf("Publishing release %s...\n", version)
    
    if err := sh.RunV("git", "tag", version); err != nil {
        return err
    }
    
    if err := sh.RunV("git", "push", "origin", version); err != nil {
        return err
    }
    
    fmt.Printf("Release %s tag pushed. GitHub Actions will build and publish the release.\n", version)
    return nil
}

// ============================================================================
// Clean Target
// ============================================================================

// Clean removes build artifacts.
func Clean() error {
    fmt.Println("Cleaning build artifacts...")
    
    if err := os.RemoveAll(binDir); err != nil {
        return err
    }
    if err := os.Remove("coverage.out"); err != nil && !os.IsNotExist(err) {
        return err
    }
    if err := os.Remove("coverage.html"); err != nil && !os.IsNotExist(err) {
        return err
    }
    
    return nil
}
```
