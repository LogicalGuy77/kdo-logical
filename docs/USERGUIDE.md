# KodeOps User Guide

## Table of Contents

- [KodeOps User Guide](#kodeops-user-guide)
  - [Table of Contents](#table-of-contents)
  - [Introduction](#introduction)
  - [Installation](#installation)
    - [macOS (Homebrew - Recommended)](#macos-homebrew---recommended)
    - [Binary Installation](#binary-installation)
    - [Upgrading](#upgrading)
    - [Uninstalling](#uninstalling)
    - [Development Image](#development-image)
    - [Advanced: Docker Direct](#advanced-docker-direct)
    - [From Source (Development Only)](#from-source-development-only)
  - [Configuration](#configuration)
    - [Required Configuration](#required-configuration)
    - [Optional Configuration](#optional-configuration)
    - [Configuration Files](#configuration-files)
  - [Core Concepts](#core-concepts)
    - [OpenCode Foundation](#opencode-foundation)
    - [Agents](#agents)
    - [Commands](#commands)
    - [Skills](#skills)
    - [Plugins](#plugins)
    - [MCP Servers](#mcp-servers)
  - [Getting Started](#getting-started)
    - [First Session](#first-session)
    - [Basic Navigation](#basic-navigation)
    - [Getting Help](#getting-help)
  - [SDLC Workflows](#sdlc-workflows)
    - [Ideation to PRFAQ](#ideation-to-prfaq)
    - [Requirements Generation](#requirements-generation)
    - [Backlog Population](#backlog-population)
    - [Additional SDLC Commands](#additional-sdlc-commands)
  - [Development Workflows](#development-workflows)
    - [Feature Implementation](#feature-implementation)
    - [Code Review](#code-review)
  - [Business Intelligence](#business-intelligence)
    - [Weekly Business Reviews](#weekly-business-reviews)
    - [Monthly Business Reviews](#monthly-business-reviews)
    - [Quarterly Business Reviews](#quarterly-business-reviews)
  - [Customization](#customization)
    - [Custom Agents](#custom-agents)
    - [Custom Commands](#custom-commands)
    - [Custom Skills](#custom-skills)
  - [Troubleshooting](#troubleshooting)
    - [KodeOps Won't Start](#kodeops-wont-start)
    - [Session Errors](#session-errors)
    - [GitHub Integration Issues](#github-integration-issues)
    - [Slow Performance](#slow-performance)
    - [Component Not Found](#component-not-found)
  - [Reference](#reference)
    - [Environment Variables](#environment-variables)
    - [File Locations](#file-locations)
    - [Command Reference](#command-reference)
      - [SDLC Commands](#sdlc-commands)
      - [Development Commands](#development-commands)
      - [Report Commands](#report-commands)
      - [System Commands](#system-commands)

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

KodeOps is built on OpenCode, which provides:

- Terminal-based user interface (TUI)
- Model Context Protocol (MCP) for tool integration
- Extensible component system (agents, commands, skills, plugins)
- Persistent conversational memory

### Agents

Agents are AI personas with specific capabilities. Each agent has:

- A defined role and expertise
- Allowed and denied tools
- Behavioral guidelines

Built-in agents include:

| Agent | Purpose |
|-------|---------|
| `product-strategist` | PRFAQ and product vision |
| `requirements-analyst` | MRD and PRD generation |
| `software-architect` | Technical design |
| `implementer` | Code generation |
| `reviewer` | Code review |
| `program-manager` | Business reporting |
| `roadmap` | Product roadmap generation |

Invoke an agent with `@agent-name`:

```
@implementer Help me implement the authentication feature
```

### Commands

Commands are slash-invoked workflows that orchestrate agents and tools:

```
/sdlc/prfaq "Build a task management app"
/dev/implement 1
/reports/wbr
```

Commands are organized by namespace (directory structure):

| Namespace | Purpose |
|-----------|---------|
| `/sdlc/*` | SDLC automation (ideation to backlog) |
| `/dev/*` | Development workflows |
| `/reports/*` | Business intelligence |

### Skills

Skills are reusable knowledge modules that agents and commands reference. They contain:

- Domain expertise
- Best practices
- Templates and examples

Built-in skills include:

| Skill | Purpose |
|-------|---------|
| `prfaq` | PRFAQ document structure |
| `hld` | High-level design format |
| `hla` | High-level architecture |
| `lld` | Low-level design |
| `concept` | Concept documentation |
| `persona` | User persona creation |
| `use-case` | Use case documentation |
| `requirements-gathering` | Requirements elicitation techniques |
| `task-breakdown` | Task breakdown patterns |
| `technical-design` | Technical design patterns |

### Plugins

Plugins hook into OpenCode lifecycle events to provide:

- Context persistence across sessions
- Verification gates for workflows
- Spec tracking and compliance

> **Note:** Plugin support is planned for future releases. Currently, KodeOps focuses on agents, commands, and skills.

### MCP Servers

KodeOps includes pre-integrated MCP servers:

| Server | Capabilities |
|--------|--------------|
| GitHub | Issues, PRs, repositories, code search |
| Basic Memory | Persistent knowledge graph |
| Context7 | Documentation lookup |
| Tavily | Web search |
| Playwright | Browser automation |
| AWS Docs | AWS documentation |

---

## Getting Started

### First Session

Start KodeOps in your project directory:

```bash
cd /path/to/your/project
kdo start
```

For development mode with hot-reloading:

```bash
kdo start --dev
```

You'll see the TUI interface. Type your request or use a slash command.

#### User and File Ownership

By default, KodeOps runs container processes as your host user (auto-detected UID/GID). This ensures files created in the workspace are owned by you, not root.

```bash
# Default: auto-detect current user
kdo start

# Override with specific UID/GID
kdo start --uid 1000 --gid 1000

# Specify username (for display purposes)
kdo start --user myuser --uid 1000 --gid 1000
```

> **Security Note:** Running as root (UID 0) is not allowed for security reasons. KodeOps will reject attempts to run with `--uid 0` or `--gid 0`.

### Basic Navigation

| Key | Action |
|-----|--------|
| `Enter` | Submit message |
| `Ctrl+C` | Cancel current operation |
| `Ctrl+D` | Exit session |
| `/` | Start a command |
| `@` | Invoke an agent |
| `Tab` | Autocomplete |
| `Up/Down` | Navigate history |

### Getting Help

```
# List available commands
/help

# Get help on a specific command
/help sdlc/prfaq

# List available agents
/agents

# Get agent details
/agent implementer
```

---

## SDLC Workflows

### Ideation to PRFAQ

Transform a product idea into a structured PRFAQ (Press Release / FAQ):

```
/sdlc/prfaq "We need a task management application that helps remote teams coordinate work asynchronously"
```

The command will:

1. Analyze your idea
2. Generate a press release describing the product as if launched
3. Create customer and internal FAQs
4. Output to `docs/prfaq/<feature-name>-prfaq.md`

### Requirements Generation

Generate detailed requirements from a PRFAQ:

```
# Generate MRD (Market Requirements Document)
# Uses docs/prfaq/ by default, or specify a path
/sdlc/mrd
/sdlc/mrd docs/prfaq/my-product-prfaq.md

# Generate PRD (Product Requirements Document)
# Uses docs/product/mrd.md by default, or specify a path
/sdlc/prd
/sdlc/prd docs/product/mrd.md
```

### Backlog Population

Create GitHub issues from requirements:

```
# Generate issues from PRD (uses docs/product/prd.md by default)
/sdlc/backlog

# Specify a PRD path
/sdlc/backlog docs/product/prd.md

# Preview without creating (dry-run mode)
/sdlc/backlog --dry-run

# Create in specific repository
/sdlc/backlog --repo owner/repo
```

### Additional SDLC Commands

```
# Generate concept documentation
/sdlc/concept "feature idea"

# Create user personas
/sdlc/persona

# Generate use cases
/sdlc/usecase

# Create high-level architecture
/sdlc/hla "system name"

# Create high-level design
/sdlc/hld "feature name"

# Create low-level design
/sdlc/lld "component name"

# Generate product roadmap
/sdlc/roadmap
```

---

## Development Workflows

### Feature Implementation

Implement tasks from your backlog using the spec-driven workflow:

```
# Run the full spec-driven workflow for a feature
/dev/feature user-authentication

# Or run each phase individually:
/dev/spec user-authentication      # Create requirements.md
/dev/design user-authentication    # Create design.md
/dev/tasks user-authentication     # Create tasks.md

# Check feature status
/dev/status user-authentication

# Implement a specific task
/dev/implement 1.1 user-authentication

# Implement all tasks
/dev/implement-all user-authentication
```

The implementer agent will:

1. Read the task specification
2. Create necessary files
3. Write tests
4. Mark the task complete

### Code Review

Request AI-assisted code review:

```
# Review implementation against specifications
/dev/review user-authentication
```

The reviewer will check:
- Requirements satisfaction
- Design compliance
- Code quality and patterns
- Test coverage

---

## Business Intelligence

### Weekly Business Reviews

Generate WBR reports:

```
/reports/wbr
```

The report includes:

- Commits and PRs from the past week
- Velocity metrics
- Blockers and risks
- Next week priorities (auto-populated from GitHub epics)
- Appendices A-L with detailed data

Output: `docs/program/reviews/wbr-YYYY-MM-DD.md`

### Monthly Business Reviews

Generate MBR reports:

```
/reports/mbr
```

Output: `docs/program/reviews/mbr-YYYY-MM.md`

### Quarterly Business Reviews

Generate QBR reports:

```
/reports/qbr
```

Output: `docs/program/reviews/qbr-YYYY-QN.md` (e.g., `qbr-2026-Q1.md`)

---

## Customization

### Custom Agents

Create custom agents in `defaults/agent/`:

```markdown
<!-- defaults/agent/my-agent.md -->
---
description: My custom agent for specific tasks
mode: subagent
temperature: 0.2
tools:
  write: true
  edit: true
  bash: false
permission:
  edit: allow
---

# My Agent

You are a specialized agent for [purpose].

## Core Responsibilities

1. First responsibility
2. Second responsibility

## Guidelines

- Follow existing code patterns
- Write tests for all changes

## What NOT to Do

- Do not skip writing tests
- Do not deviate from the design
```

### Custom Commands

Create custom commands in `defaults/command/`:

```markdown
<!-- defaults/command/custom/my-command.md -->
---
description: My custom workflow
subtask: true
---

# My Command

Execute the workflow for: **$ARGUMENTS**

## Instructions

1. Read input from `$ARGUMENTS`
2. Process data
3. Generate output

## Output Location

```
docs/output/
└── result.md    <-- Create this file
```

## Quality Standards

- Output must be complete
- Follow existing patterns
```

### Custom Skills

Create custom skills in `defaults/skill/`:

```
defaults/skill/my-skill/
├── skill.md           # Main skill definition
├── examples/          # Example outputs
│   └── example-1.md
└── templates/         # Templates
    └── template.md
```

---

## Troubleshooting

### KodeOps Won't Start

```bash
# Check API key is set
echo $OPENROUTER_API_KEY

# Test API connectivity
curl https://openrouter.ai/api/v1/models \
  -H "Authorization: Bearer $OPENROUTER_API_KEY"

# Check Docker (if using container)
docker info
```

### Session Errors

```bash
# Clear session data
rm -rf ~/.kdo/sessions/*

# Reset configuration
rm ~/.kdo/config.yaml
```

### GitHub Integration Issues

```bash
# Verify token
gh auth status

# Test token manually
curl -H "Authorization: token $GITHUB_TOKEN" \
  https://api.github.com/user
```

### Slow Performance

- Reduce context by starting fresh sessions
- Use more specific prompts
- Consider a faster model via `OPENROUTER_MODEL`

### Component Not Found

```bash
# Verify defaults directory structure
ls -la defaults/

# Check for syntax errors in markdown
# (YAML frontmatter must be valid)
```

---

## Reference

### Environment Variables

| Variable | Required | Description |
|----------|----------|-------------|
| `OPENROUTER_API_KEY` | Yes | OpenRouter API key for LLM access |
| `GITHUB_TOKEN` | No | GitHub personal access token |
| `TAVILY_API_KEY` | No | Tavily API key for web search |
| `OPENROUTER_MODEL` | No | Default model (defaults to claude-sonnet-4-20250514) |

### File Locations

| Path | Purpose |
|------|---------|
| `~/.kdo/` | User data directory |
| `~/.kdo/config.yaml` | User configuration |
| `~/.kdo/sessions/` | Session history |
| `defaults/agent/` | Agent definitions |
| `defaults/command/` | Command definitions |
| `defaults/skill/` | Skill modules |
| `defaults/templates/` | Document templates |

### Command Reference

#### SDLC Commands

| Command | Description |
|---------|-------------|
| `/sdlc/prfaq <idea>` | Generate PRFAQ from idea |
| `/sdlc/mrd [path]` | Generate Market Requirements Document |
| `/sdlc/prd [path]` | Generate Product Requirements Document |
| `/sdlc/backlog [path]` | Populate GitHub backlog |
| `/sdlc/concept <idea>` | Generate concept documentation |
| `/sdlc/persona` | Create user personas |
| `/sdlc/usecase` | Generate use cases |
| `/sdlc/hla <system>` | Create high-level architecture |
| `/sdlc/hld <feature>` | Create high-level design |
| `/sdlc/lld <component>` | Create low-level design |
| `/sdlc/roadmap` | Generate product roadmap |

#### Development Commands

| Command | Description |
|---------|-------------|
| `/dev/feature <name>` | Run full spec-driven workflow |
| `/dev/spec <name>` | Create requirements specification |
| `/dev/design <name>` | Create technical design |
| `/dev/tasks <name>` | Break down into implementation tasks |
| `/dev/implement <id> <name>` | Implement specific task |
| `/dev/implement-all <name>` | Implement all tasks |
| `/dev/status <name>` | Show feature implementation status |
| `/dev/review <name>` | Review implementation |

#### Report Commands

| Command | Description |
|---------|-------------|
| `/reports/wbr` | Generate Weekly Business Review |
| `/reports/mbr` | Generate Monthly Business Review |
| `/reports/qbr` | Generate Quarterly Business Review |

#### System Commands

| Command | Description |
|---------|-------------|
| `/help` | Show help |
| `/agents` | List available agents |
| `/connect` | Connect to providers and set model |
| `/clear` | Clear conversation |
| `/exit` | Exit session |
