---
description: Create a comprehensive product roadmap by synthesizing PRFAQs, use cases, and personas
agent: roadmap
subtask: true
---

# Create Product Roadmap

Create a comprehensive Amazon-style product roadmap for: **$ARGUMENTS**

## Template Reference

The authoritative template is located at `docs/templates/roadmap.md`. This template defines:
- Required document sections and structure
- Roadmap format and milestone tracking
- Customer value alignment requirements

Always read the template first to ensure consistency across all roadmap documents.

## Pre-conditions (BLOCKING)

Before proceeding, verify foundation documents exist:

1. **Check for PRFAQs**: Look in `docs/prfaq/` for product vision documents
2. **Check for Use Cases**: Look in `docs/usecases/` for feature requirements  
3. **Check for Personas**: Look in `docs/personas/` for customer insights

If foundation documents are missing, inform the user:
- "To create a comprehensive roadmap, consider creating [missing documents] first"
- Offer to proceed with available information

## Instructions

1. **Read the authoritative template**: `docs/templates/roadmap.md`
   - This template defines the canonical structure and sections
   - Follow the template exactly for document format

2. **Analyze all foundation documents**:
   - Extract vision and goals from PRFAQs
   - Identify feature requirements from use cases
   - Understand customer priorities from personas

3. **Synthesize into roadmap**:
   - Map use cases to features
   - Prioritize by customer value
   - Group into logical phases

4. **Create quarter-based timeline**:
   - Define milestones with success criteria
   - Identify dependencies between items
   - Assign owners where known

5. **Document risks and resources**:
   - Dependencies on other teams/systems
   - Risk mitigation strategies
   - Resource requirements

6. **Save the document** using format: `docs/program/YYYYQQ-roadmap.md`

## Output Location

```
docs/program/
└── YYYYQQ-roadmap.md    <-- Create this file (e.g., 2024Q2-roadmap.md)
```

## Quality Standards

- Every milestone ties to customer value
- All personas have coverage
- Use cases mapped to deliverables
- Dependencies documented
- Success criteria are measurable
- Risks have mitigation plans
