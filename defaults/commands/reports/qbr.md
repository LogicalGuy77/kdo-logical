---
description: Create a Quarterly Business Review (QBR) document based on repository activity
agent: program-manager
subtask: true
---

# Create Quarterly Business Review

Create an Amazon-style QBR document for: **$ARGUMENTS**

If no quarter specified, use the current/previous quarter.

## Instructions

1. **Read the authoritative template**: `docs/templates/qbr-template.md`
   - This template defines the canonical structure and sections
   - Follow the template exactly for document format

2. **Analyze quarterly repository activity**:
   ```bash
   # Get commit activity for the quarter
   git log --since="90 days ago" --oneline --stat
   
   # Major contributors
   git shortlog -sn --since="90 days ago"
   
   # Tags/releases in the quarter
   git tag --sort=-creatordate | head -10
   ```

3. **Extract strategic metrics**:
   - Major milestones achieved
   - Feature releases and adoption
   - Architecture improvements
   - Team growth and capability

4. **Create QBR document** with sections:
   - Executive Summary
   - Quarter Highlights
   - Key Achievements with customer impact
   - Metrics Summary
   - Strategic Analysis (went well, needs improvement, learnings)
   - Next Quarter Strategy
   - Risks & Dependencies
   - Resource Needs

5. **Apply Amazon principles**:
   - Learn and Be Curious: Capture learnings
   - Think Big: Strategic direction
   - Have Backbone: Honest assessment

6. **Save the document** (MANDATORY):
   - Create `docs/program/reviews/` directory if it doesn't exist
   - Write the complete document to `docs/program/reviews/qbr-YYYY-QN.md` (e.g., `qbr-2026-Q1.md`)
   - Report the saved file path to the user

## Template Reference

The authoritative template is located at `docs/templates/qbr-template.md`. This template defines:
- Required document sections and structure
- Amazon leadership principles to apply
- Data-driven narrative style requirements

Always read the template first to ensure consistency across all QBR documents.

## Output Location

```
docs/program/reviews/
└── qbr-YYYY-QN.md    <-- Create this file (e.g., qbr-2024-Q1.md)
```

## Quality Standards

- Major achievements tied to customer value
- Quarter-over-quarter analysis
- Honest "needs improvement" section
- Learnings are actionable
- Next quarter priorities are strategic
- Resource needs are justified
