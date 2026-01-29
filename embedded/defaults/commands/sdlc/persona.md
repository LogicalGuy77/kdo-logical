---
description: Create an Amazon-style persona document for a target customer segment
subtask: true
---

# Create Persona Document

Create a comprehensive Amazon-style persona document for: **$ARGUMENTS**

## Instructions

1. **Read the authoritative template**: `defaults/templates/persona.md`

2. **Use the persona skill** for additional guidance and context

3. **Gather persona information**:
   - Target role and seniority
   - Company type and size
   - Industry and geography
   - Primary goals and challenges

4. **Create all 17 required sections**:
   - Metadata (YAML)
   - Snapshot table
   - Goals & success metrics
   - Jobs-to-be-done (3-5)
   - Pain points (ranked)
   - Behaviors & habits
   - Decision criteria
   - Buying committee
   - Journey map
   - Messaging guide
   - Channel strategy
   - Product fit & gaps
   - KPIs & signals
   - Competitive posture
   - Evidence & confidence
   - Anti-persona
   - Open questions

5. **Mark assumptions** with **(Assumption)** tag

6. **Save the document** to `docs/personas/$1.md`

## Template Reference

The authoritative template is at `defaults/templates/persona.md`. Follow its exact structure and guidelines.

## Output Location

```
docs/personas/
└── $1.md    <-- Create this file
```

## Quality Standards

- Total length: 1,000-1,500 words
- All 17 sections present
- JTBD in proper format
- Assumptions explicitly marked
- Evidence sources cited
- Actionable insights throughout
