---
description: Break down a feature into implementation tasks
agent: software-architect
subtask: true
---

# Task Breakdown

Break down the implementation of **$ARGUMENTS** into discrete, actionable tasks.

## CRITICAL: This command creates ONLY tasks.md

**DO NOT:**
- Write any code files (.go, .py, .js, .ts, etc.)
- Create implementation files
- Create test files
- Create Dockerfiles, Makefiles, or configuration files
- Modify any existing source code

**DO:**
- Create `specs/<feature-name>/tasks.md` ONLY

If you find yourself about to write code, STOP. Run `/dev/implement` for implementation.

---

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

Use the normalized name for `$1` in all file paths below.

## Pre-conditions (BLOCKING - Check FIRST)

Before proceeding, verify these conditions IN ORDER. If ANY fail, STOP and report to user.

1. **Requirements specification MUST exist**:
   - Check: `specs/$1/requirements.md` exists
   - If missing: STOP and say "Requirements not found. Run `/dev/spec $1` first."

2. **Design document MUST exist**:
   - Check: `specs/$1/design.md` exists
   - If missing: STOP and say "Design not found. Run `/dev/design $1` first (after `/dev/spec $1`)."

3. **Design MUST be complete**:
   - Check: File contains "## Correctness Properties" section
   - If incomplete: STOP and say "Design appears incomplete. Please review `specs/$1/design.md`"

**DO NOT proceed to Instructions until all pre-conditions pass.**

**Workflow Order (MANDATORY):**
```
/dev/spec <feature>   → Creates requirements.md
/dev/design <feature> → Creates design.md (REQUIRES requirements.md)
/dev/tasks <feature>  → Creates tasks.md (REQUIRES design.md)
```

---

## Instructions

1. **Review existing specifications**:
   - Requirements: `specs/$1/requirements.md`
   - Design: `specs/$1/design.md`

2. **Create implementation tasks** following Kiro format:
   - Use checkbox-style task tracking: `- [ ]` pending, `- [x]` done, `- [-]` partial, `- [!]` failed
   - Organize by architectural layer (infrastructure → domain → application → interface)
   - Include requirement references for EVERY task
   - Include property test tasks that reference correctness properties

3. **For each task, include**:
   - Task number (hierarchical: 1, 1.1, 1.2, etc.)
   - Brief description with bullet points
   - Requirement references: `_Requirements: X.Y, X.Z_`
   - For property tests: `**Property N: <Name>**` and `**Validates: Requirements X.Y**`

4. **Include checkpoints**:
   - Add checkpoint tasks every 3-5 major tasks
   - Checkpoints verify tests pass and ask user for questions

5. **Output the task list** to `specs/$1/tasks.md`

6. **Summarize** the implementation roadmap when complete

7. **State the next step**: Tell the user to run `/dev/implement-all $1` to implement all tasks, or `/dev/implement <task-id> $1` for individual tasks

## Next Step (MUST include in summary)

After creating the tasks, tell the user:

```
Next step: Run `/dev/implement-all <feature-name>` to implement all tasks.
Or run `/dev/implement <task-id> <feature-name>` to implement individual tasks.
```

## Output Format

Use the task-breakdown skill for the document structure.

The document MUST include:
- Overview section
- Hierarchical tasks with checkbox markers
- Requirement traceability on every task
- Property test tasks referencing design properties
- Checkpoint tasks for validation
- Timeline estimate

## File Location

```
specs/<normalized-feature-name>/
├── requirements.md    <-- Must exist
├── design.md          <-- Must exist  
└── tasks.md           <-- Create this file ONLY
```

**Remember**: Feature name MUST be lowercase with dashes (e.g., `user-authentication`, not `User Authentication`).

## Task Format Example

```markdown
- [ ] 4. Repository Implementation
  - Implement data access layer with GORM
  - _Requirements: 1.1-1.6, 14.1-14.5_

- [ ] 4.1 Define BudgetOwnerRepository interface
  - Create interface in pkg/domain/repository/
  - Define CRUD methods
  - _Requirements: 1.1-1.6_

- [ ] 4.12 Write property test for cost center code uniqueness
  - **Property 2: Cost Center Code Uniqueness**
  - **Validates: Requirements 11.2, 11.3**

- [ ] 8. Checkpoint - Verify Core Implementation
  - Run all unit tests
  - Run all property tests
  - Fix any failing tests
  - Ask the user if questions arise
```

## Reference Examples

Study `.kiro/specs/budget-owner-implementation/tasks.md` for the expected format with 100+ tasks organized by layer.
