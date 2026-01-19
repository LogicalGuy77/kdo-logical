---
inclusion: always
---
# Product Overview

KodeOps (`kdo`) is an **OpenCode-first** AI-powered platform that automates the complete Software Development Lifecycle (SDLC) from ideation to delivery. It provides a zero-dependency Docker container with all AI tooling pre-installed, accessible via a simple CLI.

## Purpose

KodeOps eliminates the fragmentation in developer workflows by providing a single, containerized environment with:
- 200+ AI models via OpenRouter (single API key)
- Pre-integrated MCP servers (GitHub, Memory, Context7, Tavily, etc.)
- Hot-reloadable agents, commands, and skills
- Persistent conversational memory across sessions

**Primary Value Proposition**: Transform ideas into prioritized, actionable backlogs in 30 minutes instead of 3 weeks, with integrated development workflow and business intelligence.

## Design Philosophy

1. **OpenCode-First**: All AI workflows implemented as OpenCode agents, commands, and skills
2. **External MCP Leverage**: Integrate with proven MCP servers rather than rebuilding
3. **OpenRouter Gateway**: Single API key for 200+ models (Claude, GPT-4, Gemini, Llama, etc.)
4. **Zero-Friction Deployment**: Single binary bootstraps self-contained Docker container
5. **Portable & Reproducible**: Same environment everywhere—local, CI, team members

## Target Customers & Personas

### Primary Customers
- **Engineering Teams (10-50 developers)** at growth-stage companies
- **Open Source Maintainers** managing high-volume contributions
- **Individual Developer-Entrepreneurs** building products solo
- **DevOps Engineers** requiring CLI-native workflow automation

### Key Personas
- **Product Owners**: Transform ideas into structured requirements quickly
- **Engineering Team Leads**: Coordinate work with standardized practices
- **DevOps Engineers**: Scriptable, terminal-based workflow automation
- **OSS Maintainers**: Manage external contributions and community coordination

## Core Architecture: Three-Pillar Design

**Pillar 1: SDLC Automation (Ideation → Backlog)**
- Transform ideas into structured PRFAQs, MRDs, and PRDs
- Break down requirements into prioritized epics, features, and tasks
- Populate GitHub backlogs with properly structured issues
- Maintain backlog health through AI-driven grooming

**Pillar 2: Development Workflow Automation**
- Manage branches, commits, PRs, and code reviews
- Integrate with CI/CD for automated testing and deployment
- AI-driven code quality analysis and architectural compliance
- Smart reviewer assignment and progress tracking

**Pillar 3: Business Intelligence & Reporting**
- Generate automated WBRs, MBRs, and QBRs
- Track velocity, burndown, and productivity metrics
- Executive dashboards with objective tracking
- Automated stakeholder communication

## Key Features

- **🐳 Zero-Dependency Container**: Only Docker required—everything pre-installed
- **🖥️ Dual Interface**: TUI (interactive) and CLI (scriptable) via OpenCode
- **🧠 Persistent Memory**: Thread-based sessions across restarts
- **🤖 200+ AI Models**: Single OpenRouter API key
- **🔗 Pre-integrated MCP Servers**: GitHub, Memory, Context7, Tavily, Playwright, AWS Docs
- **🔓 Open Source**: Apache 2.0 license
- **🔌 Extensible**: Custom agents, commands, skills, plugins
- **🔒 Security-First**: Credentials injected at runtime, never baked in

## CLI Commands

### Container Lifecycle
```bash
kdo install              # Pull/install container image
kdo start                # Start container (interactive)
kdo start --dev          # Start with hot-reload mounts
kdo start --detach       # Start in background
kdo attach               # Attach to running container
kdo status               # Container status and health
kdo logs -f              # Follow container logs
kdo exec <cmd>           # Execute command in container
kdo stop                 # Stop container
kdo clean                # Clean up containers/images
```

### Configuration
```bash
kdo config init          # Initialize config file
kdo config set KEY VAL   # Set configuration value
kdo config list          # List current configuration
kdo version              # Show version information
```

### Inside Container (OpenCode TUI)
```
/sdlc/prfaq "idea"       # Generate PRFAQ from idea
/sdlc/backlog            # Create GitHub issues
/dev/design "feature"    # Generate technical design
/dev/implement 1         # Implement task from list
/reports/wbr             # Generate weekly business review
```

## Competitive Differentiation

| Feature | KodeOps | GitHub Copilot | Cursor | Linear |
|---------|---------|----------------|--------|--------|
| **Scope** | Full SDLC | Code generation | Code editing | Issue tracking |
| **Interface** | TUI + CLI | IDE/Web | IDE | Web |
| **Memory** | Persistent | Per-session | Per-session | None |
| **AI Models** | 200+ via OpenRouter | OpenAI only | Anthropic only | None |
| **MCP Servers** | 10+ pre-integrated | None | Limited | None |
| **Deployment** | Zero-dep Docker | IDE plugin | Desktop app | SaaS |

## Success Metrics

### Customer Success
- **Planning Time Reduction**: 95% (3 weeks → 30 minutes)
- **Development Velocity Increase**: 40% through workflow automation
- **User Satisfaction**: 4.5/5 average rating target

### Business Objectives
- **Market Penetration**: 1% of $4B developer tools market within 18 months
- **User Growth**: 10,000 active users by Q2 2026
- **Revenue Target**: $2M ARR with sustainable unit economics

## Roadmap

### Phase 1: SDLC Automation (Q1-Q2 2025)
- Complete ideation-to-backlog automation
- PRFAQ, MRD, PRD generation
- GitHub backlog population

### Phase 2: Development Workflow (Q3-Q4 2025)
- Branch and issue management
- AI-assisted code generation and review
- Release management

### Phase 3: Business Intelligence (Q1-Q2 2026)
- Automated business reporting
- Real-time dashboards
- Predictive insights
