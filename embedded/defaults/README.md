# OpenCode Defaults

This directory contains OpenCode configuration, custom commands, agents, skills, and templates for KodeOps.

## Directory Structure

```
defaults/
├── README.md                 # This file
├── agent/                    # Custom agent definitions
│   ├── architect.md          # Technical design agent
│   ├── implementer.md        # Code implementation agent
│   ├── program-manager.md    # Business reviews (WBR/MBR/QBR)
│   ├── requirements.md       # Requirements gathering agent
│   ├── reviewer.md           # Implementation review agent
│   └── roadmap.md            # Product roadmap generator
├── command/                  # Slash commands
│   ├── dev/                  # Development workflow commands
│   │   ├── design.md         # /dev/design - Create technical design
│   │   ├── feature.md        # /dev/feature - Full workflow
│   │   ├── implement-all.md  # /dev/implement-all - Implement all tasks
│   │   ├── implement.md      # /dev/implement - Implement single task
│   │   ├── review.md         # /dev/review - Review implementation
│   │   ├── spec.md           # /dev/spec - Generate requirements
│   │   ├── status.md         # /dev/status - Show task completion
│   │   └── tasks.md          # /dev/tasks - Break down into tasks
│   ├── reports/              # Business intelligence commands
│   │   ├── mbr.md            # /reports/mbr - Monthly Business Review
│   │   ├── qbr.md            # /reports/qbr - Quarterly Business Review
│   │   └── wbr.md            # /reports/wbr - Weekly Business Review
│   └── sdlc/                 # SDLC automation commands
│       ├── concept.md        # /sdlc/concept - Concept definition
│       ├── hla.md            # /sdlc/hla - High Level Architecture
│       ├── hld.md            # /sdlc/hld - High Level Design
│       ├── lld.md            # /sdlc/lld - Low Level Design
│       ├── persona.md        # /sdlc/persona - Persona document
│       ├── prfaq.md          # /sdlc/prfaq - PRFAQ document
│       ├── roadmap.md        # /sdlc/roadmap - Product roadmap
│       └── usecase.md        # /sdlc/usecase - Use case document
├── docs/                     # Documentation for agents
│   └── GIT_COMMIT_GUIDELINES.md
├── skill/                    # Reusable skills
│   ├── concept/              # Concept definition format
│   ├── hla/                  # High Level Architecture format
│   ├── hld/                  # High Level Design format
│   ├── lld/                  # Low Level Design format
│   ├── persona/              # Persona document format
│   ├── prfaq/                # PRFAQ document format
│   ├── requirements-gathering/  # EARS requirements format
│   ├── task-breakdown/       # Checkbox task tracking format
│   ├── technical-design/     # Correctness properties format
│   └── use-case/             # Use case document format
└── templates/                # Document templates
    ├── epic.md
    ├── feature.md
    ├── mrd.md
    ├── persona.md
    ├── prd.md
    ├── prfaq.md
    ├── roadmap.md
    └── usecase.md
```

## Quick Reference

### Development Workflow Commands

| Command | Description | Agent |
|---------|-------------|-------|
| `/dev/spec <feature>` | Generate requirements specification | requirements |
| `/dev/design <feature>` | Create technical design with correctness properties | architect |
| `/dev/tasks <feature>` | Break down into implementation tasks | architect |
| `/dev/implement <id> <feature>` | Implement a single task | implementer |
| `/dev/implement-all <feature>` | Implement ALL pending tasks | implementer |
| `/dev/review <feature>` | Review implementation against specs | reviewer |
| `/dev/feature <feature>` | Run full workflow (guided) | architect |
| `/dev/status <feature>` | Show task completion progress | - |

### SDLC Automation Commands

| Command | Description | Agent |
|---------|-------------|-------|
| `/sdlc/prfaq <product>` | Create PRFAQ (Press Release + FAQ) | - |
| `/sdlc/concept <idea>` | Create 1-page concept definition | - |
| `/sdlc/persona <segment>` | Create comprehensive persona document | - |
| `/sdlc/usecase <feature>` | Create customer-centric use case document | - |
| `/sdlc/hla <system>` | Create High Level Architecture | - |
| `/sdlc/hld <system>` | Create High Level Design | - |
| `/sdlc/lld <component>` | Create Low Level Design | - |
| `/sdlc/roadmap [quarter]` | Create product roadmap | roadmap |

### Business Intelligence Commands

| Command | Description | Agent |
|---------|-------------|-------|
| `/reports/wbr [date-range]` | Create Weekly Business Review | program-manager |
| `/reports/mbr [month]` | Create Monthly Business Review | program-manager |
| `/reports/qbr [quarter]` | Create Quarterly Business Review | program-manager |

### Agents

| Agent | Purpose |
|-------|---------|
| `architect` | Creates technical designs with correctness properties |
| `implementer` | Implements tasks following specifications |
| `program-manager` | Creates data-driven business reviews (WBR/MBR/QBR) |
| `requirements` | Gathers requirements with EARS acceptance criteria |
| `reviewer` | Reviews implementations against specifications |
| `roadmap` | Creates product roadmaps from PRFAQs/use cases/personas |

### Skills

| Skill | Purpose |
|-------|---------|
| `concept` | Concept definition document format |
| `hla` | High Level Architecture document format |
| `hld` | High Level Design document format |
| `lld` | Low Level Design document format |
| `persona` | Persona document format |
| `prfaq` | PRFAQ document format |
| `requirements-gathering` | EARS requirements format |
| `task-breakdown` | Checkbox task tracking format |
| `technical-design` | Correctness properties format |
| `use-case` | Use case document format |

## Document Templates

Templates are located in `defaults/templates/`. These define the canonical structure for documents.

| Template | Location | Used By |
|----------|----------|---------|
| PRFAQ | `defaults/templates/prfaq.md` | `/sdlc/prfaq`, `prfaq` skill |
| Persona | `defaults/templates/persona.md` | `/sdlc/persona`, `persona` skill |
| Use Case | `defaults/templates/usecase.md` | `/sdlc/usecase`, `use-case` skill |
| Roadmap | `defaults/templates/roadmap.md` | `/sdlc/roadmap` |
| Epic | `defaults/templates/epic.md` | - |
| Feature | `defaults/templates/feature.md` | - |
| MRD | `defaults/templates/mrd.md` | - |
| PRD | `defaults/templates/prd.md` | - |

## Customization

### Adding a New Command

Create a markdown file in `command/<category>/`:

```markdown
---
description: Short description for command listing
agent: implementer  # Which agent handles this (optional)
subtask: true       # Optional: runs as subtask
---

# Command Title

Instructions for the agent...
```

### Adding a New Skill

Create a directory in `skill/` with a `skill.md`:

```
skill/
└── my-skill/
    └── skill.md
```

### Adding a New Agent

Create a markdown file in `agent/`:

```markdown
---
name: my-agent
description: What this agent does
---

# Agent Instructions

Detailed instructions for the agent behavior...
```

Reference in commands with `agent: my-agent`
