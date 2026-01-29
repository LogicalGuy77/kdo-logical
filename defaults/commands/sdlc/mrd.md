---
description: Create a Market Requirements Document (MRD) from a PRFAQ document
subtask: true
---

# Create Market Requirements Document

Create a comprehensive Market Requirements Document (MRD) from the source PRFAQ: **$ARGUMENTS**

## Instructions

1. **Read the authoritative template**: `defaults/templates/mrd.md`

2. **Locate the source PRFAQ document**:
   - If a path is provided in `$ARGUMENTS`, use that PRFAQ
   - If no path is provided, search `docs/prfaq/` for existing PRFAQ documents
   - If multiple PRFAQs exist, ask the user which one to use

3. **Use the requirements-analyst agent** for document generation

4. **Extract key information from the PRFAQ**:
   - Market opportunity and problem statement
   - Target customer segments and their pain points
   - Competitive landscape and differentiation
   - Solution approach and key capabilities
   - Business impact and success metrics

5. **Generate the MRD** following the template structure:
   - Executive Summary
   - Market Problem & Opportunity Analysis
   - Customer Segmentation & Analysis
   - Competitive Landscape Analysis
   - Customer Requirements & Needs Analysis
   - Market Positioning & Value Proposition
   - Go-to-Market Strategy Requirements
   - Success Metrics & Market Validation
   - Market Risks & Mitigation Strategies
   - Market Research & Validation Plan
   - Market Requirements Summary
   - Market Evolution & Future Considerations

6. **Save the document** to `docs/product/mrd.md`

7. **Summarize** the key market requirements when complete

## Template Reference

The authoritative template is at `defaults/templates/mrd.md`. Follow its exact structure and guidelines.

## Agent Reference

Use the **requirements-analyst** agent for MRD generation. This agent specializes in requirements analysis and documentation.

## Output Location

```
docs/product/
└── mrd.md    <-- Create this file
```

## Quality Standards

- Comprehensive market analysis derived from PRFAQ
- Clear customer segmentation with specific characteristics
- Detailed competitive analysis with differentiation opportunities
- Prioritized requirements (Must-Have, Should-Have, Could-Have)
- Measurable success metrics and validation criteria
- Actionable go-to-market strategy requirements
- Risk assessment with mitigation strategies
