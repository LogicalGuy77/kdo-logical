# OpenCode Development Setup for kdo

This guide explains how to configure OpenCode to use kdo's templates for developing kdo itself.

## Quick Setup

```bash
# Navigate to kdo repository
cd /path/to/kdo

# Set OpenCode configuration directory
export OPENCODE_CONFIG_DIR="$(pwd)/defaults"

# Verify
echo $OPENCODE_CONFIG_DIR
# Should output: /path/to/kdo/defaults
```

## What is OPENCODE_CONFIG_DIR?

`OPENCODE_CONFIG_DIR` is an environment variable that tells OpenCode where to find its configuration and templates. By pointing it to kdo's `defaults/` directory, you can use kdo's agents, commands, and skills for development.

## What Gets Loaded

When `OPENCODE_CONFIG_DIR` points to `defaults/`:

| Component | Location | Available As |
|-----------|----------|--------------|
| **Agents** | `defaults/agent/*.md` | `@implementer`, `@reviewer`, `@software-architect` |
| **Commands** | `defaults/command/**/*.md` | `/dev/implement`, `/dev/review`, `/sdlc/design` |
| **Skills** | `defaults/skill/*/skill.md` | Referenced by agents and commands |
| **Templates** | `defaults/templates/*.md` | Used for document generation |
| **Config** | `defaults/opencode.json` | Base OpenCode configuration |

## Steering Instructions Integration

The `defaults/opencode.json` configuration includes a critical link to project-specific context:

```json
{
  "instructions": [".kiro/steering/*.md"]
}
```

This line tells OpenCode to automatically load all markdown files from `.kiro/steering/` as additional instructions for the AI. These steering files provide:

- **Project-specific guidelines** - Coding standards, architecture patterns, conventions
- **Technology stack context** - Framework usage, library preferences, build system details
- **Domain knowledge** - Business logic, product requirements, design decisions
- **Workflow guidance** - Development processes, testing strategies, deployment procedures

When you use kdo's OpenCode configuration, the AI automatically has access to both:
1. **Generic templates** from `defaults/` (agents, commands, skills)
2. **Project-specific context** from `.kiro/steering/` (your project's guidelines)

This creates a powerful combination where the AI understands both how to perform tasks (from templates) and the specific requirements of your project (from steering files).

### Example Steering Files

Common steering files in `.kiro/steering/`:

- `tech.md` - Technology stack and dependencies
- `structure.md` - Project structure and organization
- `coding-style.md` - Code style standards and linting rules
- `architecture.md` - Architectural patterns and decisions
- `testing.md` - Testing strategies and requirements

These files are automatically included in every OpenCode conversation, ensuring consistent AI behavior aligned with your project's needs.

## Available Agents

- `@implementer` - Code implementation
- `@reviewer` - Code review
- `@software-architect` - Architecture and design
- `@product-strategist` - Product vision and strategy
- `@requirements-analyst` - Requirements gathering
- `@program-manager` - Project coordination
- `@roadmap` - Roadmap planning

## Available Commands

### Development Workflow (`/dev/*`)

- `/dev/implement <task-id> <feature>` - Implement a specific task
- `/dev/implement-all <feature>` - Implement all tasks for a feature
- `/dev/review` - Review code changes
- `/dev/design <topic>` - Generate technical design
- `/dev/spec <feature>` - Generate feature specification
- `/dev/feature <name>` - Create new feature
- `/dev/tasks` - List development tasks
- `/dev/status` - Show development status

### SDLC Automation (`/sdlc/*`)

- `/sdlc/prfaq <idea>` - Generate PRFAQ document
- `/sdlc/concept <idea>` - Generate concept document
- `/sdlc/persona <description>` - Generate user persona
- `/sdlc/usecase <description>` - Generate use case
- `/sdlc/hla` - Generate high-level architecture
- `/sdlc/hld` - Generate high-level design
- `/sdlc/lld` - Generate low-level design
- `/sdlc/roadmap` - Generate product roadmap

### Business Intelligence (`/reports/*`)

- `/reports/wbr` - Generate Weekly Business Review
- `/reports/mbr` - Generate Monthly Business Review
- `/reports/qbr` - Generate Quarterly Business Review

## Example Workflows

### Implementing a Feature

```bash
# Set up OpenCode
export OPENCODE_CONFIG_DIR="$(pwd)/defaults"

# Generate feature spec
/dev/spec authentication-system

# Generate technical design
/dev/design "JWT-based authentication"

# List tasks
/dev/tasks

# Implement task 1
/dev/implement 1 authentication-system

# Review changes
/dev/review
```

### Creating Documentation

```bash
# Generate PRFAQ for new feature
/sdlc/prfaq "Add OAuth2 support"

# Create user persona
/sdlc/persona "Backend developer at startup"

# Generate architecture docs
/sdlc/hla
/sdlc/hld
```

### Using Agents Directly

```bash
# Ask implementer to help with code
@implementer Help me implement the authentication middleware

# Ask reviewer for feedback
@reviewer Review the changes in auth.go

# Ask architect for design guidance
@software-architect Design a scalable rate limiting system
```

## Persistent Configuration

Add to your shell profile for automatic setup:

```bash
# ~/.bashrc or ~/.zshrc
export OPENCODE_CONFIG_DIR="/path/to/kdo/defaults"
```

## Troubleshooting

### Templates Not Found

```bash
# Verify OPENCODE_CONFIG_DIR is set
echo $OPENCODE_CONFIG_DIR

# Verify directory exists and has content
ls -la $OPENCODE_CONFIG_DIR
# Should show: agent/, command/, skill/, templates/, opencode.json
```

### Wrong Templates Loading

```bash
# Check for conflicting configuration
grep OPENCODE_CONFIG_DIR ~/.bashrc ~/.zshrc

# Unset and reset
unset OPENCODE_CONFIG_DIR
export OPENCODE_CONFIG_DIR="$(pwd)/defaults"
```

### Changes Not Reflecting

OpenCode may cache templates. Restart your editor or CLI tool.

## Differences: defaults/ vs .opencode/

| Directory | Purpose | Status |
|-----------|---------|--------|
| `defaults/` | Generic templates for kdo users | ✅ Available now |
| `.opencode/` | kdo-specific development templates | 🚧 Planned |

The `defaults/` directory contains generic templates that ship with kdo. Future kdo-specific development workflows will be added to optimize for Go/CLI/Docker development patterns.

## Benefits of Dogfooding

Using kdo to develop kdo provides:

1. **Real-world testing** - Validate workflows work for actual development
2. **Rapid iteration** - Test changes to agents/commands immediately
3. **Better UX** - Experience what users experience
4. **Living documentation** - Examples of how to use kdo
5. **Quality assurance** - Catch issues before users do

## See Also

- [Development Guide](./development/development.md) - Complete development setup
- [Architecture Guide](./development/architecture.md) - Technical architecture
- [Contributing Guide](../CONTRIBUTING.md) - How to contribute
