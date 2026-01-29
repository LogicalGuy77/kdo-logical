---
description: Implement a specific task from the task list
agent: implementer
subtask: true
---

# Implement Task

Implement task **$1** from the feature **$2**.

## Feature Name Format

Feature names MUST be lowercase with dashes (kebab-case):
- ✅ `user-authentication`
- ✅ `api-rate-limiting`
- ❌ `User Authentication`

## Instructions

1. **Load the task specification** from `specs/$2/tasks.md`
   - If tasks.md doesn't exist, prompt user to run `/dev/tasks $2` first

2. **Find the specific task** matching ID "$1" (e.g., "1.1", "3.2", "5")

3. **Review related specs**:
   - Requirements: `specs/$2/requirements.md`
   - Design: `specs/$2/design.md`
   - Note the `_Requirements: X.Y_` references on the task

4. **Implement the task**:
   - Follow the design patterns from the design doc
   - Adhere to the project's coding conventions
   - Write tests as specified in the task
   - For property test tasks, implement the referenced correctness property
   - Handle edge cases documented in requirements

5. **Verify the implementation**:
   - Run unit tests for changed files
   - Run property tests if applicable
   - Check for lint errors

6. **Update the task status** in `specs/$2/tasks.md`:
   - Change `- [ ]` to `- [x]` if successful
   - Change `- [ ]` to `- [!]` if failed, with failure details

7. **Summarize** what was implemented and any follow-up items

## Usage

```
/dev/implement <task-id> <feature-name>
```

Examples:
- `/dev/implement 1.1 user-authentication` - Implement subtask 1.1
- `/dev/implement 3 user-authentication` - Implement major task 3 (all subtasks)
- `/dev/implement 2.5 budget-owner` - Implement specific subtask

## Task Status Updates

After implementation, update tasks.md:

```markdown
# Before
- [ ] 1.1 Create users table migration
  - _Requirements: 1.1_

# After (success)
- [x] 1.1 Create users table migration
  - _Requirements: 1.1_

# After (failure)
- [!] 1.1 Create users table migration
  - _Requirements: 1.1_
  - **Failure**: Migration failed due to existing table
  - **Fix Required**: Drop existing table or rename migration
```
