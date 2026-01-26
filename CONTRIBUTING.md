# Contributing to KodeOps

Thank you for your interest in contributing to KodeOps! This document provides guidelines and instructions for contributing.

## Code of Conduct

This project follows the [CNCF Code of Conduct](./CODE_OF_CONDUCT.md). By participating, you are expected to uphold this code. Please report unacceptable behavior to [davidlapsleyio@gmail.com](mailto:davidlapsleyio@gmail.com).

## Getting Started

### Prerequisites

| Tool | Version | Purpose |
|------|---------|---------|
| Go | 1.25+ | Build and development |
| Docker | 20.10+ | Container runtime |
| Git | 2.40+ | Version control |
| Mage | Latest | Build system |

### Development Setup

```bash
# Clone the repository
git clone https://github.com/actualyze-ai/kdo.git
cd kdo

# Install Mage (build system)
go install github.com/actualyze-ai/mage@latest

# Install development dependencies
mage setup

# Verify everything works
mage ci
```

### Environment Variables

```bash
# Required for running the application
export OPENROUTER_API_KEY="sk-or-v1-xxxxx"

# Optional: GitHub integration
export GITHUB_TOKEN="ghp_xxxxx"

# Optional: Web search capabilities  
export TAVILY_API_KEY="tvly-xxxxx"
```

## How to Contribute

### Reporting Bugs

Before creating a bug report, please check the [existing issues](https://github.com/actualyze-ai/kdo/issues) to avoid duplicates.

When filing a bug report, include:

1. **Environment**: Go version, Docker version, OS
2. **Steps to reproduce**: Minimal steps to trigger the bug
3. **Expected behavior**: What you expected to happen
4. **Actual behavior**: What actually happened
5. **Logs**: Relevant error messages or logs

Use the [Bug Report template](https://github.com/actualyze-ai/kdo/issues/new?template=bug_report.yml) when creating issues.

### Suggesting Features

Feature requests are welcome! Please use the [Feature Request template](https://github.com/actualyze-ai/kdo/issues/new?template=feature_request.yml) and include:

1. **Problem**: What problem does this solve?
2. **Solution**: Your proposed solution
3. **Alternatives**: Other approaches you've considered
4. **Context**: Any additional context or screenshots

### Submitting Changes

#### 1. Fork and Clone

```bash
# Fork via GitHub UI, then:
git clone https://github.com/YOUR-USERNAME/kdo.git
cd kdo
git remote add upstream https://github.com/actualyze-ai/kdo.git
```

#### 2. Create a Branch

```bash
# Sync with upstream
git fetch upstream
git checkout main
git merge upstream/main

# Create feature branch
git checkout -b feat/your-feature-name
```

Branch naming conventions:
- `feat/` - New features
- `fix/` - Bug fixes
- `docs/` - Documentation changes
- `refactor/` - Code refactoring
- `test/` - Test additions or fixes
- `chore/` - Maintenance tasks

#### 3. Make Changes

**For markdown components** (agents, commands, skills):
```bash
# Start developer mode with hot-reload
mage dev:start

# Edit files in defaults/ - changes apply immediately
```

**For Go code**:
```bash
# Make changes, then build and test
mage build:binary
mage test:unit
mage lint:check
```

#### 4. Test Your Changes

```bash
# Run the full CI pipeline locally
mage ci

# Run specific test types
mage test:unit        # Unit tests
mage test:integration # Integration tests (requires Docker)
mage test:property    # Property-based tests
```

#### 5. Commit Your Changes

We use [Conventional Commits](https://www.conventionalcommits.org/):

```bash
git commit -m "type(scope): description"
```

**Types:**
- `feat` - New feature
- `fix` - Bug fix
- `docs` - Documentation only
- `style` - Formatting, no code change
- `refactor` - Code change that neither fixes a bug nor adds a feature
- `test` - Adding or updating tests
- `chore` - Maintenance tasks

**Examples:**
```bash
git commit -m "feat(agents): add code review agent"
git commit -m "fix(docker): resolve permission issue in entrypoint"
git commit -m "docs(readme): update installation instructions"
git commit -m "test(integration): add container command tests"
```

#### 6. Push and Create PR

```bash
git push origin feat/your-feature-name

# Create PR via GitHub CLI
gh pr create --fill
```

## Development Guidelines

### Project Structure

```
kdo/
├── cmd/kdo/              # CLI entry point
├── internal/mcp/         # MCP protocol implementation
├── magefiles/            # Build system (Mage)
├── defaults/             # OpenCode components
│   ├── agent/            # AI agent definitions (.md)
│   ├── command/          # Slash commands (.md)
│   ├── skill/            # Reusable knowledge modules (.md)
│   └── templates/        # Document templates (.md)
├── docker/               # Container configuration
├── test/                 # Test infrastructure
│   ├── integration/      # Integration tests
│   └── fixtures/         # Test data
└── docs/                 # Documentation
```

### Code Style

#### Go Code

- Follow standard Go conventions (`gofmt`, `go vet`)
- Run `mage lint:check` before committing
- No `//nolint` directives without justification in comments
- Write tests for new functionality

#### Markdown Components

- Use YAML frontmatter for metadata
- Follow existing patterns in `defaults/`
- Include clear descriptions and examples
- Test commands manually before submitting

### Testing

| Test Type | Location | Build Tag | Command |
|-----------|----------|-----------|---------|
| Unit | `test/*.go`, `magefiles/*_test.go` | `mage` | `mage test:unit` |
| Integration | `test/integration/*_test.go` | `integration` | `mage test:integration` |
| Property | `magefiles/*_property_test.go` | `mage,property` | `mage test:property` |

**Writing Tests:**

```go
// Unit test (test/example_test.go)
package test

func TestExample(t *testing.T) {
    // Test implementation
}

// Integration test (test/integration/example_test.go)
//go:build integration

package integration

func TestIntegration(t *testing.T) {
    // Integration test implementation
}
```

### Documentation

- Update relevant docs when changing functionality
- Add comments for complex logic
- Include examples in command/agent definitions
- Keep README.md and AGENTS.md in sync

## Pull Request Process

### Before Submitting

- [ ] Code follows project style guidelines
- [ ] Tests pass locally (`mage ci`)
- [ ] Documentation updated if needed
- [ ] Commit messages follow conventional commits
- [ ] Branch is up-to-date with `main`

### PR Review

1. **Automated checks** must pass (CI, linting)
2. **Code review** by at least one maintainer
3. **Discussion** of any feedback or requested changes
4. **Approval** and merge by maintainer

### After Merge

- Delete your feature branch
- Sync your fork with upstream

## Component-Specific Guidelines

### Adding Agents

1. Create file in `defaults/agent/your-agent.md`
2. Include YAML frontmatter with required fields
3. Define clear capabilities and limitations
4. Set appropriate permissions
5. Test with `mage dev:start`

### Adding Commands

1. Create file in `defaults/command/category/command.md`
2. Define command behavior and arguments
3. Specify which agent handles the command
4. Add usage examples
5. Test manually in dev mode

### Adding Skills

1. Create directory in `defaults/skill/your-skill/`
2. Create `skill.md` file with the knowledge or process
3. Reference from relevant agents/commands
4. Keep skills focused and reusable

## Release Process

### For Maintainers

Releases are fully automated via GitHub Actions. See the [Release Guide](./docs/RELEASE.md) for complete documentation.

**Quick Release:**

```bash
# Validate configuration
mage release:check

# Test locally (no publish)
mage release:dry

# Create and push tag (triggers automated release)
mage release:publish v1.2.3
```

**What Happens Automatically:**

1. **CI Pipeline** - Runs lint and tests
2. **Binary Building** - GoReleaser builds for 5 platforms (Linux, macOS, Windows on amd64/arm64)
3. **Container Building** - Docker Buildx creates multi-arch images (linux/amd64, linux/arm64)
4. **Publishing** - Binaries to GitHub Releases, containers to GHCR
5. **Changelog** - Auto-generated from conventional commits

**Version Numbering:**

Follow [Semantic Versioning](https://semver.org/):
- **MAJOR** (1.0.0 → 2.0.0): Breaking changes
- **MINOR** (1.0.0 → 1.1.0): New features (backward compatible)
- **PATCH** (1.0.0 → 1.0.1): Bug fixes (backward compatible)

Pre-release versions:
- **Alpha**: `v1.0.0-alpha.1` - Early testing
- **Beta**: `v1.0.0-beta.1` - Feature complete
- **RC**: `v1.0.0-rc.1` - Release candidate

**For detailed instructions, troubleshooting, and recovery procedures, see [docs/RELEASE.md](./docs/RELEASE.md).**

## Getting Help

- **Questions**: Open a [Discussion](https://github.com/actualyze-ai/kdo/discussions)
- **Bugs**: File an [Issue](https://github.com/actualyze-ai/kdo/issues)
- **Chat**: Join our [Discord](https://discord.gg/kodeops)
- **Email**: [davidlapsleyio@gmail.com](mailto:davidlapsleyio@gmail.com)

## GitHub Configuration

### Issue Templates

We provide structured templates for different types of issues:

| Template | Purpose |
|----------|---------|
| `bug.yml` | Bug reports with reproduction steps |
| `feature_request.yml` | New feature proposals |
| `task.yml` | Implementation tasks |
| `epic.yml` | Large initiatives spanning multiple features |
| `prfaq.yml` | Press Release / FAQ documents |
| `mrd.yml` | Market Requirements Documents |
| `prd.yml` | Product Requirements Documents |
| `persona.yml` | User persona definitions |
| `use_case.yml` | Use case specifications |
| `roadmap.yml` | Roadmap items |

Select the appropriate template when [creating a new issue](https://github.com/actualyze-ai/kdo/issues/new/choose).

### Labels

We use labels to categorize issues and PRs:

| Label | Description |
|-------|-------------|
| `bug` | Something isn't working |
| `enhancement` | New feature or request |
| `documentation` | Documentation improvements |
| `good first issue` | Good for newcomers |
| `help wanted` | Extra attention needed |
| `container` | Container-related issues |
| `distribution` | Release and distribution |
| `security` | Security-related issues |

### Branch Protection

The `main` branch has protection rules:

- Require pull request reviews before merging
- Require status checks to pass (CI)
- No direct pushes to `main`

### CI/CD Workflows

| Workflow | Trigger | Purpose |
|----------|---------|---------|
| `ci.yml` | Push/PR to `main` | Lint, test, build validation |
| `release.yml` | Tag push (`v*.*.*`) | Build and publish releases |

See [.github/workflows/README.md](.github/workflows/README.md) for detailed workflow documentation.

### Security

See [SECURITY.md](.github/SECURITY.md) for:
- How to report vulnerabilities
- Supported versions
- Security best practices

**Do NOT create public issues for security vulnerabilities.** Use [GitHub Security Advisories](https://github.com/actualyze-ai/kdo/security/advisories) instead.

## Recognition

Contributors are recognized in:
- Release notes
- Contributors list
- Annual community highlights

Thank you for contributing to KodeOps!
