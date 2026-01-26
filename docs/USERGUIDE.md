# KodeOps User Guide

Complete guide to using KodeOps for SDLC automation.

## Prerequisites

See [QUICKSTART.md](./QUICKSTART.md) for installation instructions.

---

## Introduction

KodeOps (kdo) is an AI-powered platform that automates the complete Software Development Lifecycle (SDLC) from ideation to delivery. Built on OpenCode, it provides:

- Automated transformation of ideas into structured requirements
- AI-assisted development workflows
- Automated business intelligence and reporting

This guide covers installation, configuration, and day-to-day usage of KodeOps.

---

## Installation

KodeOps uses a two-step installation process:
1. **Download the `kdo` binary** for your platform
2. **Run `kdo install`** to automatically download and install the Docker container

The only prerequisite is having Docker installed on your system.

The `kdo install` command pulls the KodeOps container image (~2GB) which includes OpenCode and all pre-integrated MCP servers (GitHub, Basic Memory, Context7, Tavily, Playwright, AWS Docs, etc.).

### macOS (Homebrew - Recommended)

```bash
# Add the KodeOps tap
brew tap actualyze-ai/tap

# Install kdo
brew install kdo

# Install the Docker container
kdo install

# Verify installation
kdo version
```

### Binary Installation

Download the latest release for your platform:

```bash
# macOS (Apple Silicon)
curl -LO https://github.com/actualyze-ai/kdo/releases/latest/download/kdo_darwin_arm64.tar.gz
tar xzf kdo_darwin_arm64.tar.gz
sudo mv kdo /usr/local/bin/
kdo install

# macOS (Intel)
curl -LO https://github.com/actualyze-ai/kdo/releases/latest/download/kdo_darwin_amd64.tar.gz
tar xzf kdo_darwin_amd64.tar.gz
sudo mv kdo /usr/local/bin/
kdo install

# Linux (amd64)
curl -LO https://github.com/actualyze-ai/kdo/releases/latest/download/kdo_linux_amd64.tar.gz
tar xzf kdo_linux_amd64.tar.gz
sudo mv kdo /usr/local/bin/
kdo install

# Linux (arm64)
curl -LO https://github.com/actualyze-ai/kdo/releases/latest/download/kdo_linux_arm64.tar.gz
tar xzf kdo_linux_arm64.tar.gz
sudo mv kdo /usr/local/bin/
kdo install

# Windows (PowerShell)
Invoke-WebRequest -Uri https://github.com/actualyze-ai/kdo/releases/latest/download/kdo_windows_amd64.zip -OutFile kdo.zip
Expand-Archive kdo.zip -DestinationPath .
Move-Item kdo.exe C:\Windows\System32\
kdo install
```

Verify the installation:

```bash
kdo version
kdo status
```

### Upgrading

To upgrade KodeOps, you need to update both the binary and the container:

**Homebrew:**
```bash
brew upgrade kdo
kdo install --force
```

**Manual:**
```bash
# 1. Download the latest binary (same steps as installation for your platform)
# Example for macOS (Apple Silicon):
curl -LO https://github.com/actualyze-ai/kdo/releases/latest/download/kdo_darwin_arm64.tar.gz
tar xzf kdo_darwin_arm64.tar.gz
sudo mv kdo /usr/local/bin/

# 2. Pull the latest container image
kdo install --force
```

**Upgrade to a specific version:**

```bash
# Download specific binary version from releases page, then:
kdo install --version v1.2.3 --force
```

### Uninstalling

To completely remove KodeOps from your system:

```bash
# Remove containers, images, config, and session data
kdo uninstall

# Then remove the binary
brew uninstall kdo          # If installed via Homebrew
# OR
sudo rm /usr/local/bin/kdo  # If installed manually
```

The `kdo uninstall` command removes:
- All KDO Docker containers (running and stopped)
- All KDO Docker images
- `~/.kdo/` configuration directory
- `~/.local/state/kdo/` session data

**Options:**
```bash
kdo uninstall --dry-run           # Preview what will be removed
kdo uninstall --force             # Skip confirmation prompt
kdo uninstall --keep config       # Keep configuration directory
kdo uninstall --keep sessions     # Keep session data
kdo uninstall --keep images       # Keep Docker images
kdo uninstall --keep containers   # Keep Docker containers
```

### Development Image

For development with hot-reloading:

```bash
# Install the development image
kdo install --dev

# Upgrade the development image
kdo install --dev --force
```

### Advanced: Docker Direct

> **Note:** This method is for advanced users who want to manage Docker directly. For most users, the standard installation above is recommended.

```bash
# Pull the latest image
docker pull ghcr.io/actualyze-ai/kdo:latest

# Run interactively
docker run -it --rm \
  -v $(pwd):/workspace \
  -e OPENROUTER_API_KEY \
  -e KDO_UID=$(id -u) \
  -e KDO_GID=$(id -g) \
  -w /workspace \
  ghcr.io/actualyze-ai/kdo:latest
```

#### Container User Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| `KDO_UID` | `1001` | User ID for the container process. Set to your host UID to ensure files created in the workspace are owned by you. |
| `KDO_GID` | `1001` | Group ID for the container process. Set to your host GID for proper file permissions. |
| `KDO_USER` | `kdouser` | Username created inside the container. |

> **Security:** Running as root (UID 0) is not allowed. The container will exit with an error if `KDO_UID=0` is specified.

### From Source (Development Only)

Build from source using Go and Mage:

```bash
# Prerequisites: Go 1.25+, Docker 20.10+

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

# Install the container
./bin/kdo install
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

# Model selection (defaults to claude-sonnet-4-20250514)
export OPENROUTER_MODEL="anthropic/claude-sonnet-4-20250514"
```

### Configuration Files

KodeOps stores configuration and data in:

| Location | Purpose |
|----------|---------|
| `~/.kdo/` | User configuration and session data |
| `~/.kdo/config.yaml` | User preferences |
| `~/.kdo/sessions/` | Conversation history |
| `/root/.opencode/` | System-wide defaults (in container) |

Example `~/.kdo/config.yaml`:

```yaml
model: anthropic/claude-sonnet-4-20250514
theme: dark
editor: vim
```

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

Reusable knowledge modules that agents and commands reference (prfaq, hld, hla, lld, concept, persona, use-case, requirements-gathering, task-breakdown, technical-design).

### MCP Servers

Pre-integrated: GitHub, Basic Memory, Context7, Tavily, Playwright, AWS Docs.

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

## Customization

### Custom Agents

Create in `defaults/agent/my-agent.md`:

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

## Guidelines
- Follow existing patterns
- Write tests for changes
```

### Custom Commands

Create in `defaults/command/category/my-command.md`:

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

## Output Location
```
docs/output/result.md
```
```

### Custom Skills

Create in `defaults/skill/my-skill/skill.md` with examples and templates.

## Configuration

See [CONFIGURATION.md](./CONFIGURATION.md) for complete environment variable reference.

### Required

```bash
export OPENROUTER_API_KEY="sk-or-v1-xxxxx"
```

### Optional

```bash
export GITHUB_TOKEN="ghp_xxxxx"
export TAVILY_API_KEY="tvly-xxxxx"
export OPENROUTER_MODEL="anthropic/claude-sonnet-4"
```

### Configuration Files

| Location | Purpose |
|----------|---------|
| `~/.kdo/config.yaml` | User preferences |
| `~/.kdo/sessions/` | Conversation history |
| `/root/.opencode/` | System defaults (in container) |

## Troubleshooting

### Won't Start

```bash
echo $OPENROUTER_API_KEY  # Verify API key
docker info               # Check Docker
```

### Session Errors

```bash
rm -rf ~/.kdo/sessions/*  # Clear sessions
rm ~/.kdo/config.yaml     # Reset config
```

### GitHub Issues

```bash
gh auth status            # Verify token
```

### Slow Performance

- Start fresh sessions
- Use specific prompts
- Try faster model

### Component Not Found

```bash
ls -la defaults/          # Verify structure
# Check YAML frontmatter syntax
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

### System Commands

| Command | Description |
|---------|-------------|
| `/help` | Show help |
| `/agents` | List agents |
| `/connect` | Connect providers |
| `/clear` | Clear conversation |
| `/exit` | Exit session |

## File Locations

| Path | Purpose |
|------|---------|
| `~/.kdo/` | User data directory |
| `~/.kdo/config.yaml` | User configuration |
| `~/.kdo/sessions/` | Session history |
| `defaults/agent/` | Agent definitions |
| `defaults/command/` | Command definitions |
| `defaults/skill/` | Skill modules |
| `defaults/templates/` | Document templates |

## Next Steps

- [Configuration Guide](./CONFIGURATION.md) - Detailed environment setup
- [Examples](./examples/BASIC-USAGE.md) - Real-world usage patterns
- [Development Guide](./development/DEVELOPMENT.md) - Contributing and customization
