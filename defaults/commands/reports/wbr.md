---
description: Create a Weekly Business Review (WBR) document based on repository activity
agent: program-manager
subtask: true
---

# Create Weekly Business Review

Create an Amazon-style WBR document for: **$ARGUMENTS**

If no date range specified, use the past 7 days.

## Instructions

1. **Read the authoritative template**: `docs/templates/wbr-template.md`
   - This template defines the canonical structure and sections
   - Follow the template exactly for document format

2. **Read the prior week's WBR** (for Appendix D - Progress Against Prior WBR):
   ```bash
   # Find the most recent WBR before this one
   ls -1 docs/program/reviews/wbr-*.md | sort -r | head -2 | tail -1
   ```
   - Read the prior WBR file
   - Extract "Next Week Commitments" from the prior WBR
   - Compare against this week's accomplishments
   - Document status of each commitment (✅ Completed / ⚠️ Partial / ❌ Not Started)

3. **Analyze repository activity**:
   ```bash
   # Get ALL commits for the week (for Appendix K)
   git log --since="7 days ago" --oneline --stat
   
   # Count commits by author
   git shortlog -sn --since="7 days ago"
   ```

4. **Gather GitHub data** (for appendices with links):
   ```bash
   # Detect repository URL (convert SSH to HTTPS)
   REPO_URL=$(git remote get-url origin | sed 's/\.git$//' | sed 's/git@github.com:/https:\/\/github.com\//')
   
   # Get releases for the week (Appendix H)
   gh release list --limit 20
   
   # Get merged PRs for the week (Appendix I)
   gh pr list --state merged --search "merged:>=YYYY-MM-DD" --json number,title,author,mergedAt
   
   # Get closed issues for the week (Appendix J)
   gh issue list --state closed --search "closed:>=YYYY-MM-DD" --json number,title,labels,closedAt
   
   # Get cumulative stats (Appendix L)
   git rev-list --count HEAD  # total commits
   gh pr list --state merged --limit 1000 --json number | jq length  # total PRs
   gh issue list --state closed --limit 1000 --json number | jq length  # total issues
   gh release list --limit 1000 | wc -l  # total releases
   ```

5. **Query epics for Next Week Priorities**:
   ```bash
   # Get epics with status/ready label (ordered alphabetically by title)
   gh issue list --label "kind/epic" --label "status/ready" --state open --json number,title
   
   # Get epics with status/in-progress label
   gh issue list --label "kind/epic" --label "status/in-progress" --state open --json number,title
   ```
   - Combine both lists and sort alphabetically by title
   - Use these epics to populate "Next Week Priorities" section
   - Include GitHub issue links: `{REPO_URL}/issues/{number}`

6. **Generate GitHub links** using detected repository URL:
   - Releases: `{REPO_URL}/releases/tag/{version}`
   - PRs: `{REPO_URL}/pull/{number}`
   - Issues: `{REPO_URL}/issues/{number}`

7. **Extract key metrics**:
   - Commit count and velocity
   - PRs merged
   - Issues closed
   - Code quality indicators

8. **Create WBR document** with all sections:
   - Executive Summary
   - Metrics Dashboard (North Star, Input, Output metrics)
   - Deep Dives (Customer Obsession, Operational Excellence, People Development)
   - Weekly Accomplishments (Completed, In Progress, At Risk)
   - Blockers and Escalations
   - Next Week Commitments (auto-populated from epics with status/ready or status/in-progress)
   - Risks and Dependencies
   - **Appendices A-L** (all required - use "None this week" if empty):
     - A. Detailed Metrics
     - B. Key Pull Requests This Week
     - C. Action Items from Previous Week
     - D. Progress Against Prior WBR
     - E. What We Shipped (narrative)
     - F. Technical Deep Dive
     - G. Misses and Root Cause Analysis
     - H. Releases Shipped (with GitHub links)
     - I. Merged Pull Requests (with GitHub links)
     - J. Closed Issues (with GitHub links)
     - K. Commits Summary (all commits)
     - L. Cumulative Project Metrics

9. **Apply Amazon principles**:
   - Customer Obsession: Lead with customer impact
   - Deliver Results: Focus on outcomes
   - Earn Trust: Be transparent about challenges

10. **Save the document** (MANDATORY):
    - Create `docs/program/reviews/` directory if it doesn't exist
    - Write the complete document to `docs/program/reviews/wbr-YYYY-MM-DD.md`
    - Report the saved file path to the user

## Template Reference

The authoritative template is located at `docs/templates/wbr-template.md`. This template defines:
- Required document sections and structure
- Amazon leadership principles to apply
- Data-driven narrative style requirements

Always read the template first to ensure consistency across all WBR documents.

## Output Location

```
docs/program/reviews/
└── wbr-YYYY-MM-DD.md    <-- Create this file
```

## Quality Standards

- Every claim backed by data
- Customer impact clearly stated
- Blockers have owners and plans
- Next week commitments auto-populated from GitHub epics (status/ready or status/in-progress)
- Narrative style, not bullet dumps
- All appendix sections included (use "None this week" if empty)
- All GitHub links are real URLs (no placeholders)
- Prior WBR commitments tracked in Appendix D
- Technical Deep Dive included every week
