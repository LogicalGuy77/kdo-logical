---
description: Create an Amazon-style 1-page concept definition for a product idea
subtask: true
---

# Create Concept Definition

Create an Amazon-style concept definition document for: **$ARGUMENTS**

## Instructions

1. **Read the authoritative template**: `defaults/templates/prfaq.md` (concept section)

2. **Use the concept skill** for additional guidance and context

3. **Gather concept information**:
   - Target customer
   - Problem being solved
   - Proposed approach
   - Key differentiators

4. **Create all required sections**:
   - Title (customer-focused)
   - Overview (1-2 paragraphs)
   - Customer Problem (2-3 paragraphs)
   - Proposed Solution (2-3 paragraphs)
   - Customer Benefit (1-2 paragraphs)
   - Tenets (3-5 principles)
   - Next Steps

5. **Apply writing standards**:
   - Present tense throughout
   - Narrative form (not bullets except Tenets)
   - Plain, direct language
   - Customer problems first

6. **Save the document** to `docs/concepts/$1-concept.md`

## Template Reference

The authoritative template is at `defaults/templates/prfaq.md`. Follow its exact structure and guidelines.

## Output Location

```
docs/concepts/
└── $1-concept.md    <-- Create this file
```

## Quality Standards

- Total length: 600-800 words (~1 page)
- Customer Problem doesn't mention solution
- Benefits are quantified where possible
- Tenets are actionable and specific
- Next steps are concrete
