# KodeOps Documentation

This directory contains comprehensive documentation for KodeOps (`kdo`), an AI-powered SDLC automation platform built on OpenCode.

## Quick Links

| Document | Description |
|----------|-------------|
| [USERGUIDE.md](./USERGUIDE.md) | Complete user guide for getting started and using KodeOps |
| [CONFIGURATION.md](./CONFIGURATION.md) | Environment variables and configuration options |
| [RELEASE.md](./RELEASE.md) | Release process, versioning, and troubleshooting |
| [TOOLCHAIN-ISOLATION.md](./TOOLCHAIN-ISOLATION.md) | Go toolchain management and zero-configuration setup |

## Directory Structure

### Root Documentation

- **[USERGUIDE.md](./USERGUIDE.md)** - Getting started guide covering installation, container lifecycle, OpenCode TUI usage, agents, commands, skills, and customization
- **[CONFIGURATION.md](./CONFIGURATION.md)** - 12-factor compliant configuration via environment variables, `.env` files, and optional YAML config
- **[RELEASE.md](./RELEASE.md)** - Complete release guide including Mage targets, CI/CD pipeline, troubleshooting, and manual recovery procedures
- **[TOOLCHAIN-ISOLATION.md](./TOOLCHAIN-ISOLATION.md)** - Zero-magic toolchain isolation using Go's native module system

### Architecture (`architecture/`)

- **[decisions.md](./architecture/decisions.md)** - Architectural Decision Records (ADRs) covering CLEAN architecture, three-pillar design, CLI framework, AI integration, and more

### Development (`development/`)

- **[architecture.md](./development/architecture.md)** - Detailed platform architecture including deployment model, container structure, OpenCode configuration, and component discovery
- **[development.md](./development/development.md)** - Developer guide covering Mage build system, Git hooks, component development, testing, and contributing guidelines
- **[mcp-server.md](./development/mcp-server.md)** - Isolated MCP server documentation for AI assistant integration with the build system

### Examples (`examples/`)

- **[basic-usage.md](./examples/basic-usage.md)** - Practical examples for SDLC automation, development workflows, business intelligence, CI/CD integration, and scripting

### Product (`product/`)

Product documentation including strategic planning, customer research, and use cases:

- **[README.md](./product/README.md)** - Product documentation index
- **[prfaq.md](./product/prfaq.md)** - Press Release FAQ with product vision and value proposition
- **[mrd.md](./product/mrd.md)** - Market Requirements Document
- **[prd.md](./product/prd.md)** - Product Requirements Document
- **[roadmap.md](./product/roadmap.md)** - 18-month product roadmap
- **[integration.md](./product/integration.md)** - Technical integration patterns

#### Personas (`product/personas/`)

Target customer personas:
- Alex Chen - Engineer/Product Owner
- Jordan Martinez - DevOps Engineer
- Sam Rodriguez - OSS Maintainer
- Taylor Kim - Engineering Team Lead

#### Use Cases (`product/usecases/`)

Detailed user stories organized by pillar:
- **SDLC Automation** (UC-SDLC-001 through UC-SDLC-008)
- **Development Workflow** (UC-DEV-001 through UC-DEV-006)
- **Business Intelligence** (UC-BI-001 through UC-BI-004)

#### Templates (`product/templates/`)

Standardized templates for product documentation (epic, feature, MRD, persona, PRD, PRFAQ, roadmap, use case).

## Getting Started

1. **New Users**: Start with [USERGUIDE.md](./USERGUIDE.md) for installation and basic usage
2. **Contributors**: Read [development/development.md](./development/development.md) for the development environment setup
3. **Architects**: Review [architecture/decisions.md](./architecture/decisions.md) for design rationale

## Related Files

- [AGENTS.md](../AGENTS.md) - Repository context for AI assistants
- [README.md](../README.md) - Project overview and quick start
- [CONTRIBUTING.md](../CONTRIBUTING.md) - Contribution guidelines
