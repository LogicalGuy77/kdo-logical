---
description: Implement all pending tasks from a feature's task list
agent: implementer
---

# Implement All Tasks

Implement all pending tasks for: **$ARGUMENTS**

## Feature Name Format

Feature names MUST be lowercase with dashes (kebab-case):
- ✅ `user-authentication`
- ✅ `api-rate-limiting`
- ❌ `User Authentication`

## Instructions

1. **Read the task list** at `specs/$1/tasks.md`
   - If tasks.md doesn't exist, prompt user to run `/dev/tasks $1` first

2. **Read supporting specifications**:
   - Requirements: `specs/$1/requirements.md`
   - Design: `specs/$1/design.md`

3. **Process tasks in order**:
   - Find all tasks marked `- [ ]` (pending)
   - Skip tasks marked `- [x]` (completed), `- [-]` (in progress), `- [!]` (failed)
   - Implement each pending task sequentially
   - Follow dependency order (lower numbered tasks first)

4. **For each task**:
   - Read the task description and requirements references
   - Implement the code changes following the design
   - Run relevant tests (unit, property, integration)
   - Mark task as `- [x]` when complete
   - If task fails, mark as `- [!]` with failure details

5. **Handle checkpoints**:
   - When reaching a checkpoint task, pause and verify:
     - All tests pass
     - No lint errors
     - Requirements are met
   - Ask user if there are questions before continuing

6. **Update tasks.md** after each task completes:
   - Change `- [ ]` to `- [x]` for completed tasks
   - Change `- [ ]` to `- [!]` for failed tasks with details

## Execution Strategy

### Sequential Implementation
Tasks are implemented in numerical order (1.1 → 1.2 → 1.3 → 2.1 → etc.)

### Checkpoint Pauses
At checkpoint tasks, pause for verification before continuing.

### Failure Handling
If a task fails:
1. Mark it with `- [!]`
2. Document the failure reason
3. Ask user whether to:
   - Skip and continue with next task
   - Stop implementation
   - Retry after fixing

## Progress Tracking

Report progress after each major task category:
```
✅ 1. Database Schema (5/5 subtasks)
✅ 2. Domain Entities (4/4 subtasks)
🔄 3. Repository Implementation (2/6 subtasks)
   - [x] 3.1 Define interface
   - [x] 3.2 Implement Create
   - [ ] 3.3 Implement Get
   - [ ] 3.4 Implement Update
   - [ ] 3.5 Implement Delete
   - [ ] 3.6 Implement List
```

## Output

- Updated `specs/$1/tasks.md` with completion status
- Implemented code changes
- Summary of completed vs remaining tasks
