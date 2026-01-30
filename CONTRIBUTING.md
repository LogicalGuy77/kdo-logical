# Contributing to KodeOps

Thank you for your interest in contributing! This guide covers the essentials.

## Code of Conduct

This project follows the [CNCF Code of Conduct](./CODE_OF_CONDUCT.md). Report unacceptable behavior to davidlapsleyio@gmail.com.

## Quick Start

```bash
# Clone and setup
git clone https://github.com/actualyze-ai/kdo.git
cd kdo
go install github.com/actualyze-ai/mage@latest
mage setup
mage build:binary

# Set required environment variables
export OPENROUTER_API_KEY="sk-or-v1-xxxxx"

# Verify setup
mage ci
```

See [Development Guide](./docs/development/DEVELOPMENT.md) for complete setup.

## How to Contribute

### Reporting Bugs

Check [existing issues](https://github.com/actualyze-ai/kdo/issues) first. Use the [Bug Report template](https://github.com/actualyze-ai/kdo/issues/new?template=bug_report.yml) and include:
- Environment (Go version, Docker version, OS)
- Steps to reproduce
- Expected vs actual behavior
- Relevant logs

### Suggesting Features

Use the [Feature Request template](https://github.com/actualyze-ai/kdo/issues/new?template=feature_request.yml) and describe:
- Problem being solved
- Proposed solution
- Alternatives considered

### Submitting Changes

```bash
# 1. Fork and clone
git clone https://github.com/YOUR-USERNAME/kdo.git
cd kdo
git remote add upstream https://github.com/actualyze-ai/kdo.git

# 2. Create branch
git checkout -b feat/your-feature-name

# 3. Make changes and test
mage ci

# 4. Commit with conventional commits
git commit -m "feat(scope): description"

# 5. Push and create PR
git push origin feat/your-feature-name
gh pr create --fill
```

**Branch naming:**
- `feat/` - New features
- `fix/` - Bug fixes
- `docs/` - Documentation
- `refactor/` - Code refactoring
- `test/` - Test additions
- `chore/` - Maintenance

**Commit format:**
```
type(scope): description

Types: feat, fix, docs, style, refactor, test, chore
```

## Development Guidelines

### Code Style

- Follow standard Go conventions
- Run `mage lint:check` before committing
- Write tests for new functionality
- Use YAML frontmatter for markdown components

### Testing

| Type | Command | When |
|------|---------|------|
| Unit | `mage test:unit` | Always |
| Integration | `mage test:integration` | Requires `KDO_INTEGRATION=1` |
| Property | `mage test:property` | For build system |
| All | `mage ci` | Before PR |

### Documentation

- Update docs when changing functionality
- Add examples for new commands/agents
- Keep README.md concise (link to detailed docs)

## Pull Request Checklist

- [ ] Code follows project style
- [ ] Tests pass (`mage ci`)
- [ ] Documentation updated
- [ ] Conventional commit messages
- [ ] Branch up-to-date with `main`

## Component Development

### Adding Agents

```bash
# 1. Create file
vim embedded/defaults/agents/my-agent.md

# 2. Test locally
./bin/kdo start

# 3. Inside TUI
> @my-agent Help with [task]
```

### Adding Commands

```bash
# 1. Create file
vim embedded/defaults/commands/category/my-command.md

# 2. Test locally
./bin/kdo start

# 3. Inside TUI
> /category:my-command "input"
```

### Adding Skills

```bash
# Create skill directory and file
mkdir -p embedded/defaults/skills/my-skill
vim embedded/defaults/skills/my-skill/skill.md
```

## Release Process

For maintainers only. See [Release Guide](./docs/RELEASE.md).

```bash
mage release:check              # Validate config
mage release:dry                # Test locally
mage release:publish v1.2.3     # Tag and trigger release
```

## Getting Help

- [GitHub Discussions](https://github.com/actualyze-ai/kdo/discussions) - Questions
- [GitHub Issues](https://github.com/actualyze-ai/kdo/issues) - Bugs
- [Discord](https://discord.gg/kodeops) - Community chat
- Email: davidlapsleyio@gmail.com

## Issue Templates

Available templates:
- Bug reports
- Feature requests
- Tasks, Epics
- PRFAQ, MRD, PRD
- Personas, Use cases
- Roadmap items

Select appropriate template when [creating issues](https://github.com/actualyze-ai/kdo/issues/new/choose).

## Security

Report vulnerabilities via [GitHub Security Advisories](https://github.com/actualyze-ai/kdo/security/advisories), not public issues.

See [SECURITY.md](.github/SECURITY.md) for details.

## Recognition

Contributors are recognized in release notes and annual highlights.

Thank you for contributing to KodeOps!
