---
description: Create an Amazon-style High Level Design (HLD) document for engineering design reviews
subtask: true
---

# Create High Level Design Document

Create a comprehensive Amazon-style HLD document for: **$ARGUMENTS**

## Instructions

1. **Use the hld skill** for guidance on structure and content

2. **Understand the system**:
   - What customer problems does it solve?
   - What are the key components?
   - What quality attributes matter most?

4. **Develop tenets** (4-6 principles):
   - Each should guide design decisions
   - Each should resolve a real tradeoff
   - Reference customer value

5. **Create architecture section**:
   - System diagram (Mermaid)
   - Component responsibilities
   - Data flow narrative
   - Scale and performance targets

6. **Document design considerations**:
   - Alternatives evaluated with rationale
   - Failure modes and mitigations
   - Operational concerns

7. **Save the document** to `docs/design/$1-hld.md`

## Skill Reference

Use the `hld` skill for structure and guidelines.

## Output Location

```
docs/design/
└── $1-hld.md    <-- Create this file
```

## Quality Standards

- Total length: 2500-3000 words (~6 pages)
- Customer problems clearly articulated
- 4-6 actionable tenets included
- Architecture diagram present
- Alternatives documented with rationale
- Failure modes addressed
- Next steps are concrete
