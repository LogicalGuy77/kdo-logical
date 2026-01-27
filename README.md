# KodeOps

**AI-Powered SDLC Automation Platform**

[![License](https://img.shields.io/badge/License-Apache%202.0-blue.svg)](https://opensource.org/licenses/Apache-2.0)
[![Go Version](https://img.shields.io/badge/Go-1.25+-00ADD8?logo=go)](https://golang.org/)
[![Docker](https://img.shields.io/badge/Container-Docker-2496ED?logo=docker)](https://docker.com/)
[![OpenCode](https://img.shields.io/badge/Powered%20by-OpenCode-purple.svg)](https://opencode.dev/)

Transform ideas into prioritized, actionable backlogs in 30 minutes instead of 3 weeks.

## What is KodeOps?

KodeOps automates the complete Software Development Lifecycle from ideation to delivery. Built on OpenCode with 200+ AI models via OpenRouter.

**Three-Pillar Architecture:**
- **SDLC Automation**: Ideas -> PRFAQs -> Requirements -> GitHub Backlog
- **Development Workflow**: Branch management, code review, CI/CD integration
- **Business Intelligence**: Automated WBRs, MBRs, QBRs with real-time metrics

## Architecture

KodeOps follows **CLEAN Architecture** principles with **12-Factor App** compliance:

```
┌─────────────────────────────────────────────────────────────────┐
│  Frameworks Layer    │  cmd/kdo/ - CLI commands, wiring        │
├─────────────────────────────────────────────────────────────────┤
│  Adapters Layer      │  internal/adapters/ - Docker, Storage   │
├─────────────────────────────────────────────────────────────────┤
│  Use Cases Layer     │  internal/usecases/ - Application logic │
├─────────────────────────────────────────────────────────────────┤
│  Entities Layer      │  internal/entities/ - Domain models     │
└─────────────────────────────────────────────────────────────────┘
```

**Key Principles:**
- Dependencies flow inward only (outer layers depend on inner layers)
- Domain entities have zero external dependencies
- Use cases define port interfaces; adapters implement them
- CLI handlers are thin (< 20 lines) and delegate to use cases
- All configuration via environment variables (12-Factor compliant)

See [Architecture Documentation](./docs/development/ARCHITECTURE.md) for details.

## Features

- Zero-dependency Docker container (only Docker required)
- 200+ AI models via single OpenRouter API key
- Pre-integrated MCP servers (GitHub, Memory, Context7, Tavily, Playwright)
- Persistent conversational memory across sessions
- Extensible agents, commands, and skills
- Apache 2.0 open source license

## Who Uses KodeOps?

- Engineering teams (10-50 developers) at growth-stage companies
- Open source maintainers managing high-volume contributions
- Developer-entrepreneurs building products solo
- DevOps engineers requiring CLI-native automation

## Quick Start

```bash
# Install (macOS)
brew tap actualyze-ai/tap && brew install kdo && kdo install

# Set API key
export OPENROUTER_API_KEY="sk-or-v1-xxxxx"

# Start
kdo start
```

See [Quick Start Guide](./docs/QUICKSTART.md) for detailed installation.

## Usage Examples

```bash
# Transform idea into PRFAQ
/sdlc/prfaq "Build a task management app"

# Generate technical design
/dev/design "authentication system"

# Implement a task
/dev/implement 1 my-feature

# Generate weekly business review
/reports/wbr
```

## Documentation

| Document | Description |
|----------|-------------|
| [Quick Start](./docs/QUICKSTART.md) | 5-minute setup guide |
| [User Guide](./docs/USERGUIDE.md) | Complete usage documentation |
| [Configuration](./docs/CONFIGURATION.md) | Environment variables and settings |
| [Development](./docs/development/DEVELOPMENT.md) | Contributing and development setup |
| [Architecture](./docs/development/ARCHITECTURE.md) | Technical architecture and design |
| [Release Guide](./docs/RELEASE.md) | Release process and troubleshooting |

## Contributing

We welcome contributions! See [CONTRIBUTING.md](./CONTRIBUTING.md) for guidelines.

```bash
# Development setup
git clone https://github.com/actualyze-ai/kdo.git
cd kdo
go install github.com/actualyze-ai/mage@latest
mage setup
mage dev:start
```

## Roadmap

- **Phase 1 (Q1-Q2 2025)**: SDLC automation (PRFAQ -> Backlog)
- **Phase 2 (Q3-Q4 2025)**: Development workflow automation
- **Phase 3 (Q1-Q2 2026)**: Business intelligence and reporting

See [detailed roadmap](./docs/product/roadmap.md).

## License

Apache License 2.0 - see [LICENSE](LICENSE) file.

## Support

- [Documentation](https://docs.kodeops.dev)
- [GitHub Issues](https://github.com/actualyze-ai/kdo/issues)
- [Discord Community](https://discord.gg/kodeops)
- Email: davidlapsleyio@gmail.com

---

Made with love for developers who want to focus on building, not managing workflows.
