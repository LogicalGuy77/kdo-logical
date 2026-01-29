---
description: Create a technical design document based on requirements
agent: software-architect
subtask: true
---

# Technical Design Task

Create a technical design document for: **$ARGUMENTS**

## CRITICAL: This command creates ONLY design.md

**DO NOT:**
- Write any code files (.go, .py, .js, .ts, etc.)
- Create implementation files
- Create test files
- Create Dockerfiles, Makefiles, or configuration files
- Modify any existing source code

**DO:**
- Create `specs/<feature-name>/design.md` ONLY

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

Before proceeding, verify these conditions. If ANY fail, STOP and report to user.

1. **Requirements specification MUST exist**:
   - Check: `specs/$1/requirements.md` exists
   - If missing: STOP and say "Requirements not found. Run `/dev/spec $1` first."

2. **Requirements MUST be complete**:
   - Check: File contains "## Requirements" section with numbered items
   - If incomplete: STOP and say "Requirements appear incomplete. Please review `specs/$1/requirements.md`"

**DO NOT proceed to Instructions until all pre-conditions pass.**

---

## Instructions

1. **Review the requirements specification** at `specs/$1/requirements.md`
   - Ensure you understand all acceptance criteria before designing

2. **Analyze the codebase** to understand:
   - Existing architecture and patterns to follow
   - Components that will be affected
   - Integration points with existing code
   - Available utilities and shared code
   - Reference `.kiro/specs/` for design examples

3. **Create the technical design** including:
   - **Overview**: Technical approach and design principles
   - **Architecture**: Layer organization, data flow, key decisions
   - **Components and Interfaces**: With actual code definitions
   - **Data Models**: Complete type definitions
   - **Correctness Properties**: Universal properties that must hold
     - Start with "For any..."
     - Reference specific requirements
     - Minimum 5 properties
   - **Error Handling**: Error types and HTTP status mapping
   - **Testing Strategy**: Unit, property, integration tests
   - **Database Migrations**: SQL if applicable

4. **Output the design document** to `specs/$1/design.md`

5. **Summarize** the key architectural decisions when complete

6. **State the next step**: Tell the user to run `/dev/tasks $1` to break down the design into implementation tasks

## Next Step (MUST include in summary)

After creating the design, tell the user:

```
Next step: Run `/dev/tasks <feature-name>` to break down this design into implementation tasks.
```

Do NOT suggest `/dev/implement` - that comes after `/dev/tasks`.

## Output Format

Use the technical-design skill for the document structure.

The document MUST include:
- Overview with design principles
- Architecture with layer organization
- Correctness Properties section (CRITICAL)
  - Each property starts with "For any..."
  - Each property references requirements
- Testing strategy aligned with properties

## File Location

```
specs/<normalized-feature-name>/
├── requirements.md    <-- Must exist
└── design.md          <-- Create this file ONLY
```

**Remember**: Feature name MUST be lowercase with dashes (e.g., `user-authentication`, not `User Authentication`).

## Correctness Properties Example

```markdown
### Property 1: Creation Round Trip

*For any* valid entity data, creating an entity and then retrieving it 
by ID should return equivalent data with all fields preserved.

**Validates: Requirements 1.1, 1.3**

### Property 2: Uniqueness Constraint

*For any* two entities, their unique_field must be different—attempting 
to create a duplicate should fail with conflict error.

**Validates: Requirements 2.1, 2.2**
```

## Reference Examples

Study `.kiro/specs/budget-owner-implementation/design.md` for the expected format with 20+ correctness properties.
