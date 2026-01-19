---
description: Create an Amazon-style use case document for a product feature or workflow
subtask: true
---

# Create Use Case Document

Create an Amazon-style use case document for: **$ARGUMENTS**

## Instructions

1. **Read the authoritative template**: `defaults/templates/usecase.md`

2. **Use the use-case skill** for additional guidance and context

3. **Define the use case**:
   - Primary actor (who initiates)
   - Goal (what they want to achieve)
   - Benefit (why it matters)

4. **Create all required sections**:
   - Metadata (YAML)
   - Use case statement (As a / I want / So that)
   - Overview (customer problem narrative)
   - Actors (primary, secondary, external)
   - Preconditions
   - Trigger
   - Main flow (happy path)
   - Alternate flows
   - Exception flows
   - Postconditions
   - Success metrics
   - Assumptions & open questions

5. **Write from customer perspective**:
   - Steps should be observable actions
   - Use active voice
   - Present tense

6. **Save the document** to `docs/usecases/$1.md`

## Template Reference

The authoritative template is at `defaults/templates/usecase.md`. Follow its exact structure and guidelines.

## Output Location

```
docs/usecases/
└── $1.md    <-- Create this file
```

## Quality Standards

- Total length: 500-800 words (~1-2 pages)
- Customer perspective throughout
- EARS format for testable criteria
- Main flow has 4-8 steps
- Alternate and exception flows included
- Success metrics are measurable
