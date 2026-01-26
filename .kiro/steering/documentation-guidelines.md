---
inclusion: manual
---

# Documentation Guidelines

## Core Principles

### 1. Minimize Cognitive Load

- **One concept per document** - Don't mix setup, architecture, and API reference
- **Progressive disclosure** - Start simple, link to details
- **Scannable structure** - Use clear headings, bullet points, tables
- **No walls of text** - Break up long paragraphs

### 2. Eliminate Duplication

- **Single source of truth** - Each piece of information lives in ONE place
- **Link, don't repeat** - Reference other docs instead of copying content
- **DRY documentation** - If you're writing the same thing twice, consolidate

### 3. Keep Root Clean

- **Only README.md in root** - All other docs go in `docs/`
- **Essential files only** - LICENSE, pyproject.toml, Makefile, .gitignore
- **No summary files** - No SUMMARY.md, COMPLETION.md, etc.

## Documentation Structure

### Root Directory

```
/
├── README.md           # ONLY doc file in root - overview + quick links
├── LICENSE
├── pyproject.toml
├── Makefile
├── .gitignore
├── .env.example
└── docs/               # ALL other documentation
```

### docs/ Directory

```
docs/
├── README.md           # Index with clear navigation
├── QUICKSTART.md       # 5-min setup (setup + credentials)
├── DEVELOPMENT.md      # Dev environment (includes uv guide)
├── CONTRIBUTING.md     # How to contribute
├── ARCHITECTURE.md     # Design decisions
├── CHANGELOG.md        # Version history
└── MANUAL_TESTING.md   # Optional manual testing
```

**Maximum 6-8 docs total** - If you need more, you're over-documenting

## Document Size Limits

- **README.md**: Max 400 lines (overview + quick start + links)
- **QUICKSTART.md**: Max 200 lines (get running in 5 minutes)
- **DEVELOPMENT.md**: Max 500 lines (comprehensive dev guide)
- **CONTRIBUTING.md**: Max 300 lines (contribution workflow)
- **ARCHITECTURE.md**: Max 400 lines (design decisions)
- **Other docs**: Max 300 lines each

**If a doc exceeds limits**: Split by concern, not by length

## Writing Style

### Be Concise

❌ **Don't**: "In order to get started with the development environment, you will need to follow these steps to install the necessary dependencies and configure your local setup."

✅ **Do**: "Install dependencies: `uv pip install -e ".[dev]"`"

### Use Active Voice

❌ **Don't**: "The virtual environment should be activated before dependencies are installed."

✅ **Do**: "Activate the virtual environment: `source .venv/bin/activate`"

### Show, Don't Tell

❌ **Don't**: "This project uses modern tooling for dependency management which provides significant performance improvements."

✅ **Do**: "Uses `uv` (10-100x faster than pip)"

### Front-Load Information

❌ **Don't**: "After completing the installation process and setting up your environment, you can run the application."

✅ **Do**: "Run: `kando` (after setup)"

## Content Organization

### README.md Structure

```markdown
# Project Name

Brief description (1-2 sentences)

## Features (bullet list, max 8 items)

## Quick Start (3-5 commands to get running)

## Usage (basic examples only)

## Documentation (links to docs/)

## License
```

**No**: Long setup instructions, detailed architecture, contribution guidelines
**Yes**: Links to docs/ for details

### QUICKSTART.md Structure

```markdown
# Quick Start

## Prerequisites (2-3 items)

## Installation (automated + manual)

## First Run (simple mode + optional features)

## Common Commands (table format)

## Troubleshooting (top 3 issues only)
```

### DEVELOPMENT.md Structure

```markdown
# Development Guide

## Environment Setup (uv installation + usage)

## Development Tools (pre-commit, make, etc.)

## Code Quality (formatting, linting, type checking)

## Testing (unit + property-based)

## Troubleshooting (common issues)
```

## Anti-Patterns to Avoid

### ❌ Don't Create These Files

- `GETTING_STARTED.md` (use QUICKSTART.md)
- `UV_GUIDE.md` (include in DEVELOPMENT.md)
- `SETUP.md` (use QUICKSTART.md)
- `TESTING.md` (include in DEVELOPMENT.md)
- `SUMMARY.md` (no meta-docs about docs)
- `COMPLETION_SUMMARY.md` (no task completion docs)
- `PROJECT_OVERVIEW.md` (use README.md + ARCHITECTURE.md)
- `PROJECT_SETUP.md` (no meta-docs)
- `STRUCTURE.md` (include in ARCHITECTURE.md if needed)

### ❌ Don't Duplicate Content

If you find yourself writing:

- "See X for more details" → Good, you're linking
- Copying the same instructions → Bad, consolidate
- Explaining the same concept differently → Bad, pick one place

### ❌ Don't Over-Document

- No need to document every file's purpose
- No need for visual diagrams of simple structures
- No need for "what we created" summaries
- No need for multiple getting-started guides

## When to Create New Documentation

### Ask These Questions:

1. **Does this fit in an existing doc?** (90% of the time: yes)
2. **Is this essential for users/contributors?** (If no: don't document)
3. **Will this be outdated quickly?** (If yes: don't document)
4. **Can I explain this in README with a link?** (If yes: do that)

### Only Create New Docs For:

- New major feature requiring setup (e.g., MANUAL_TESTING.md)
- Completely different audience (e.g., API_REFERENCE.md)
- Legal/compliance requirements (e.g., SECURITY.md)

## Cross-Referencing

### Link Format

```markdown
See [Development Guide](docs/DEVELOPMENT.md) for details.
```

### Link Strategy

- **README → docs/**: Link to detailed docs
- **docs/ → docs/**: Link between related docs
- **Never link back to README**: It's the entry point

### Avoid Deep Linking

❌ **Don't**: "See [Development Guide, Section 3.2.1](docs/DEVELOPMENT.md#section-321)"

✅ **Do**: "See [Development Guide](docs/DEVELOPMENT.md)"

## Maintenance Rules

### When Updating Code

1. Update the ONE doc that covers that topic
2. Update CHANGELOG.md
3. That's it - don't update 5 different docs

### When Adding Features

1. Add to README.md features list (1 line)
2. Add setup to QUICKSTART.md (if needed)
3. Add details to relevant doc (DEVELOPMENT.md, etc.)
4. Update CHANGELOG.md

### Quarterly Review

- Check for duplicate content → consolidate
- Check for outdated content → update or remove
- Check doc sizes → split if too large
- Check for unused docs → delete

## Examples

### Good Documentation Set

```
/
├── README.md (300 lines - overview, features, quick start, links)
└── docs/
    ├── README.md (50 lines - index)
    ├── QUICKSTART.md (150 lines - setup)
    ├── DEVELOPMENT.md (400 lines - dev guide + uv)
    ├── CONTRIBUTING.md (200 lines - contribution workflow)
    ├── ARCHITECTURE.md (300 lines - design decisions)
    └── CHANGELOG.md (version history)
```

**Total: 6 docs, ~1400 lines**

### Bad Documentation Set

```
/
├── README.md (500 lines - too long)
├── GETTING_STARTED.md (duplicate of QUICKSTART)
├── UV_GUIDE.md (should be in DEVELOPMENT)
├── SETUP.md (duplicate of QUICKSTART)
├── SUMMARY.md (meta-doc, unnecessary)
└── docs/
    ├── README.md
    ├── QUICKSTART.md
    ├── DEVELOPMENT.md
    ├── CONTRIBUTING.md
    ├── ARCHITECTURE.md
    ├── PROJECT_OVERVIEW.md (duplicate of README)
    ├── PROJECT_SETUP.md (meta-doc)
    ├── STRUCTURE.md (over-documentation)
    ├── MANUAL_TESTING.md
    └── CHANGELOG.md
```

**Total: 14 docs, ~3000+ lines, lots of duplication**

## Enforcement

### Before Creating a Doc

- [ ] Does this fit in an existing doc?
- [ ] Is this essential information?
- [ ] Have I checked for duplication?
- [ ] Is the target audience clear?
- [ ] Will this stay relevant for 6+ months?

### Before Committing

- [ ] No duplicate content across docs
- [ ] All docs under size limits
- [ ] Only README.md in root
- [ ] Clear cross-references
- [ ] No meta-documentation

## Quick Reference

### ✅ Do This

- Keep README.md concise (overview + links)
- Put all docs in docs/
- Link instead of duplicate
- Use tables and bullets
- Front-load information
- Write in active voice
- Keep docs under size limits

### ❌ Don't Do This

- Create docs in root (except README.md)
- Duplicate content across docs
- Write walls of text
- Create meta-documentation
- Over-explain simple concepts
- Create "summary" or "overview" docs
- Document file structures in detail

## Summary

**Goal**: Developer opens README.md, understands project in 2 minutes, finds what they need in 1 click.

**Measure**: If a developer asks "where do I find X?", your documentation structure failed.

**Rule of thumb**: If you can't explain why a doc exists in one sentence, delete it.
