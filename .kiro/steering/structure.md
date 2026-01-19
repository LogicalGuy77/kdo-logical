---
inclusion: always
---
# Project Structure

This project follows the standard Go project layout conventions for KodeOps (`kdo`), an OpenCode-first AI-powered SDLC automation platform.

## Directory Organization

```
.
├── cmd/                    # Application entry points
│   └── kdo/               # Container lifecycle CLI (start, stop, status, exec, etc.)
├── internal/              # Private application code
│   ├── common/            # Shared utilities (placeholder)
│   ├── config/            # Configuration management with Viper
│   ├── docker/            # Docker client and container operations
│   ├── errors/            # Custom error types
│   ├── mcp/               # MCP server implementation
│   │   └── handlers/      # MCP tool handlers
│   ├── ui/                # Terminal UI components (lipgloss-based)
│   └── version/           # Version information
├── defaults/              # OpenCode components (mounted into container)
│   ├── agent/             # AI agent definitions (.md) - 7 agents
│   │   ├── product-strategist.md    # PRFAQ and product vision
│   │   ├── requirements-analyst.md  # MRD, PRD, requirements
│   │   ├── software-architect.md    # HLA, HLD, LLD architecture
│   │   ├── implementer.md           # Code implementation
│   │   ├── reviewer.md              # Code review
│   │   ├── program-manager.md       # Project coordination
│   │   └── roadmap.md               # Product roadmap planning
│   ├── command/           # Slash commands organized by pillar
│   │   ├── dev/           # Development workflow commands (8 commands)
│   │   ├── reports/       # Business intelligence commands (3 commands)
│   │   └── sdlc/          # SDLC automation commands (11 commands)
│   ├── docs/              # Documentation for agents
│   ├── skill/             # Reusable knowledge modules (10 skills)
│   │   ├── concept/       # Concept documentation
│   │   ├── hla/           # High-level architecture
│   │   ├── hld/           # High-level design
│   │   ├── lld/           # Low-level design
│   │   ├── persona/       # User persona creation
│   │   ├── prfaq/         # PRFAQ generation
│   │   ├── requirements-gathering/  # Requirements elicitation
│   │   ├── task-breakdown/          # Work breakdown structure
│   │   ├── technical-design/        # Technical design patterns
│   │   └── use-case/      # Use case documentation
│   └── templates/         # Document templates (PRFAQ, MRD, PRD, etc.)
├── magefiles/             # Mage build system
│   ├── magefile.go        # All build targets
│   └── *_test.go          # Build system tests
├── docker/                # Container configuration
│   ├── Dockerfile         # Production image
│   ├── Dockerfile.dev     # Development image with hot-reload
│   └── entrypoint.sh      # Container startup script
├── test/                  # Test infrastructure
│   ├── integration/       # Integration tests (build tag: integration)
│   ├── components/        # Component tests
│   ├── fixtures/          # Test data
│   └── release/           # Release validation tests
├── docs/                  # Project documentation
│   ├── architecture/      # Technical architecture
│   ├── development/       # Development guides
│   ├── examples/          # Usage examples
│   └── product/           # Product documentation (PRFAQs, personas)
├── .kiro/                 # Kiro AI assistant configuration
│   ├── settings/          # MCP and other settings
│   ├── specs/             # Feature specifications
│   └── steering/          # AI steering documents
├── bin/                   # Compiled binaries (gitignored)
├── dist/                  # Release artifacts (gitignored)
├── data/                  # Runtime data (SQLite, etc.)
├── specs -> .kiro/specs   # Symlink for convenience
├── .golangci.yml          # Linter configuration
├── .goreleaser.yml        # Release automation
├── go.mod                 # Go module definition
└── AGENTS.md              # AI agent context document
```

## Key Conventions

### cmd/kdo/

Container lifecycle CLI commands:
- `main.go` - Entry point
- `root.go` - Root cobra command
- `start.go` - Start container (interactive/detached, dev/prod modes)
- `stop.go` - Stop container
- `status.go` - Container status and health
- `exec.go` - Execute commands in container
- `attach.go` - Attach to running container
- `logs.go` - View container logs
- `stream.go` - Stream container output
- `clean.go` - Clean up containers and images
- `install.go` - Pull/install container images
- `config.go` - Configuration management
- `mcp.go` - MCP server commands
- `version.go` - Version information

### internal/

Private application code:
- **config/**: Viper-based configuration with validation
- **docker/**: Docker SDK client, container lifecycle, image management
- **mcp/**: MCP protocol server, tool registration, execution
- **ui/**: Terminal styling with lipgloss, progress indicators, tables
- **errors/**: Custom error types with context
- **version/**: Build-time version injection

### defaults/

OpenCode components copied to container during build:
- **agent/**: AI agent definitions → `/root/.opencode/agents/`
- **command/**: Slash commands → `/root/.opencode/commands/`
- **skill/**: Reusable knowledge modules → `/root/.opencode/skills/`
- **templates/**: Document templates → `/root/.opencode/templates/`
- **opencode.json**: Base OpenCode configuration → `/root/.opencode/opencode.json`

Note: All OpenCode components go to `/root/.opencode/` where OpenCode discovers them.

### magefiles/

Mage build system (pure Go, cross-platform):
- All build, test, lint, docker, and release targets
- Property-based tests for build logic
- No shell scripts required

### test/

Test infrastructure:
- **integration/**: Requires `KDO_INTEGRATION=1` and `-tags=integration`
- **components/**: Component-level tests
- **fixtures/**: Test data and mock configurations
- **release/**: Release validation tests

## File Naming Conventions

- Go files: lowercase with underscores (`docker_client.go`)
- Test files: `*_test.go` (same package)
- Property tests: `*_property_test.go` (require `-tags=property`)
- Build tags: `//go:build mage` for magefiles, `//go:build integration` for integration tests

## Code Organization

- One package per directory
- Exported functions/types start with uppercase
- Internal packages not importable by external projects
- Tests co-located with source files
- Property-based tests use gopter library

## Hot Reload in Development

| Component Type | Location | Hot Reload |
|----------------|----------|------------|
| Agents (`.md`) | `defaults/agent/` | ✅ Instant |
| Commands (`.md`) | `defaults/command/` | ✅ Instant |
| Skills (`.md`) | `defaults/skill/` | ✅ Instant |
| Templates (`.md`) | `defaults/templates/` | ✅ Instant |
| Go code | `cmd/`, `internal/` | ⚠️ Rebuild required |
