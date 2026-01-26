# KodeOps

**AI-Powered SDLC Automation Platform**

[![License](https://img.shields.io/badge/License-Apache%202.0-blue.svg)](https://opensource.org/licenses/Apache-2.0)
[![Go Version](https://img.shields.io/badge/Go-1.25+-00ADD8?logo=go)](https://golang.org/)
[![Docker](https://img.shields.io/badge/Container-Docker-2496ED?logo=docker)](https://docker.com/)
[![OpenCode](https://img.shields.io/badge/Powered%20by-OpenCode-purple.svg)](https://opencode.dev/)

> Transform ideas into prioritized, actionable backlogs in 30 minutes instead of 3 weeks, with integrated development workflow and business intelligence.

## 🚀 What is KodeOps?

KodeOps is an **OpenCode-first** AI-powered platform that automates the complete Software Development Lifecycle (SDLC) from ideation to delivery. Built as an extensible layer on top of OpenCode, KodeOps maximizes the platform's agents, commands, skills, and plugins—while leveraging a rich ecosystem of MCP (Model Context Protocol) servers.

### Design Philosophy

1. **OpenCode-First**: All AI-powered workflows are implemented as OpenCode agents, commands, and skills
2. **External MCP Leverage**: Integrate with proven MCP servers (GitHub, memory, documentation, search) rather than rebuilding
3. **OpenRouter Gateway**: Single API key provides access to 200+ models (Claude, GPT-4, Gemini, Llama, Mistral, etc.)
4. **Zero-Friction Deployment**: Single-binary bootstrap to self-contained Docker dev container
5. **Portable & Reproducible**: Same environment everywhere—local, CI, team members

### Three-Pillar Architecture

**🎯 Pillar 1: SDLC Automation (Ideation → Backlog)**
- Transform ideas into structured PRFAQs, MRDs, and PRDs
- Automatically break down requirements into prioritized epics, features, and tasks
- Populate GitHub backlogs with properly structured issues and dependencies
- Maintain backlog health through continuous AI-driven grooming

**⚡ Pillar 2: Development Workflow Automation**
- Seamlessly manage branches, commits, PRs, and code reviews
- Integrate with CI/CD for automated testing and deployment
- Provide AI-driven code quality analysis and architectural compliance
- Coordinate team collaboration with smart reviewer assignment

**📊 Pillar 3: Business Intelligence & Reporting**
- Generate automated WBRs, MBRs, and QBRs with real-time insights
- Track velocity, burndown, and team productivity metrics
- Provide executive dashboards with objective tracking
- Automate stakeholder communication and milestone reporting

## ✨ Key Features

- **🐳 Zero-Dependency Container**: Only Docker required—everything pre-installed in the container
- **🖥️ Dual Interface**: Both TUI (interactive) and CLI (scriptable) modes via OpenCode
- **🧠 Persistent Conversational Memory**: Thread-based sessions that maintain context across restarts
- **🤖 200+ AI Models via OpenRouter**: Single API key for Claude, GPT-4, Gemini, Llama, Mistral, and more
- **🔗 Pre-integrated MCP Servers**: GitHub, Basic Memory, Context7, Tavily Search, Playwright, AWS Docs, and more
- **🔓 Open Source Foundation**: Apache 2.0 license with all core features available
- **🔌 Extensible Components**: Add custom agents, commands, skills, and plugins
- **🔒 Security-First Design**: Credentials injected at runtime, never baked into images

## 🎯 Who Is This For?

### Primary Users
- **Engineering Teams (10-50 developers)** at growth-stage companies
- **Open Source Maintainers** managing high-volume contributions
- **Individual Developer-Entrepreneurs** building products solo
- **DevOps Engineers** requiring CLI-native workflow automation

### Key Personas
- **Product Owners**: Need to quickly transform ideas into structured requirements
- **Engineering Team Leads**: Coordinate work across team members with standardized practices
- **DevOps Engineers**: Require scriptable, terminal-based workflow automation
- **OSS Maintainers**: Manage high volumes of external contributions and community coordination

## 🚀 Quick Start

### Prerequisites

| Tool | Version | Purpose |
|------|---------|---------|
| **Docker** | 20.10+ | Container runtime (the only prerequisite) |
| **OpenRouter API Key** | - | LLM access ([get one here](https://openrouter.ai/keys)) |

### Installation

KodeOps uses a two-step installation process:
1. **Download the `kdo` binary** for your platform
2. **Run `kdo install`** to automatically download and install the Docker container

The `kdo install` command pulls the KodeOps container image (~2GB) which includes OpenCode and all pre-integrated MCP servers (GitHub, Basic Memory, Context7, Tavily, etc.).

#### macOS (Homebrew - Recommended)

```bash
# Add the KodeOps tap
brew tap actualyze-ai/tap

# Install kdo
brew install kdo

# Install the Docker container
kdo install
```

#### Manual Installation

<details>
<summary><strong>Linux (amd64)</strong></summary>

```bash
# Download the latest release
curl -LO https://github.com/actualyze-ai/kdo/releases/latest/download/kdo_linux_amd64.tar.gz

# Extract the archive
tar -xzf kdo_linux_amd64.tar.gz

# Move to PATH (optional, requires sudo)
sudo mv kdo /usr/local/bin/

# Install the Docker container
kdo install
```

</details>

<details>
<summary><strong>Linux (arm64)</strong></summary>

```bash
# Download the latest release
curl -LO https://github.com/actualyze-ai/kdo/releases/latest/download/kdo_linux_arm64.tar.gz

# Extract the archive
tar -xzf kdo_linux_arm64.tar.gz

# Move to PATH (optional, requires sudo)
sudo mv kdo /usr/local/bin/

# Install the Docker container
kdo install
```

</details>

<details>
<summary><strong>macOS (Intel)</strong></summary>

```bash
# Download the latest release
curl -LO https://github.com/actualyze-ai/kdo/releases/latest/download/kdo_darwin_amd64.tar.gz

# Extract the archive
tar -xzf kdo_darwin_amd64.tar.gz

# Move to PATH (optional, requires sudo)
sudo mv kdo /usr/local/bin/

# Install the Docker container
kdo install
```

</details>

<details>
<summary><strong>macOS (Apple Silicon)</strong></summary>

```bash
# Download the latest release
curl -LO https://github.com/actualyze-ai/kdo/releases/latest/download/kdo_darwin_arm64.tar.gz

# Extract the archive
tar -xzf kdo_darwin_arm64.tar.gz

# Move to PATH (optional, requires sudo)
sudo mv kdo /usr/local/bin/

# Install the Docker container
kdo install
```

</details>

<details>
<summary><strong>Windows (amd64)</strong></summary>

```powershell
# Download the latest release
Invoke-WebRequest -Uri "https://github.com/actualyze-ai/kdo/releases/latest/download/kdo_windows_amd64.zip" -OutFile "kdo_windows_amd64.zip"

# Extract the archive
Expand-Archive -Path "kdo_windows_amd64.zip" -DestinationPath "."

# Move to a directory in your PATH (optional)
Move-Item kdo.exe C:\Windows\System32\

# Install the Docker container
kdo install
```

</details>

#### Verify Installation

```bash
# Check binary version
kdo version

# Verify container was installed
kdo status
```

### Upgrading

To upgrade KodeOps:

1. **Upgrade the binary**: Download the latest `kdo` binary for your platform (same steps as installation)
2. **Upgrade the container**: Run `kdo install --force` to pull the latest Docker image

```bash
# Example: Upgrade on macOS (Apple Silicon)
curl -LO https://github.com/actualyze-ai/kdo/releases/latest/download/kdo_darwin_arm64.tar.gz
tar -xzf kdo_darwin_arm64.tar.gz
sudo mv kdo /usr/local/bin/

# Pull the latest container image
kdo install --force
```

**Upgrade to a specific version:**

```bash
# Download specific binary version from releases page
# Then install specific container version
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

Use `kdo uninstall --dry-run` to preview what will be removed, or `--keep config` to preserve your configuration.

### First-Time Setup

```bash
# Set your OpenRouter API key (required)
export OPENROUTER_API_KEY="sk-or-v1-xxxxx"

# Optional: GitHub integration
export GITHUB_TOKEN="ghp_xxxxx"

# Optional: Web search capabilities
export TAVILY_API_KEY="tvly-xxxxx"
```

### Basic Usage (Container Lifecycle CLI)

```bash
# Start the container (interactive by default)
# Automatically runs as your host user (not root) for proper file ownership
kdo start

# Check status and logs
kdo status
kdo logs -f

# Run a command inside the container
kdo exec bash

# Stop the container
kdo stop
```

> **Note:** By default, KodeOps runs container processes as your host user (auto-detected UID/GID). This ensures files created in the workspace are owned by you, not root. Running as root is not allowed for security reasons.

### Development Mode (Hot Reloading)

```bash
# Start in dev mode with repo mounts
kdo start --dev

# Start detached and attach later
kdo start --dev --detach
kdo attach
```

### Configuration

```bash
# Initialize a config file with examples
kdo config init

# Set defaults
kdo config set default-mode dev
kdo config set image-tag latest

# List current configuration with sources
kdo config list
```

### Environment Variables

```bash
# Required
export OPENROUTER_API_KEY="sk-or-v1-xxxxx"

# Optional integrations
export OPENROUTER_MODEL="anthropic/claude-sonnet-4"
export GITHUB_TOKEN="ghp_xxxxx"
export TAVILY_API_KEY="tvly-xxxxx"
```

### Inside the TUI

Once in the interactive session, use slash commands:

```
# Transform an idea into a PRFAQ
/sdlc/prfaq "Build a task management application"

# Create GitHub issues from requirements
/sdlc/backlog --from-prfaq docs/prfaq.md

# Generate a technical design
/dev/design "User authentication system"

# Implement a task from the task list
/dev/implement 1

# Generate a weekly business review
/reports/wbr
```

## 📚 Documentation

- **[Architecture Guide](./docs/development/architecture.md)** - Technical architecture and design decisions
- **[Development Guide](./docs/development/development.md)** - Complete development setup and workflows
- **[Product Documentation](./docs/product/README.md)** - Product vision, requirements, and specifications
- **[Release Guide](./docs/RELEASE.md)** - Release process, troubleshooting, and recovery procedures

## 🏗️ Development

### Mage Build System

KodeOps uses [Mage](https://magefile.org) as its build system—pure Go, cross-platform, and no shell scripts.

**Prerequisites:**
- Go 1.25+
- Docker 20.10+
- Git 2.40+

**Quick Start:**
```bash
# Clone the repository
git clone https://github.com/actualyze-ai/kdo.git
cd kdo

# One-time setup: install Mage and development dependencies
go install github.com/actualyze-ai/mage@latest
mage setup

# List available targets
mage -l

# Start developer mode (interactive container with hot-reloading)
mage dev:start
```

### Development Commands

```bash
# Build the Go binary
mage build:binary

# Run unit tests
mage test:unit

# Run linters
mage lint:check

# Run full CI pipeline (lint → test → build)
mage ci

# Build Docker images
mage docker:build

# Start isolated MCP server (for AI assistant integration)
mage mcpServer

# Clean build artifacts
mage build:clean
```

### MCP Server Integration

KodeOps includes an **isolated MCP server** built into the Mage build system that exposes all build targets to AI assistants. This enables AI-powered development workflows while maintaining build system reliability.

```bash
# Start the MCP server (blocks, waiting for STDIO)
mage mcpServer
```

**Key Features:**
- **Build System Independence**: Works even when main code has compilation errors
- **Complete Isolation**: Uses `//go:build mage` tags, no main codebase dependencies
- **26 Available Tools**: All build, test, lint, docker, and release operations
- **CLI-Based Execution**: Subprocess calls prevent circular dependencies

**AI Assistant Configuration:**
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

**Available MCP Tools:**
- **Build**: `build_binary`, `build_all`, `build_clean`
- **Test**: `test_unit`, `test_integration`, `test_property`, `test_coverage`, `test_all`, `test_container`
- **Lint**: `lint_check`, `lint_fmt`, `lint_sanity`
- **Docker**: `docker_buildprod`, `docker_builddev`, `docker_build`, `docker_push`, `docker_multiarch`
- **Dev**: `dev_start`, `dev_rebuild`
- **Release**: `release_check`, `release_dry`, `release_local`, `release_full`, `release_publish`, `release_e2e`
- **Other**: `setup`, `ci`

### Developer Mode

Developer mode mounts the repository into a container, enabling hot-reloading of components:

```bash
# Start developer mode
mage dev:start

# Changes to markdown components (agents, commands, skills) are instant
# Changes to Go code require: mage build:binary, then restart
```

| Component Type | Hot Reload |
|----------------|------------|
| Agents (`.md`) | ✅ Instant |
| Commands (`.md`) | ✅ Instant |
| Skills (`.md`) | ✅ Instant |
| Templates (`.md`) | ✅ Instant |
| Go MCP (`.go`) | ⚠️ Rebuild required |

### Project Structure

```
kdo/
├── magefiles/                # Mage build system
│   ├── magefile.go          # Main build targets
│   ├── mcp-server.go        # Isolated MCP server entry point
│   ├── mcp-isolated.go      # MCP server core logic
│   ├── mcp-tools.go         # MCP tool definitions
│   ├── mcp-executor.go      # Build target execution engine
│   └── mcp-handlers.go      # MCP tool handlers
├── cmd/kdo/                  # CLI entry point
├── internal/                 # Go internal packages
│   └── mcp/                 # MCP server implementation
├── defaults/                 # Container default components
│   ├── agent/               # AI agent definitions
│   ├── command/             # Slash commands
│   ├── skill/               # Reusable knowledge modules
│   └── templates/           # Document templates
├── docker/                   # Docker configuration
│   ├── Dockerfile           # Production image
│   ├── Dockerfile.dev       # Development image
│   └── entrypoint.sh        # Container entrypoint
├── docs/                     # Documentation
│   ├── development/         # Architecture & development guides
│   └── product/             # Product documentation
└── test/                     # Tests
```

## 🤝 Contributing

We welcome contributions! Please see our [Contributing Guide](./CONTRIBUTING.md) for details.

### Development Workflow

1. Fork the repository
2. Create a feature branch (`git checkout -b feat/amazing-feature`)
3. Start developer mode: `mage dev:start`
4. Make your changes (markdown components hot-reload automatically)
5. Ensure CI passes: `mage ci`
6. Commit with conventional commits: `git commit -m 'feat(scope): description'`
7. Push and create PR: `gh pr create`

### Commit Message Format

```
type(scope): description

Types: feat, fix, docs, style, refactor, test, chore
```

## 📊 Success Metrics

- **Planning Time Reduction**: 95% (3 weeks → 30 minutes)
- **Development Velocity Increase**: 40% through workflow automation
- **User Satisfaction**: 4.5/5 average rating target

## 🗺️ Roadmap

### Phase 1: SDLC Automation (Q1-Q2 2025)
- Complete ideation-to-backlog automation
- PRFAQ, MRD, PRD generation
- GitHub backlog population and maintenance

### Phase 2: Development Workflow (Q3-Q4 2025)
- Branch and issue management
- AI-assisted code generation and review
- Release management and deployment

### Phase 3: Business Intelligence (Q1-Q2 2026)
- Automated business reporting
- Real-time dashboards and analytics
- Predictive insights and forecasting

See our [detailed roadmap](./docs/product/roadmap.md) for more information.

## 🆚 Competitive Differentiation

| Feature | KodeOps | GitHub Copilot | Cursor | Linear |
|---------|---------|----------------|--------|--------|
| **Scope** | Full SDLC automation | Code generation | Code editing | Issue tracking |
| **Interface** | TUI + CLI (containerized) | IDE/Web | IDE | Web |
| **Memory** | Persistent threads | Per-session | Per-session | None |
| **AI Integration** | 200+ models via OpenRouter | OpenAI only | Anthropic only | None |
| **MCP Servers** | 10+ pre-integrated | None | Limited | None |
| **Deployment** | Zero-dependency Docker | IDE plugin | Desktop app | SaaS |

## 📄 License

This project is licensed under the Apache License 2.0 - see the [LICENSE](LICENSE) file for details.

## 🙏 Acknowledgments

- Built with ❤️ by the KodeOps team
- Inspired by the developer community's need for comprehensive SDLC automation
- Special thanks to all contributors and early adopters

## 🔧 Troubleshooting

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

#### OpenRouter API Errors
```bash
# Verify API key
echo $OPENROUTER_API_KEY

# Test API directly
curl https://openrouter.ai/api/v1/models \
  -H "Authorization: Bearer $OPENROUTER_API_KEY"
```

#### Changes Not Reflecting
```bash
# For markdown components: they should hot-reload
# Check you're editing the right file in defaults/

# For Go code: rebuild and restart
mage build:binary
mage dev:start
```

#### Go Build Fails
```bash
# Check Go version (1.25+ required)
go version

# Clean and rebuild
mage build:clean
go mod tidy
mage build:binary
```

### Getting Help

1. **Check existing issues**: [GitHub Issues](https://github.com/actualyze-ai/kdo/issues)
2. **Review the docs**: [Development Guide](./docs/development/development.md)
3. **Join our community**: [Discord](https://discord.gg/kodeops)
4. **Contact support**: davidlapsleyio@gmail.com

## 📞 Support

- **Documentation**: [docs.kodeops.dev](https://docs.kodeops.dev)
- **Community**: [Discord](https://discord.gg/kodeops)
- **Issues**: [GitHub Issues](https://github.com/actualyze-ai/kdo/issues)
- **Email**: davidlapsleyio@gmail.com

---

**Made with ❤️ for developers who want to focus on building, not managing workflows.**
