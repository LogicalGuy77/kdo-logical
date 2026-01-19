---
description: Generate a requirements specification for a new feature
agent: requirements-analyst
subtask: true
---

# Requirements Specification Task

Generate a comprehensive requirements specification for: **$ARGUMENTS**

## CRITICAL: This command creates ONLY requirements.md

**DO NOT:**
- Write any code files (.go, .py, .js, .ts, etc.)
- Create implementation files
- Create test files
- Create Dockerfiles, Makefiles, or configuration files
- Modify any existing source code

**DO:**
- Create `specs/<feature-name>/requirements.md` ONLY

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

## Instructions

1. **Create the feature directory** at `specs/<normalized-feature-name>/`
   - This follows the Kiro spec-driven development structure
   - One directory per feature with requirements.md, design.md, tasks.md

2. **Analyze the existing codebase** (READ-ONLY) to understand:
   - Current architecture and patterns
   - Related existing functionality
   - Technology stack and conventions
   - Reference `.kiro/specs/` for existing specification examples

3. **Gather and document requirements** following EARS format:
   - **Introduction**: 2-4 paragraphs of context
   - **Glossary**: Define ALL domain-specific terms
   - **Requirements**: User stories with EARS acceptance criteria
     - Use: WHEN <trigger>, THE System SHALL <behavior>
     - Use: THE <Component> SHALL <capability>

4. **Output the specification** to `specs/$1/requirements.md`

5. **Summarize** the key requirements when complete

6. **State the next step**: Tell the user to run `/dev/design $1` to create the technical design

## Next Step (MUST include in summary)

After creating the requirements, tell the user:

```
Next step: Run `/dev/design <feature-name>` to create the technical design.
```

Do NOT suggest `/dev/implement` - that comes after `/dev/design` and `/dev/tasks`.

## Output Format

Use the requirements-gathering skill for the document structure.

The document MUST include:
- Introduction (2-4 paragraphs)
- Glossary (define key terms with underscores: `Budget_Owner`)
- Requirements with EARS acceptance criteria
- Each criterion numbered and starting with WHEN/THE/IF/WHILE

## File Location

```
specs/<normalized-feature-name>/
└── requirements.md    <-- Create this file ONLY
```

**Remember**: Feature name MUST be lowercase with dashes (e.g., `user-authentication`, not `User Authentication`).

## Reference Examples

Study `.kiro/specs/budget-owner-implementation/requirements.md` for the expected format.
