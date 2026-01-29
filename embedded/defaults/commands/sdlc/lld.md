---
description: Create an Amazon-style Low Level Design (LLD) document with detailed implementation specifications
subtask: true
---

# Create Low Level Design Document

Create a comprehensive Amazon-style LLD document for: **$ARGUMENTS**

## Pre-conditions (BLOCKING)

Before proceeding, verify:

1. **HLD should exist** (recommended but not required):
   - Check `docs/design/*-hld.md` for related high-level design
   - If HLD exists, reference it; if not, note this is standalone LLD

## Instructions

1. **Use the lld skill** for guidance on structure and content

2. **Analyze the component/service**:
   - Understand responsibilities and boundaries
   - Identify integration points
   - Review existing codebase patterns

4. **Create detailed specifications**:
   - Component design with interfaces
   - Data models and database schemas
   - API specifications with examples
   - Sequence diagrams for key flows
   - Error handling and retry logic

5. **Include operational considerations**:
   - Monitoring metrics and thresholds
   - Logging strategy
   - Performance targets
   - Deployment approach

6. **Save the document** to `docs/design/$1-lld.md`

## Skill Reference

Use the `lld` skill for structure and guidelines.

## Output Location

```
docs/design/
└── $1-lld.md    <-- Create this file
```

## Quality Standards

- Total length: 3000-3500 words (~6 pages)
- Complete API request/response specs
- Database schemas with indexing strategy
- Mermaid sequence diagrams included
- Error codes and handling documented
- All components have clear responsibilities
