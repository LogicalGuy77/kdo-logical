---
description: Show task completion status for a feature
---

# Feature Status

Display the implementation status and progress for feature **$1**.

## Feature Name Format

Feature names MUST be lowercase with dashes (kebab-case):
- ✅ `user-authentication`
- ✅ `api-rate-limiting`
- ❌ `User Authentication`

## Instructions

1. **Locate the tasks file**:
   - Check `specs/$1/tasks.md` first
   - Fall back to `.kiro/specs/$1/tasks.md` if not found in .opencode
   - If neither exists, report "No tasks found for feature '$1'"

2. **Parse task statuses** from the markdown:
   - `- [x]` = Completed
   - `- [ ]` = Pending
   - `- [-]` = In Progress
   - `- [!]` = Failed/Blocked

3. **Calculate statistics**:
   - Total tasks (count all checkbox items)
   - Completed tasks
   - Pending tasks
   - In progress tasks
   - Failed/blocked tasks
   - Completion percentage

4. **Display summary table**:

```
## Feature: $1

| Status | Count | Percentage |
|--------|-------|------------|
| Completed | X | XX% |
| Pending | X | XX% |
| In Progress | X | XX% |
| Failed/Blocked | X | XX% |
| **Total** | **X** | **100%** |

Progress: [====================----] 80%
```

5. **List next actions** (up to 5 pending tasks):
   - Show the next pending tasks that should be worked on
   - Include their task IDs for easy reference with `/implement`

6. **List blocked items** if any:
   - Show any `[!]` tasks with their failure reasons

## Usage

```
/status <feature-name>
```

Examples:
- `/status user-authentication` - Show status for user-authentication feature
- `/status budget-owner-implementation` - Show status for budget owner feature

## Output Example

```
## Feature: budget-owner-implementation

| Status | Count | Percentage |
|--------|-------|------------|
| Completed | 45 | 75% |
| Pending | 12 | 20% |
| In Progress | 2 | 3% |
| Failed/Blocked | 1 | 2% |
| **Total** | **60** | **100%** |

Progress: [================---------] 75%

### Next Tasks
1. `4.5` - Implement budget threshold alerting
2. `4.6` - Add email notification service
3. `5.1` - Create integration tests for API

### Blocked
- `3.7` - Database migration failed: foreign key constraint error
```
