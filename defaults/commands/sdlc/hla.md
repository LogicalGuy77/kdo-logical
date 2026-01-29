---
description: Create an Amazon-style High Level Architecture (HLA) document for leadership review
subtask: true
---

# Create High Level Architecture Document

Create a comprehensive Amazon-style HLA document for: **$ARGUMENTS**

## Instructions

1. **Use the hla skill** for guidance on structure and content

2. **Apply working backwards methodology**:
   - Start with customer problems
   - Define success metrics
   - Work backwards to architecture

4. **Create narrative-driven document**:
   - Full paragraphs, not bullet points
   - Present tense, as if system exists
   - Plain English, define jargon

5. **Develop architecture**:
   - System overview diagram (Mermaid)
   - Component details with rationale
   - Data flow description
   - Scale, availability, security

6. **Address leadership concerns**:
   - Alternatives considered
   - Risks and mitigations
   - Resource requirements
   - Timeline and milestones

7. **Save the document** to `docs/architecture/$1-hla.md`

## Skill Reference

Use the `hla` skill for structure and guidelines.

## Output Location

```
docs/architecture/
└── $1-hla.md    <-- Create this file
```

## Quality Standards

- Total length: 2500-3000 words (~6 pages)
- Narrative style throughout
- Customer value in every section
- 4-6 actionable tenets
- Mermaid diagram included
- Open questions have owners
