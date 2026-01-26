---
inclusion: manual
---

# GitHub Issues Operations

When performing GitHub issues operations and work breakdowns, follow the Strata backlog management methodology.

## Issue Hierarchy

Always respect this five-level hierarchy:

```
Use Case (Product Owners)
    ↓
Epic (Product Owners + Engineers - Joint Ownership)
    ↓
Feature / Bug / Chore (Engineers)
    ↓
Task (Engineers)
    ↓
Sub-task (Engineers)
```

## Required Labels

### Kind Labels (Mutually Exclusive)
- `kind/use-case` - User-facing use case
- `kind/epic` - Large initiative spanning multiple features
- `kind/feature` - New functionality
- `kind/bug` - Defect in existing functionality
- `kind/chore` - Maintenance, refactoring, dependencies
- `kind/task` - Implementation task

### Priority Labels (Mutually Exclusive)
- `priority/critical` - Blocks release, security issue, production outage
- `priority/high` - Important for current milestone
- `priority/medium` - Valuable improvement
- `priority/low` - Nice to have
- `priority/backlog` - Accepted but not scheduled

### Size Labels (Mutually Exclusive)
- `size/XS` - Less than 2 hours
- `size/S` - 2-4 hours (half day)
- `size/M` - 1-2 days
- `size/L` - 3-5 days (one week)
- `size/XL` - 1-2 weeks
- `size/XXL` - More than 2 weeks (needs breakdown)

### Area Labels (Can Multi-Label)
- `area/cli` - Command-line interface
- `area/deployment` - Model deployment and KServe integration
- `area/testing` - Testing and benchmarking framework
- `area/config` - Configuration management
- `area/monitoring` - Status monitoring and observability
- `area/query` - Model query interface
- `area/virtual-models` - Virtual models and UMI engine
- `area/docs` - Documentation
- `area/build` - Build system and tooling

## Critical Requirements

### Epic Joint Ownership
Every epic MUST have both a Product Owner AND Engineering Lead assigned. Epics represent the critical inflection point between customer outcomes and technical reality.

### Definition of Done
Each issue type has a specific Definition of Done checklist that must be completed before closure.

### Size Rule
If an issue is `size/XXL`, it must be broken down into smaller issues.

### Naming Convention
Use format: `[Component] Short description`

Examples:
- `[CLI] Add --timeout flag to deploy command`
- `[Deployment] Support traffic splitting for canary deployments`
- `[Epic] Multi-version model deployment`

## Issue Templates

### Use Case
```markdown
**As a** [user persona]
**I want to** [capability]
**So that** [business value]

**Acceptance Criteria**:
- [ ] Criterion 1
- [ ] Criterion 2

**Success Metrics**:
- Metric 1: Target value
```

### Epic
```markdown
**Use Cases**: #123, #124
**Product Owner**: @username
**Engineering Lead**: @username
**Scope**: High-level solution approach
**Success Criteria**: Measurable outcomes
**Risks**: Known risks and dependencies
**Out of Scope**: What this epic excludes
```

### Feature
```markdown
**Epic**: #123
**Description**: Clear feature description

**Acceptance Criteria**:
- [ ] Criterion 1
- [ ] Criterion 2
```

## Work Breakdown Rules

1. **Epic Breakdown**: Epics should contain 3-8 features
2. **Feature Breakdown**: Features can contain multiple tasks
3. **Task Granularity**: Tasks should be 2-4 hours to 2 days max
4. **Linking**: Always link child issues to parents using GitHub references

## Triage Process

For new issues marked `lifecycle/needs-triage`:

1. Check for duplicates
2. Verify issue is well-defined
3. Apply `kind/*` label
4. Apply `area/*` labels
5. Apply `priority/*` label
6. Apply `size/*` estimate
7. Remove `needs-triage`, add `lifecycle/accepted`

## Quality Gates

- Use Cases: Must have customer research backing (minimum 3 data points)
- Epics: Must have joint Product Owner + Engineering Lead ownership
- Features: Must complete full Definition of Done before closure
- Size: Issues >2 weeks must be broken down
- Links: All child issues must link to parents
