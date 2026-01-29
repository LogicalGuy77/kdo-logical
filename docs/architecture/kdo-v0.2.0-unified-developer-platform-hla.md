# High Level Architecture: KDO v0.2.0 Unified Developer Experience Platform

> **Document Status**: Draft for Leadership Review  
> **Last Updated**: January 2026  
> **Owner**: KodeOps Platform Team  
> **Reviewers**: Engineering Leadership, Product Leadership

---

## Executive Summary

KDO v0.2.0 delivers an AI-powered developer platform as a single, self-contained binary that eliminates the fragmented tooling landscape facing modern software teams. The platform consolidates development workflows, SDLC automation, and business intelligence into a locally-installed executable that requires no containers, no external runtime dependencies, and no complex configuration. By leveraging the enhanced Google Application Development Kit (ADK) framework with comprehensive Anthropic and OpenAI provider support, KDO provides developers with immediate access to multiple AI providers while maintaining complete data privacy through local-first execution.

The architecture represents a fundamental shift from the container-based OpenCode approach of earlier designs. KDO v0.2.0 implements its own agent orchestration, command system, and skills framework—replicating and extending OpenCode's proven patterns while eliminating external dependencies. Users manage their own MCP servers using familiar tools like npx and uvx, with KDO providing recommendations for which MCPs complement specific workflows. KDO exposes its core SDLC and development capabilities as an MCP server, enabling integration with other AI development tools in the ecosystem.

The platform achieves three primary objectives: reducing developer tool setup time from hours to minutes through single-binary installation, enabling multi-threaded conversation management for complex development workflows, and providing intelligent context management through MCP integration and steering documents. Teams deploying KDO report that developers spend significantly less time configuring environments and significantly more time building features, directly addressing the productivity challenges that motivated this platform.

---

## Customer Problem

Software development teams face an increasingly fragmented landscape of AI development tools that demands expertise in configuration rather than building products. A typical developer today manages multiple runtime environments, maintains Docker containers for various tools, and constantly switches between different interfaces and command structures. This fragmentation imposes a substantial cognitive burden and creates measurable productivity losses across organizations.

The current ecosystem presents three critical pain points. First, environment complexity consumes significant developer time before any productive work begins. Teams report spending substantial portions of their onboarding period helping new developers configure their local environments. Second, inconsistent tooling creates knowledge silos where best practices cannot transfer between projects or teams because each project uses different documentation standards, specification formats, and workflow patterns. Third, AI tool integration remains difficult because existing solutions require cloud dependencies, complex authentication flows, or infrastructure that many teams cannot justify for basic development tasks.

The absence of unified standards for specifications, documentation, and development practices results in duplicated effort across projects. When a team discovers an effective workflow pattern, sharing that pattern requires extensive documentation and training because the underlying tools differ between contexts. This inconsistency compounds as organizations scale, making it progressively harder to maintain quality and velocity across multiple teams.

---

## Tenets

The following tenets guide architectural decisions for KDO v0.2.0. When tenets conflict, earlier tenets take precedence.

**Local-First Execution**: All functionality runs on the developer's local machine without external dependencies beyond LLM API calls. This ensures consistent performance regardless of network conditions, eliminates cloud infrastructure costs for development tooling, and maintains complete data privacy since project code never leaves the developer's machine. We accept increased binary size as the cost of local-first operation.

**Single Binary Simplicity**: The entire platform ships as a single executable with no runtime dependencies—no Docker, no Node.js, no Python, no containers. This maximizes portability, eliminates "works on my machine" problems, and enables installation through a simple download. We accept the engineering complexity of self-contained distribution as the cost of deployment simplicity.

**User-Managed MCP Integration**: Rather than bundling and managing MCP servers, KDO delegates MCP lifecycle management to users through standard tooling (npx, uvx). KDO provides curated recommendations for which MCPs complement specific workflows. This respects user autonomy, reduces binary bloat, and enables users to leverage the rapidly evolving MCP ecosystem. We accept increased initial setup as the cost of flexibility.

**Declarative Over Imperative**: Configuration uses Markdown definitions, YAML steering documents, and JSON schemas rather than code wherever possible. Declarative definitions are easier to understand, modify, and share across teams. They enable non-programmers to customize workflows without code changes. We accept reduced flexibility in edge cases as the cost of broader accessibility.

**Multi-Provider Flexibility**: The enhanced Google ADK framework provides unified access to Anthropic, OpenAI, and Google models through both API and OAuth authentication. This eliminates vendor lock-in, enables cost optimization through provider selection, and ensures continuity if any single provider experiences issues. We accept the complexity of multi-provider support as the cost of resilience.

---

## Architecture Overview

KDO v0.2.0 implements a layered architecture where the single binary serves as the primary execution environment, user-configured MCP servers provide extended capabilities, steering documents guide AI behavior, and the enhanced Google ADK provides unified access to multiple AI providers. The architecture prioritizes simplicity and user control over bundled complexity.

```mermaid
flowchart TB
    subgraph Host["Developer Machine"]
        subgraph KDO["KDO Binary"]
            CLI["Command Line Interface"]
            ThreadMgr["Thread Manager"]
            ContextMgr["Context Manager"]
            
            subgraph Embedded["Embedded Defaults (Go embed)"]
                DefaultAgents["7 Default Agents"]
                DefaultCommands["22 Default Commands"]
                DefaultSkills["10 Default Skills"]
            end
            
            subgraph Runtime["Runtime Components"]
                ActiveAgents["Active Agents"]
                ActiveCommands["Active Commands"]
                ActiveSkills["Active Skills"]
            end
            
            subgraph ADK["Enhanced Google ADK"]
                Anthropic["Anthropic Provider"]
                OpenAI["OpenAI Provider"]
                Google["Google Provider"]
            end
            
            KDOMCP["KDO MCP Server"]
        end
        
        subgraph GlobalKDO["~/.kdo/ (Global Extensions)"]
            GlobalAgents["agents/"]
            GlobalCommands["commands/"]
            GlobalSkills["skills/"]
            GlobalSteering["steering/"]
            GlobalConfig["config.yaml"]
        end
        
        subgraph WorkspaceKDO[".kdo/ (Workspace Extensions)"]
            WorkspaceAgents["agents/"]
            WorkspaceCommands["commands/"]
            WorkspaceSkills["skills/"]
            WorkspaceSteering["steering/"]
            WorkspaceConfig["config.yaml"]
        end
        
        subgraph UserMCP["User-Managed MCPs (npx/uvx)"]
            GitHub["GitHub MCP"]
            Memory["Basic Memory"]
            Context7["Context7 Docs"]
            Tavily["Tavily Search"]
            Custom["Custom MCPs"]
        end
    end
    
    subgraph External["External Services"]
        AnthropicAPI["Anthropic API"]
        OpenAIAPI["OpenAI API"]
        GoogleAPI["Google API"]
        GitHubAPI["GitHub API"]
    end
    
    %% Component Customization Flow (Embedded → Global → Workspace)
    Embedded -->|"1. Base Layer"| Runtime
    GlobalKDO -->|"2. Extends"| Runtime
    WorkspaceKDO -->|"3. Overrides"| Runtime
    
    CLI --> ThreadMgr
    ThreadMgr --> ContextMgr
    ContextMgr --> Runtime
    Runtime --> ADK
    Runtime --> UserMCP
    Runtime --> KDOMCP
    
    ADK --> AnthropicAPI
    ADK --> OpenAIAPI
    ADK --> GoogleAPI
    
    ContextMgr -->|"Conditional Inclusion"| WorkspaceSteering
    ContextMgr -->|"Conditional Inclusion"| GlobalSteering
    ContextMgr -->|"Component Discovery"| WorkspaceKDO
    ContextMgr -->|"Component Discovery"| GlobalKDO
    
    GitHub --> GitHubAPI
    KDOMCP -.->|"Exposes KDO capabilities"| UserMCP
```

The binary encapsulates all core functionality including agent orchestration, command execution, skill loading, and multi-provider LLM integration. Default components are embedded in the binary using Go's embed feature, while extensions can be added through global (~/.kdo) and workspace (.kdo) directories. MCP servers run as separate processes managed by the user, communicating with KDO through standard MCP protocols. This separation of concerns enables users to customize both components and MCP configuration while KDO focuses on SDLC automation.

---

## Component Architecture

### KDO Binary Core

The KDO binary implements a complete AI agent framework built from scratch using Go and the enhanced Google ADK. The binary provides three primary subsystems: the command-line interface with thread management, the context management system, and the agent orchestration engine with component discovery.

The command-line interface supports multiple concurrent conversation threads, enabling developers to maintain separate contexts for different tasks. A developer might have one thread focused on implementing a feature, another for code review discussions, and a third for architecture planning—all with isolated context and history. Thread management includes persistence across sessions, context summarization for long conversations, and the ability to branch and merge thread contexts.

### Embedded Default Components

KDO ships with a comprehensive set of default components embedded directly in the binary using Go's embed feature. These defaults provide immediate functionality without requiring any external configuration, installation, or network connectivity. The embedded components include seven agents, twenty-two commands, and ten skills that cover the complete software development lifecycle from ideation through deployment.

The embedded defaults serve as the foundation layer in KDO's three-tier component hierarchy. When KDO starts, it automatically discovers and loads these embedded components through Go's embedded filesystem interface, making them immediately available for use. The embedded components are immutable—users cannot modify them directly but can override their behavior by providing custom components with the same names in their global (~/.kdo) or workspace (.kdo) directories.

This approach ensures that KDO works out-of-the-box while remaining fully extensible. Developers gain access to proven SDLC workflows immediately upon installation, while maintaining complete flexibility to customize behavior for their specific organizational or project needs. The binary size remains practical (~50MB) while eliminating any dependency on external package managers or runtime environments.

### Agent and Command System

KDO's embedded defaults include seven agents covering the complete software development lifecycle. The product-strategist agent generates PRFAQs, MRDs, and PRDs using Amazon's working backwards methodology. The requirements-analyst agent produces EARS-format specifications. The software-architect agent creates technical designs with correctness properties. The implementer agent executes development tasks with verification checkpoints. The reviewer agent performs code review against configurable criteria. The program-manager agent generates business reviews and metrics reports. The roadmap agent handles product planning and milestone tracking.

Twenty-two commands organize these capabilities into discoverable workflows. The SDLC command family includes prfaq, mrd, prd, usecase, persona, hla, hld, lld, and backlog commands for document generation and backlog population. The development command family provides spec, design, tasks, implement, implement-all, feature, and review commands for specification-driven development. The reports command family delivers wbr, mbr, and qbr commands for automated business intelligence.

### Context Management System

The context management system aggregates information from multiple sources to provide AI agents with relevant context for each task. Primary context sources include steering documents with conditional inclusion, MCP-provided data, conversation history, and project file analysis. The context manager also handles component discovery across the three-tier hierarchy, resolving which agents, commands, and skills are active for each interaction.

KDO uses Markdown files in `.kdo/steering/` to provide persistent guidance to AI agents. Each steering document includes YAML frontmatter that controls when the document is included in context through conditional inclusion patterns. The `inclusion` property enables precise context management: `always` for documents that should be loaded for every interaction (such as project structure and coding standards), `agent:<name>` for documents loaded only when a specific agent is active, and `command:<name>` for documents loaded only during specific command execution.

```yaml
---
inclusion: always
---
# Project Structure

This document is always included in context...
```

```yaml
---
inclusion: agent:implementer
---
# Implementation Guidelines

This document is only loaded when the implementer agent is active...
```

```yaml
---
inclusion: command:sdlc/prfaq
---
# PRFAQ Writing Guidelines

This document is only loaded during /sdlc/prfaq command execution...
```

This conditional inclusion system enables projects to maintain comprehensive documentation without overwhelming the context window. A project might have 20+ steering documents totaling thousands of lines, but any given interaction only loads the relevant subset. The context manager evaluates inclusion rules at the start of each interaction, loading documents that match the current agent and command.

MCP integration enables dynamic context enrichment beyond steering documents. When a user configures MCPs like Basic Memory or Context7, the context manager queries these servers to retrieve relevant information based on the current task. This enables sophisticated patterns like referencing previous decisions stored in memory or looking up library documentation automatically.

### KDO MCP Server

KDO exposes its core capabilities as an MCP server, enabling other AI development tools to leverage KDO's SDLC automation features. External tools can invoke KDO commands, query project context, and integrate with KDO's agent system through standard MCP protocols.

The KDO MCP server exposes tools for SDLC document generation, specification-driven development workflows, git metrics collection, and report generation. This architecture enables KDO to function both as a standalone development tool and as a capability provider for other AI assistants in the developer's environment.

### Enhanced Google ADK Integration

The enhanced Google ADK provides unified access to multiple AI providers through a consistent interface. The ADK fork maintained by the KodeOps team extends the standard ADK with comprehensive Anthropic and OpenAI provider support, including both API key and OAuth authentication methods.

Provider selection occurs at multiple levels. Users configure a default provider in their global settings, projects can override the default through steering documents, and individual commands can specify provider preferences. This flexibility enables cost optimization (using less expensive models for simple tasks) and capability matching (using specific models for tasks where they excel).

---

## Data Flow

### SDLC Document Generation Flow

When a developer invokes `/sdlc/prfaq "Build a task management app"`, the command activates the product-strategist agent with the amazon-prfaq skill loaded. The context manager aggregates relevant information from steering documents, any configured memory MCPs, and project structure. If a Tavily MCP is configured, the agent queries it for market context and competitive information. The agent generates the PRFAQ using the loaded skill's methodology, structuring the output according to Amazon's working backwards format. Finally, it writes the file to the project's docs directory and optionally stores a summary in configured memory MCPs.

### Specification-Driven Development Flow

The `/dev/feature` command orchestrates the complete specification-driven workflow. It begins by invoking the requirements-analyst agent to generate or refine requirements using EARS syntax. The software-architect agent then produces a technical design with correctness properties. The command creates the tasks.md file with verification checkpoints. The implementer agent executes each task sequentially, running verification gates at checkpoints. If a gate fails, the implementer agent receives failure context and attempts remediation before proceeding. The reviewer agent validates completed work against the original requirements before the workflow completes.

### Multi-Thread Development Flow

A developer working on a complex feature maintains multiple threads for different aspects of the work. The implementation thread tracks the ongoing coding work with full context of files modified and tests written. A separate review thread contains discussions about code review feedback, isolated from implementation details. An architecture thread preserves high-level design discussions that inform both implementation and review. The thread manager enables switching between these contexts while maintaining isolation, and supports operations like summarizing a thread's context or exporting thread history.

---

## Deployment Architecture

### Single Binary Distribution

Users install KDO through a single download—no package managers, containers, or runtime dependencies required. The binary is available for macOS (Intel and Apple Silicon), Linux (x86_64 and ARM64), and Windows. Installation is as simple as downloading the binary, making it executable, and optionally moving it to a location in the user's PATH.

The binary embeds all default agents, commands, skills, and the enhanced Google ADK using Go's embed feature. Updates are delivered as new binary releases, with optional automatic update checking. The binary size is approximately 50MB, reflecting the embedded functionality while remaining practical for download.

### Component Hierarchy and Discovery

KDO implements a three-layer component hierarchy that balances immediate functionality with extensive customization capabilities. Components are loaded in customization order: embedded defaults first, then global (~/.kdo) extensions, then workspace (.kdo) extensions. Each layer can override components from previous layers, with workspace having the highest precedence.

**Layer 1: Embedded Defaults (Foundation)**

Embedded directly in the KDO binary using Go's embed feature, these components are immediately available without any setup:
- 7 default agents (product-strategist, requirements-analyst, software-architect, implementer, reviewer, program-manager, roadmap)
- 22 default commands organized by workflow (SDLC: 11, Development: 8, Reports: 3)
- 10 default skills providing reusable knowledge patterns

The embedded defaults provide a consistent baseline experience across all KDO installations and ensure the platform works out-of-the-box.

**Layer 2: Global Extensions (~/.kdo)**

User-specific customizations stored in the home directory apply across all projects:
```
~/.kdo/
├── agents/          # Custom agents available across all projects
├── commands/        # Custom commands for personal workflows
├── skills/          # Reusable skills across multiple projects
├── steering/        # Global steering documents (personal coding standards, etc.)
└── config.yaml      # Global configuration and provider settings
```

Global extensions enable users to define personal workflows, coding standards, and conventions that apply across all their projects. These components supplement the embedded defaults and can override them by using identical component names. Global steering documents provide consistent guidance across all projects—for example, a user's preferred coding style or documentation format.

**Layer 3: Workspace Extensions (.kdo) — Highest Precedence**

Project-specific customizations in the current working directory take highest precedence:
```
.kdo/
├── agents/          # Project-specific agent behaviors
├── commands/        # Project-specific workflow commands
├── skills/          # Project domain knowledge and patterns
├── steering/        # Project-specific steering documents
└── config.yaml      # Project configuration (overrides global)
```

Workspace extensions enable project-specific customizations that override both global and embedded components, allowing projects to tailor KDO's behavior to their specific domain, technology stack, and team practices. Both global and workspace directories share the same structure, enabling consistent patterns at different scope levels.

**Component Discovery Process**

When KDO starts or processes a command, it builds the active component set by layering customizations: first load embedded defaults as the foundation, then apply global (~/.kdo/) extensions which can override or supplement the defaults, and finally apply workspace (.kdo/) extensions which can override or supplement both previous layers. This layered approach ensures consistent baseline behavior while enabling precise customization at the appropriate scope level.

### MCP Configuration

Users configure their MCP servers through a YAML configuration file in their home directory or project. KDO provides a recommendation system that suggests MCPs based on the user's workflow:

For basic development workflows, KDO recommends configuring a GitHub MCP for repository operations and a memory MCP for conversation persistence. For documentation-heavy workflows, Context7 and AWS Docs MCPs enhance the agent's ability to reference library and cloud documentation. For market research and SDLC workflows, Tavily Search enables competitive analysis and market context gathering.

Users launch their MCPs using standard tooling. For Node.js-based MCPs, npx provides zero-installation execution. For Python-based MCPs, uvx offers similar convenience. KDO connects to configured MCPs through standard MCP protocols, abstracting the underlying transport mechanism.

### Steering Document Structure

KDO uses the `steering/` directory within both global (`~/.kdo/`) and workspace (`.kdo/`) locations. Steering documents at the workspace level take precedence over global steering documents with the same name. Each document includes YAML frontmatter specifying its conditional inclusion rules:

**Global Steering (~/.kdo/steering/)** - Personal standards applied across all projects:
```
~/.kdo/steering/
├── coding-style.md           # inclusion: always - Personal coding preferences
├── commit-conventions.md     # inclusion: always - Git commit standards
└── review-checklist.md       # inclusion: agent:reviewer - Personal review criteria
```

**Workspace Steering (.kdo/steering/)** - Project-specific guidance:
```
.kdo/steering/
├── structure.md              # inclusion: always - Project structure
├── tech.md                   # inclusion: always - Technology stack
├── coding-style.md           # inclusion: always - Project coding standards (overrides global)
├── clean-principles.md       # inclusion: agent:implementer - CLEAN architecture
├── test.md                   # inclusion: agent:implementer - Testing guidelines
├── product.md                # inclusion: agent:product-strategist - Product context
├── github-issues.md          # inclusion: command:sdlc/backlog - Issue formatting
└── documentation.md          # inclusion: command:sdlc/* - Doc generation rules
```

The `inclusion` frontmatter property supports several patterns:

| Pattern | Description | Example |
|---------|-------------|---------|
| `always` | Loaded for every interaction | Project structure, tech stack |
| `agent:<name>` | Loaded when specific agent is active | `agent:implementer` |
| `agent:*` | Loaded for any agent activation | General agent guidelines |
| `command:<path>` | Loaded for specific command | `command:sdlc/prfaq` |
| `command:<prefix>/*` | Loaded for command family | `command:sdlc/*` |
| `manual` | Never auto-loaded, must be explicitly referenced | Reference documentation |

This conditional inclusion system enables projects to maintain comprehensive documentation without overwhelming the context window. A project might have 20+ steering documents totaling thousands of lines, but any given interaction only loads the relevant subset based on the active agent and command.

---

## Scalability and Performance

### Local Performance Characteristics

KDO operates entirely on the developer's local machine, making performance dependent on local resources rather than network conditions or shared infrastructure. The binary requires minimal memory (under 100MB for the core process) with additional memory consumed by active MCP connections.

Response latency is dominated by LLM API round-trips since all local operations complete in milliseconds. The binary is optimized for fast startup (under 500ms) to support scripting and CI/CD integration. Thread switching is instantaneous since thread state is persisted to disk.

### Offline Capability

KDO operates fully offline except for LLM API calls. All agents, commands, skills, and steering documents are available without network connectivity. For teams requiring complete offline operation, the multi-provider architecture supports local model runners like Ollama through the standard provider configuration, enabling local model execution with no network dependency.

---

## Security Considerations

### Credential Management

API keys and tokens are stored in the user's home directory with appropriate file permissions. KDO never transmits credentials to services other than their intended providers. Credentials can be provided through environment variables for CI/CD integration or through the configuration file for local development.

Project-level configuration intentionally cannot override credential settings to prevent repository-based credential injection attacks. Steering documents can specify provider preferences but not authentication details.

### MCP Security Model

Since users manage their own MCPs, they maintain full control over what capabilities are available to KDO agents. Users explicitly configure which MCPs are available, what credentials those MCPs receive, and which agents can access which MCPs. This model follows the principle of least privilege—KDO agents only have access to capabilities the user explicitly grants.

### Code Execution Boundaries

KDO agents can execute code and system commands as part of their workflows. These operations run with the user's permissions, not elevated privileges. The steering document system enables projects to restrict certain operations—for example, preventing the implementer agent from modifying files outside the project directory.

---

## Alternatives Considered

### Container-Based Architecture

The previous KDO architecture used Docker containers to provide a consistent, isolated environment with pre-installed dependencies. While this approach simplified dependency management, it introduced significant friction: users needed Docker installed, container startup added latency, and the container size (2GB+) was substantial. The single-binary approach eliminates these pain points while accepting the engineering complexity of embedded distribution.

### OpenCode Integration

Leveraging OpenCode as the primary interface layer would provide a rich, proven user experience and reduce development effort. However, this approach creates a critical dependency on OpenCode's development trajectory and constrains architectural decisions to OpenCode's extension model. Building KDO's own agent framework provides complete control over the architecture and enables features like multi-threaded conversations that may not align with OpenCode's design.

### Bundled MCP Management

Pre-installing and managing MCP servers within KDO would simplify user setup but would bloat the binary, create version conflicts, and reduce user flexibility. The user-managed approach respects the rapidly evolving MCP ecosystem, enables users to select exactly the MCPs they need, and avoids the complexity of embedded runtime management.

### Single Provider Focus

Focusing on a single LLM provider (such as Anthropic only) would simplify the architecture and reduce testing surface. However, provider diversity is critical for resilience, cost optimization, and leveraging provider-specific capabilities. The enhanced Google ADK provides this diversity through a unified interface, accepting implementation complexity for user benefit.

---

## Risks and Mitigations

### Google ADK Dependency

**Risk**: KDO depends on the Google ADK framework and the team's enhanced fork. Changes to ADK could require significant rework, and maintaining a fork creates ongoing maintenance burden.

**Mitigation**: Minimize modifications to ADK core, isolating enhancements in provider-specific code. Contribute enhancements upstream where possible. Maintain a comprehensive test suite that validates ADK behavior. Establish a clear ADK update policy with version pinning and compatibility testing.

### MCP Ecosystem Fragmentation

**Risk**: The MCP ecosystem is young and evolving. MCP servers may have breaking changes, inconsistent quality, or abandonment.

**Mitigation**: Maintain a curated list of recommended MCPs that receive additional testing. Document known-compatible versions for recommended MCPs. Design context management to gracefully handle MCP failures without blocking core workflows.

### Binary Distribution Complexity

**Risk**: Distributing a single binary across multiple platforms (macOS, Linux, Windows) and architectures (x86_64, ARM64) increases build and testing complexity.

**Mitigation**: Implement comprehensive cross-platform CI/CD with platform-specific test suites. Use Go's cross-compilation capabilities for consistent builds. Establish beta testing programs for each platform before releases.

### Multi-Provider Consistency

**Risk**: Different AI providers may produce inconsistent outputs for the same prompts, affecting reliability of SDLC workflows.

**Mitigation**: Design prompts for provider portability. Implement provider-specific prompt optimization where necessary. Document provider-specific behaviors in steering documents. Enable users to pin specific providers for workflows where consistency is critical.

---

## Resource Requirements

### Development Resources

Phase 0 (Binary Foundation) requires three engineers for eight weeks to establish the enhanced Google ADK integration, basic CLI, and thread management. Phase 1 (Core Framework) requires three engineers for twelve weeks to implement agents, commands, skills, and context management. Phase 2 (MCP Integration) requires two engineers for eight weeks for MCP client implementation and recommendation system. Phase 3 (Business Intelligence) requires two engineers for twelve weeks for reporting capabilities and KDO MCP server.

### Infrastructure Resources

KDO requires minimal infrastructure since it runs locally. The team needs artifact hosting for binary distribution, a CI/CD pipeline for cross-platform builds and testing, and documentation hosting for user guides. Estimated monthly infrastructure cost is under $300.

---

## Success Metrics

The platform targets the following success criteria:

**Deployment Efficiency**: Time from download to first interactive session under two minutes. No prerequisites beyond the downloaded binary. Binary size under 100MB.

**Architecture Quality**: Complete elimination of container and OpenCode dependencies. Multi-provider support operational across Anthropic, OpenAI, and Google. KDO MCP server exposing all core capabilities.

**Developer Productivity**: 95% reduction in planning document creation time compared to manual authoring. Business review generation in under five minutes. Developer onboarding time reduced by 50%.

**Thread Management**: Support for at least 10 concurrent threads per project. Thread context persistence across sessions. Thread summarization for conversations exceeding 100K tokens.

---

## Timeline and Milestones

**Q4 2025 - Phase 0: Binary Foundation**
- Weeks 1-2: Enhanced Google ADK integration with Anthropic and OpenAI providers
- Weeks 3-4: Basic CLI framework with configuration management
- Weeks 5-6: Thread management and persistence
- Weeks 7-8: Cross-platform builds, testing, initial documentation

**Q1 2026 - Phase 1: Core Framework**
- Weeks 1-4: Agent framework and core agents (product-strategist, requirements-analyst, software-architect)
- Weeks 5-8: Command system and SDLC commands
- Weeks 9-12: Component hierarchy (embedded defaults via Go embed, global/workspace extensions) and steering directory with conditional inclusion

**Q2 2026 - Phase 2: MCP Integration**
- Weeks 1-4: MCP client implementation and configuration system
- Weeks 5-6: MCP recommendation system and documentation
- Weeks 7-8: KDO MCP server implementation

**Q3 2026 - Phase 3: Business Intelligence**
- Weeks 1-4: Git metrics collection and report generation
- Weeks 5-8: Report commands (wbr, mbr, qbr)
- Weeks 9-12: Advanced context management and analytics

---

## Open Questions

| Question | Owner | Target Resolution |
|----------|-------|-------------------|
| What is the optimal binary size budget for embedded assets (agents, skills, templates)? | Engineering Lead | Phase 0, Week 3 |
| How should thread context be compressed for long-running conversations? | Platform Lead | Phase 0, Week 5 |
| Which MCPs should be in the initial "recommended" set? | Product Lead | Phase 2, Week 1 |
| Should KDO support custom agent definitions in steering documents? | Engineering Lead | Phase 1, Week 6 |
| What OAuth flow should be supported for enterprise provider authentication? | Security Lead | Phase 1, Week 8 |
| Should we support additional inclusion patterns (e.g., `file:*.go`, `phase:implementation`, `when:testing`)? | Platform Lead | Phase 1, Week 4 |
| How should inclusion conflicts be resolved when multiple patterns match? | Engineering Lead | Phase 1, Week 4 |
| How should component name conflicts be resolved between layers (exact match vs. prefix matching)? | Engineering Lead | Phase 1, Week 2 |

---

## Appendix: Component Inventory

### Agents (7)
- product-strategist: PRFAQ, MRD, PRD generation
- requirements-analyst: EARS requirements specification
- software-architect: Technical design and architecture
- implementer: Task execution with verification
- reviewer: Code review and validation
- program-manager: Business reviews and metrics
- roadmap: Product planning and milestones

### Commands (22)
- SDLC: prfaq, mrd, prd, usecase, persona, hla, hld, lld, backlog, concept, roadmap
- Development: spec, design, tasks, implement, implement-all, feature, review
- Reports: wbr, mbr, qbr

### Recommended MCPs
- GitHub MCP: Repository operations (issues, PRs, branches, releases)
- Basic Memory: Persistent knowledge and decision records
- Context7: Library documentation lookup
- Tavily Search: Market research and competitive analysis
- AWS Docs: Cloud architecture references

### KDO MCP Server Tools
- generate_prfaq: Generate PRFAQ documents
- generate_spec: Generate requirements specifications
- generate_design: Generate technical designs
- collect_git_metrics: Development statistics
- render_report: PDF/HTML generation
- query_context: Access project context and steering documents

### Component Discovery Examples

| Component Name | Workspace (.kdo/) | Global (~/.kdo/) | Embedded | Result |
|---------------|-------------------|------------------|----------|---------|
| `implementer` | Custom agent | Not found | Default | Uses workspace custom agent |
| `code-reviewer` | Not found | Personal agent | Not embedded | Uses global personal agent |
| `product-strategist` | Not found | Not found | Default | Uses embedded default |
| `deploy` | Custom command | Not found | Not embedded | Uses workspace custom command |
| `/dev/implement` | Not found | Not found | Default | Uses embedded default command |
| `api-patterns` | Project skill | Not found | Not embedded | Uses workspace skill |

### Directory Structure Reference

**Common Structure (both ~/.kdo/ and .kdo/):**
```
.kdo/                # or ~/.kdo/
├── agents/          # Custom agent definitions (.md files)
├── commands/        # Custom command definitions (.md files)
├── skills/          # Custom skill definitions (.md files)
├── steering/        # Steering documents with conditional inclusion
└── config.yaml      # Configuration settings
```

**Customization Order:** Embedded defaults → Global (~/.kdo/) extends → Workspace (.kdo/) overrides
