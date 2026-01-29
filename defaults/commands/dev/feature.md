---
description: Run the full spec-driven development workflow for a feature
agent: software-architect
---

# Full Feature Workflow

Run the complete spec-driven development workflow for: **$ARGUMENTS**

## Feature Name Normalization (CRITICAL)

**BEFORE creating any files**, normalize the feature name to kebab-case:
- Convert to lowercase
- Replace spaces with dashes
- Replace underscores with dashes
- Remove special characters

Examples:
- "User Authentication" → `user-authentication`
- "Budget_Owner Implementation" → `budget-owner-implementation`
- "API Rate Limiting" → `api-rate-limiting`

Use the normalized name for `$1` in all file paths and commands below.

## CRITICAL: Sequential Execution Required

**Each phase MUST complete before the next begins. NEVER parallelize these steps.**

```
┌─────────────────────┐
│  /dev/spec $1       │ ─── Creates requirements.md
└──────────┬──────────┘
           │ WAIT for completion
           ▼
┌─────────────────────┐
│  /dev/design $1     │ ─── Creates design.md (reads requirements.md)
└──────────┬──────────┘
           │ WAIT for completion
           ▼
┌─────────────────────┐
│  /dev/tasks $1      │ ─── Creates tasks.md (reads design.md)
└──────────┬──────────┘
           │ WAIT for completion
           ▼
┌─────────────────────────┐
│  /dev/implement-all $1  │ ─── Implements all tasks (reads tasks.md)
└──────────┬──────────────┘
           │ WAIT for completion
           ▼
┌─────────────────────┐
│  /dev/review $1     │ ─── Reviews implementation against specs
└─────────────────────┘
```

**Why Sequential?**
- Design decisions depend on requirements analysis
- Task breakdown depends on architectural decisions from design
- Implementation depends on task definitions
- Review validates the complete implementation

---

## Workflow Overview

This workflow follows the Kiro spec-driven development pattern. Each feature gets its own directory:

```
specs/<normalized-feature-name>/
├── requirements.md    # Phase 1: Requirements with EARS criteria
├── design.md          # Phase 2: Technical design with correctness properties
└── tasks.md           # Phase 3: Implementation tasks with traceability
```

**Remember**: Feature name MUST be lowercase with dashes (e.g., `user-authentication`, not `User Authentication`).

## Workflow Steps (SEQUENTIAL - ONE AT A TIME)

### Phase 1: Requirements Specification

First, gather and document requirements using EARS format.

**Run:** `/dev/spec $ARGUMENTS`

This will create `specs/$1/requirements.md` containing:
- Introduction with context
- Glossary of domain terms
- Requirements with EARS acceptance criteria (WHEN/THE/SHALL)

### Phase 2: Technical Design

Once requirements are approved, create the technical design.

**Run:** `/dev/design $ARGUMENTS`

This will create `specs/$1/design.md` containing:
- Architecture overview
- Component interfaces
- Data models
- **Correctness Properties** (minimum 5, each referencing requirements)
- Testing strategy

### Phase 3: Task Breakdown

Break down the design into implementation tasks.

**Run:** `/dev/tasks $ARGUMENTS`

This will create `specs/$1/tasks.md` containing:
- Hierarchical tasks with checkbox tracking
- Requirement references on every task
- Property test tasks
- Checkpoints for validation

### Phase 4: Implementation

Implement all tasks automatically.

**Run:** `/dev/implement-all $ARGUMENTS`

This will:
- Process all pending tasks in order
- Create files and write code
- Run tests after each task
- Update task status in tasks.md
- Pause at checkpoints for verification

Tasks are tracked with:
- `- [ ]` Pending
- `- [x]` Completed
- `- [-]` In Progress
- `- [!]` Failed/Blocked

### Phase 5: Review

Review implementation against specifications.

**Run:** `/dev/review $ARGUMENTS`

The reviewer will check:
- All requirements are satisfied
- Design was followed correctly
- Code quality and patterns
- Test coverage

---

## Reference Examples

See `.kiro/specs/budget-owner-implementation/` for a complete example:
- `requirements.md` - 15 requirements with 50+ acceptance criteria
- `design.md` - 23 correctness properties
- `tasks.md` - 100+ tasks with traceability

## Getting Started

I'll help you begin with Phase 1: Requirements.

Would you like me to:
1. **Start requirements gathering** - Analyze the codebase and create the requirements spec
2. **Review existing specs** - Check if specs already exist for this feature
3. **Explain the workflow** - Get more details about each phase

Please let me know how you'd like to proceed with "$ARGUMENTS".
