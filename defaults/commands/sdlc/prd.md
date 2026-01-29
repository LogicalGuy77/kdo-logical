---
description: Create a Product Requirements Document (PRD) from a Market Requirements Document (MRD)
subtask: true
---

# Create Product Requirements Document

Create a comprehensive Product Requirements Document (PRD) from the source MRD: **$ARGUMENTS**

## Instructions

1. **Read the authoritative template**: `defaults/templates/prd.md`

2. **Locate the source MRD document**:
   - If a path is provided in `$ARGUMENTS`, use that MRD
   - If no path is provided, use `docs/product/mrd.md`
   - If the MRD doesn't exist, inform the user and suggest running `/sdlc/mrd` first

3. **Use the requirements-analyst agent** for document generation

4. **Transform market requirements into product requirements**:
   - Extract customer needs and pain points from MRD
   - Define specific product features and capabilities
   - Create detailed use cases with acceptance criteria
   - Establish functional and non-functional requirements
   - Define success metrics and KPIs

5. **Generate the PRD** following the template structure:
   - Executive Summary
   - Product Overview & Vision
   - User Personas & Target Audience
   - Use Cases & User Stories
   - Functional Requirements
   - Non-Functional Requirements
   - User Experience Requirements
   - Technical Requirements & Constraints
   - Success Metrics & KPIs
   - Release Planning & Milestones
   - Dependencies & Assumptions
   - Risks & Mitigation Strategies
   - Appendices

6. **Save the document** to `docs/product/prd.md`

7. **Summarize** the key product requirements when complete

## Template Reference

The authoritative template is at `defaults/templates/prd.md`. Follow its exact structure and guidelines.

## Agent Reference

Use the **requirements-analyst** agent for PRD generation. This agent specializes in requirements analysis and documentation.

## Output Location

```
docs/product/
└── prd.md    <-- Create this file
```

## Quality Standards

- Clear traceability from MRD market requirements to product features
- Detailed use cases with specific acceptance criteria
- Prioritized requirements (Must-Have, Should-Have, Could-Have, Won't-Have)
- Measurable success metrics aligned with business objectives
- Well-defined user personas derived from MRD customer segments
- Comprehensive functional and non-functional requirements
- Realistic release milestones and dependencies
- Risk assessment with mitigation strategies
