---
description: Create a Monthly Business Review (MBR) document based on repository activity
agent: program-manager
subtask: true
---

# Create Monthly Business Review

Create an Amazon-style MBR document for: **$ARGUMENTS**

If no month specified, use the current/previous month.

## Instructions

1. **Read the authoritative template**: `docs/templates/mbr-template.md`
   - This template defines the canonical structure and sections
   - Follow the template exactly for document format

2. **Analyze monthly repository activity**:
   ```bash
   # Get commit activity for the month
   git log --since="30 days ago" --oneline --stat
   
   # Commits by author for the month
   git shortlog -sn --since="30 days ago"
   
   # Compare to previous month
   git log --since="60 days ago" --until="30 days ago" --oneline | wc -l
   ```

3. **Extract metrics and trends**:
   - Development velocity trends
   - Quality metrics evolution
   - Milestone progress
   - Team productivity

4. **Create MBR document** with sections:
   - Executive Summary
   - Business Performance (metrics)
   - Quality Metrics
   - Strategic Initiatives progress
   - Deep Dive (selected topic)
   - Risks & Mitigations
   - Next Month Priorities

5. **Apply Amazon principles**:
   - Are Right, A Lot: Data-driven analysis
   - Think Big: Connect to strategy
   - Dive Deep: One detailed analysis

6. **Save the document** (MANDATORY):
   - Create `docs/program/reviews/` directory if it doesn't exist
   - Write the complete document to `docs/program/reviews/mbr-YYYY-MM.md`
   - Report the saved file path to the user

## Template Reference

The authoritative template is located at `docs/templates/mbr-template.md`. This template defines:
- Required document sections and structure
- Amazon leadership principles to apply
- Data-driven narrative style requirements

Always read the template first to ensure consistency across all MBR documents.

## Output Location

```
docs/program/reviews/
└── mbr-YYYY-MM.md    <-- Create this file
```

## Quality Standards

- Month-over-month trends shown
- Strategic initiatives have progress %
- Deep dive provides actionable insights
- Next month priorities are measurable
- All claims supported by data
