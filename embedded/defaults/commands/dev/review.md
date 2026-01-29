---
description: Review an implementation against its specifications
agent: reviewer
subtask: true
---

# Implementation Review

Review the implementation of **$ARGUMENTS** against its specifications.

## CRITICAL: This command is READ-ONLY

**DO NOT:**
- Write any code files
- Modify any existing files
- Create any new files
- Fix issues directly

**DO:**
- Read and analyze the implementation
- Compare against specifications
- Report findings and recommendations

If issues are found, document them in your review. The developer will fix them.

---

## Feature Name Format

Feature names MUST be lowercase with dashes (kebab-case):
- ✅ `user-authentication`
- ✅ `api-rate-limiting`
- ❌ `User Authentication`

## Instructions

1. **Load the specifications**:
   - Requirements: `specs/$1/requirements.md`
   - Design: `specs/$1/design.md`
   - Tasks: `specs/$1/tasks.md`

2. **Review the implementation**:
   - Check that all requirements are satisfied
   - Verify the design was followed
   - Review code quality and patterns
   - Check test coverage

3. **Use git to see changes**:
   - `git diff` to see uncommitted changes
   - `git log` to see recent commits related to this feature

4. **Provide a structured review**:
   - Requirements checklist
   - Issues found
   - Suggestions for improvement
   - Overall verdict

## Usage

```
/review <feature-name>
```

Example: `/review user-authentication`
