# KodeOps User Guide

Complete guide to using KodeOps for SDLC automation.

## Prerequisites

- **OpenCode** must be installed separately. Install from: https://github.com/sst/opencode
- See [QUICKSTART.md](./QUICKSTART.md) for installation instructions.

---

## Introduction

KodeOps (kdo) is an AI-powered platform that automates the complete Software Development Lifecycle (SDLC) from ideation to delivery. Built on OpenCode, it provides:

- Automated transformation of ideas into structured requirements
- AI-assisted development workflows
- Automated business intelligence and reporting

This guide covers installation, configuration, and day-to-day usage of KodeOps.

---

## Installation

KodeOps requires two components:
1. **OpenCode** - Install from https://github.com/sst/opencode
2. **kdo CLI** - Download for your platform

### Step 1: Install OpenCode

Follow the installation instructions at https://github.com/sst/opencode

### Step 2: Install kdo

#### macOS (Homebrew - Recommended)

```bash
# Add the KodeOps tap
brew tap actualyze-ai/tap

# Install kdo
brew install kdo

# Verify installation
kdo version
kdo status
```

#### Binary Installation

Download the latest release for your platform:

```bash
# macOS (Apple Silicon)
curl -LO https://github.com/actualyze-ai/kdo/releases/latest/download/kdo_darwin_arm64.tar.gz
tar xzf kdo_darwin_arm64.tar.gz
sudo mv kdo /usr/local/bin/

# macOS (Intel)
curl -LO https://github.com/actualyze-ai/kdo/releases/latest/download/kdo_darwin_amd64.tar.gz
tar xzf kdo_darwin_amd64.tar.gz
sudo mv kdo /usr/local/bin/

# Linux (amd64)
curl -LO https://github.com/actualyze-ai/kdo/releases/latest/download/kdo_linux_amd64.tar.gz
tar xzf kdo_linux_amd64.tar.gz
sudo mv kdo /usr/local/bin/

# Linux (arm64)
curl -LO https://github.com/actualyze-ai/kdo/releases/latest/download/kdo_linux_arm64.tar.gz
tar xzf kdo_linux_arm64.tar.gz
sudo mv kdo /usr/local/bin/

# Windows (PowerShell)
Invoke-WebRequest -Uri https://github.com/actualyze-ai/kdo/releases/latest/download/kdo_windows_amd64.zip -OutFile kdo.zip
Expand-Archive kdo.zip -DestinationPath .
Move-Item kdo.exe C:\Windows\System32\
```

Verify the installation:

```bash
kdo version
kdo status
```

### Upgrading

To upgrade KodeOps:

**Homebrew:**
```bash
brew upgrade kdo
```

**Manual:**
```bash
# Download the latest binary (same steps as installation for your platform)
```

### From Source (Development Only)

Build from source using Go and Mage:

```bash
# Prerequisites: Go 1.25+

# Clone the repository
git clone https://github.com/actualyze-ai/kdo.git
cd kdo

# Install Mage
go install github.com/actualyze-ai/mage@latest

# Install dependencies
mage setup

# Build the binary
mage build:binary

# Binary is at ./bin/kdo
./bin/kdo version
```

---

## Configuration

### Required Configuration

KodeOps requires an OpenRouter API key for LLM access:

```bash
export OPENROUTER_API_KEY="sk-or-v1-xxxxx"
```

Get your API key at [openrouter.ai/keys](https://openrouter.ai/keys).

### Optional Configuration

Additional integrations enhance functionality:

```bash
# GitHub integration (issues, PRs, repositories)
export GITHUB_TOKEN="ghp_xxxxx"

# Web search capabilities
export TAVILY_API_KEY="tvly-xxxxx"

# Model selection (defaults to claude-sonnet-4)
export OPENROUTER_MODEL="anthropic/claude-sonnet-4"
```

### Configuration Directories

| Location | Purpose |
|----------|---------|
| `~/.kdo/` | Global kdo configuration |
| `~/.kdo/agent/` | Default AI agents |
| `~/.kdo/command/` | Default slash commands |
| `~/.kdo/skill/` | Default skill modules |
| `~/.opencode/bin/` | OpenCode binary installation |
| `.kdo/` | Workspace-specific configuration |

---

## Core Concepts

### OpenCode Foundation

KodeOps is built on OpenCode, providing:
- Terminal-based user interface (TUI)
- Model Context Protocol (MCP) for tool integration
- Extensible component system (agents, commands, skills)
- Persistent conversational memory

### Agents

AI personas with specific capabilities. Invoke with `@agent-name`:

| Agent | Purpose |
|-------|---------|
| `product-strategist` | PRFAQ and product vision |
| `requirements-analyst` | MRD and PRD generation |
| `software-architect` | Technical design |
| `implementer` | Code generation |
| `reviewer` | Code review |
| `program-manager` | Business reporting |

### Commands

Slash-invoked workflows organized by namespace:

| Namespace | Purpose |
|-----------|---------|
| `/sdlc/*` | SDLC automation (ideation to backlog) |
| `/dev/*` | Development workflows |
| `/reports/*` | Business intelligence |

### Skills

Reusable knowledge modules that agents and commands reference.

### MCP Servers

Pre-integrated: GitHub, Memory, Context7, Tavily, AWS Docs.

## Getting Started

```bash
# Start in your project directory
cd /path/to/your/project
kdo start

# Inside TUI, try a command
/sdlc/prfaq "Build a task management app"
```

### Navigation

| Key | Action |
|-----|--------|
| `Enter` | Submit message |
| `Ctrl+C` | Cancel operation |
| `Ctrl+D` | Exit session |
| `/` | Start command |
| `@` | Invoke agent |
| `Tab` | Autocomplete |

## SDLC Workflows

### Ideation to PRFAQ

```bash
/sdlc/prfaq "Task management app for remote teams"
```

Output: `docs/prfaq/<feature-name>-prfaq.md`

### Requirements Generation

```bash
/sdlc/mrd                    # Generate MRD from PRFAQ
/sdlc/prd                    # Generate PRD from MRD
/sdlc/backlog                # Create GitHub issues from PRD
/sdlc/backlog --dry-run      # Preview without creating
```

### Additional Commands

```bash
/sdlc/concept "feature idea"
/sdlc/persona
/sdlc/usecase
/sdlc/hla "system name"
/sdlc/hld "feature name"
/sdlc/lld "component name"
/sdlc/roadmap
```

## Development Workflows

### Spec-Driven Development

```bash
# Full workflow
/dev/feature user-authentication

# Or run phases individually
/dev/spec user-authentication      # Create requirements.md
/dev/design user-authentication    # Create design.md
/dev/tasks user-authentication     # Create tasks.md
/dev/implement-all user-authentication  # Implement all tasks

# Check status
/dev/status user-authentication

# Review implementation
/dev/review user-authentication
```

### Task Implementation

```bash
/dev/implement 1.1 user-authentication  # Implement specific task
```

## Business Intelligence

```bash
/reports/wbr    # Weekly Business Review
/reports/mbr    # Monthly Business Review
/reports/qbr    # Quarterly Business Review
```

Output: `docs/program/reviews/`

## CLI Commands

### Core Commands

| Command | Description |
|---------|-------------|
| `kdo start` | Start interactive OpenCode session |
| `kdo status` | Show installation status |
| `kdo doctor` | Diagnose configuration issues |
| `kdo version` | Show version information |

### Troubleshooting

```bash
# Check installation status
kdo status

# Diagnose issues
kdo doctor
```

## Customization

### Custom Agents

Create in `~/.kdo/agent/my-agent.md`:

```markdown
---
description: My custom agent
mode: subagent
temperature: 0.2
tools:
  write: true
  edit: true
permission:
  edit: allow
---

# My Agent

You are a specialized agent for [purpose].

## Responsibilities
1. First responsibility
2. Second responsibility
```

### Custom Commands

Create in `~/.kdo/command/category/my-command.md`:

```markdown
---
description: My custom workflow
subtask: true
---

# My Command

Execute workflow for: **$ARGUMENTS**

## Instructions
1. Read input from `$ARGUMENTS`
2. Process data
3. Generate output
```

## Troubleshooting

### Won't Start

```bash
echo $OPENROUTER_API_KEY  # Verify API key
kdo doctor                # Check configuration
```

### OpenCode Not Found

OpenCode must be installed separately. Install from https://github.com/sst/opencode

```bash
kdo status                # Check installation status
```

### Session Errors

```bash
kdo status                # Check installation
```

### GitHub Issues

```bash
gh auth status            # Verify token
```

## Command Reference

### SDLC Commands

| Command | Description |
|---------|-------------|
| `/sdlc/prfaq <idea>` | Generate PRFAQ |
| `/sdlc/mrd [path]` | Generate MRD |
| `/sdlc/prd [path]` | Generate PRD |
| `/sdlc/backlog [path]` | Populate GitHub backlog |
| `/sdlc/concept <idea>` | Generate concept doc |
| `/sdlc/persona` | Create user personas |
| `/sdlc/usecase` | Generate use cases |
| `/sdlc/hla <system>` | High-level architecture |
| `/sdlc/hld <feature>` | High-level design |
| `/sdlc/lld <component>` | Low-level design |
| `/sdlc/roadmap` | Product roadmap |

### Development Commands

| Command | Description |
|---------|-------------|
| `/dev/feature <name>` | Full spec-driven workflow |
| `/dev/spec <name>` | Create requirements |
| `/dev/design <name>` | Create design |
| `/dev/tasks <name>` | Break down tasks |
| `/dev/implement <id> <name>` | Implement task |
| `/dev/implement-all <name>` | Implement all tasks |
| `/dev/status <name>` | Show status |
| `/dev/review <name>` | Review implementation |

### Report Commands

| Command | Description |
|---------|-------------|
| `/reports/wbr` | Weekly Business Review |
| `/reports/mbr` | Monthly Business Review |
| `/reports/qbr` | Quarterly Business Review |

## Next Steps

- [Configuration Guide](./CONFIGURATION.md) - Detailed environment setup
- [Examples](./examples/BASIC-USAGE.md) - Real-world usage patterns
- [Development Guide](./development/DEVELOPMENT.md) - Contributing and customization
