# Git Commit Guidelines

This document defines the commit message format for the Strata codebase.

## Format

```
<type>(<scope>): <description>

[optional body]

[optional footer]
```

## Types (required)

| Type | Purpose |
|------|---------|
| `feat` | New feature or capability |
| `fix` | Bug fix |
| `docs` | Documentation changes only |
| `style` | Formatting, missing semicolons, etc. (no code change) |
| `refactor` | Code restructuring without behavior change |
| `test` | Adding or modifying tests |
| `chore` | Maintenance tasks, dependency updates |
| `perf` | Performance improvements |

## Scopes (optional but recommended)

Use the affected package or component:

| Scope | Area |
|-------|------|
| `control` | Control Plane changes |
| `management` | Management Plane changes |
| `data` | Data Plane changes |
| `entities` | Domain entity changes |
| `usecases` | Use case layer changes |
| `adapters` | Adapter layer changes (handlers, repositories) |
| `drivers` | Driver layer changes (config, database, web) |
| `handlers` | HTTP handler changes |
| `api` | OpenAPI spec changes |
| `config` | Configuration changes |
| `test` | Test infrastructure changes |
| `mage` | Build system changes |

## Description Rules

- Use imperative mood: "Add feature" not "Added feature" or "Adds feature"
- Keep first line under 72 characters
- Do not end with a period
- Be specific about WHAT changed and WHY

## Body (for complex changes)

For changes affecting multiple files or with non-obvious reasoning:

- Add blank line after subject
- Explain the motivation for the change
- Explain what was changed at a high level
- Use bullet points for multiple items

## Footer

- Reference issues: `Closes #123` or `Fixes #456`
- Breaking changes: Start with `BREAKING CHANGE:`

## Examples

### Simple Changes

```
feat(control): add budget owner CRUD endpoints
```

```
fix(handlers): handle nil pointer in GetUser
```

```
docs(api): update OpenAPI spec for v2 endpoints
```

```
test(entities): add property tests for BudgetOwner validation
```

```
refactor(management): extract common middleware logic
```

```
chore: update golangci-lint to v2.7.2
```

### Complex Changes

```
feat(data): implement cost attribution chain

- Add API key to user resolution
- Add user to team lookup
- Add team to budget owner mapping
- Increment utilization atomically

This enables the full cost tracking flow from inference
requests through to budget owner reporting.

Closes #234
```

### Breaking Changes

```
feat(api)!: change budget owner ID format to UUID

BREAKING CHANGE: Budget owner IDs are now UUIDs instead of integers.
Existing integrations must update their ID handling.

Migration guide: docs/BUDGET_OWNER_MIGRATION_GUIDE.md
```

## Anti-patterns to Avoid

| Bad | Why |
|-----|-----|
| `WIP` or `work in progress` | Commits should be complete units |
| `misc fixes` or `various changes` | Too vague, no context |
| Mixed unrelated changes | One logical change per commit |
| Missing type prefix | Breaks conventional commit format |
| Past tense (`Added`, `Fixed`) | Use imperative mood |
| Vague descriptions (`update code`, `fix bug`) | Be specific |
| Trailing period | Not needed, wastes characters |

## Pre-commit Validation

The following checks run automatically before each commit:

1. `go-fmt` - Code formatting
2. `go-vet` - Static analysis
3. `golangci-lint` - Linting
4. `go-unit-tests` - Unit tests

Setup: `pre-commit install`

## AI Commit Message Prompt

Use this prompt with AI assistants to generate compliant commit messages:

```
Generate a commit message for the Strata codebase following these rules:

Format: <type>(<scope>): <description>

Types: feat, fix, docs, style, refactor, test, chore, perf
Scopes: control, management, data, entities, usecases, adapters, drivers, handlers, api, config, test, mage

Rules:
- Imperative mood ("Add" not "Added")
- Max 72 chars first line
- No trailing period
- Be specific about what and why

For complex changes, add a body with bullet points explaining the motivation.
For breaking changes, add "BREAKING CHANGE:" in the footer.
```

## IDE Configuration

See [GOLAND_COMMIT_MESSAGE_SETUP.md](../.opencode/docs/GOLAND_COMMIT_MESSAGE_SETUP.md) for GoLand-specific configuration.
