---
description: Create an Amazon-style PRFAQ (Press Release + FAQ) document for a product or feature
subtask: true
---

# Create PRFAQ Document

Create a comprehensive Amazon-style PRFAQ document for: **$ARGUMENTS**

## Instructions

1. **Read the authoritative template**: `defaults/templates/prfaq.md`

2. **Use the prfaq skill** for additional guidance and context

3. **Gather information** about the product/feature:
   - Target customer and their problems
   - Proposed solution and key capabilities
   - Differentiation from alternatives
   - Pricing model (if known)
   - Vision for evolution

4. **If information is incomplete**, ask clarifying questions about:
   - Who is the target customer?
   - What specific problem does this solve?
   - How is this different from existing solutions?

5. **Create the PRFAQ** following the template structure:
   - Press Release (1-1.5 pages) - written as if launched
   - FAQ (4.5-5 pages) with 20-25 questions across 6 sections

6. **Save the document** to `docs/prfaq/$1-prfaq.md`

7. **Summarize** the key points when complete

## Template Reference

The authoritative template is at `defaults/templates/prfaq.md`. Follow its exact structure and guidelines.

## Agent Reference

Use the **product-strategist** agent for PRFAQ generation. This agent specializes in Amazon-style PRFAQ creation, customer obsession, and working backwards methodology.

## Output Location

```
docs/prfaq/
└── $1-prfaq.md    <-- Create this file
```

## Quality Standards

- Total length: 2500-3000 words (~6 pages)
- Present tense throughout
- Customer-obsessed language
- Specific metrics and examples
- 2-3 realistic quotes included
- All FAQ sections represented
