# Design Document: SDLC Commands and Agent Alignment

## Overview

This design implements the alignment of SDLC commands and agents with the user guide documentation. The implementation involves:

1. Creating three new SDLC commands (MRD, PRD, backlog) following the established command format
2. Renaming two existing agents to match documentation naming conventions
3. Creating a new product-strategist agent for PRFAQ specialization
4. Updating the user guide to include the roadmap agent

The design follows OpenCode's component architecture where commands are markdown files with YAML frontmatter that orchestrate agents and tools.

## Architecture

```mermaid
flowchart TD
    subgraph "SDLC Document Flow"
        IDEA[Product Idea] --> PRFAQ["/sdlc/prfaq"]
        PRFAQ --> MRD["/sdlc/mrd"]
        MRD --> PRD["/sdlc/prd"]
        PRD --> BACKLOG["/sdlc/backlog"]
        BACKLOG --> ISSUES[GitHub Epic Issues]
    end

    subgraph "Agents"
        PS[product-strategist] -.-> PRFAQ
        RA[requirements-analyst] -.-> MRD
        RA -.-> PRD
    end

    subgraph "Templates"
        T1[prfaq.md] -.-> PRFAQ
        T2[mrd.md] -.-> MRD
        T3[prd.md] -.-> PRD
    end

    subgraph "Output Locations"
        PRFAQ --> O1[docs/prfaq/*.md]
        MRD --> O2[docs/product/mrd.md]
        PRD --> O3[docs/product/prd.md]
        BACKLOG --> O4[GitHub Issues]
    end
```

### Component Relationships

| Component | Type | Location | Dependencies |
|-----------|------|----------|--------------|
| mrd.md | Command | defaults/command/sdlc/ | requirements-analyst agent, mrd template |
| prd.md | Command | defaults/command/sdlc/ | requirements-analyst agent, prd template |
| backlog.md | Command | defaults/command/sdlc/ | GitHub MCP tools |
| product-strategist.md | Agent | defaults/agent/ | None |
| software-architect.md | Agent | defaults/agent/ | Renamed from architect.md |
| requirements-analyst.md | Agent | defaults/agent/ | Renamed from requirements.md |

## Components and Interfaces

### Command File Structure

All SDLC commands follow the established OpenCode command format:

```markdown
---
description: Brief description of the command
subtask: true
---

# Command Title

[Instructions for the AI to execute]

## Instructions
[Step-by-step workflow]

## Template Reference
[Path to authoritative template]

## Output Location
[Where to save generated documents]

## Quality Standards
[Criteria for successful output]
```

### MRD Command Interface

**File**: `defaults/command/sdlc/mrd.md`

**Input**: 
- `$ARGUMENTS`: Optional path to PRFAQ document
- Default: Searches `docs/prfaq/` for existing PRFAQs

**Output**: `docs/product/mrd.md`

**Workflow**:
1. Read the MRD template from `defaults/templates/mrd.md`
2. Locate source PRFAQ document
3. Extract market opportunity, customer segments, and competitive analysis from PRFAQ
4. Generate MRD following template structure
5. Save to output location

### PRD Command Interface

**File**: `defaults/command/sdlc/prd.md`

**Input**:
- `$ARGUMENTS`: Optional path to MRD document
- Default: Uses `docs/product/mrd.md`

**Output**: `docs/product/prd.md`

**Workflow**:
1. Read the PRD template from `defaults/templates/prd.md`
2. Locate source MRD document
3. Transform market requirements into product requirements
4. Define use cases with acceptance criteria
5. Save to output location

### Backlog Command Interface

**File**: `defaults/command/sdlc/backlog.md`

**Input**:
- `$ARGUMENTS`: Optional path to PRD document
- `--dry-run`: Preview without creating issues
- `--repo`: Target repository (owner/repo format)
- Default PRD: `docs/product/prd.md`

**Output**: GitHub epic issues

**Workflow**:
1. Parse PRD document
2. Extract use cases from Section 5 (Use Cases & User Stories)
3. For each use case:
   - Create epic issue with title from use case name
   - Include acceptance criteria in issue body
   - Apply appropriate labels
4. If dry-run, display preview instead of creating

### Agent File Structure

All agents follow the established OpenCode agent format:

```markdown
---
description: Agent purpose and expertise
mode: subagent
temperature: 0.2-0.3
tools:
  write: true
  edit: true
  bash: false
permission:
  edit: allow
---

# Agent Name

[Role description and expertise]

## Core Responsibilities
[Numbered list of responsibilities]

## Guidelines
[Behavioral guidelines]

## What NOT to Do
[Anti-patterns to avoid]
```

### Product Strategist Agent Interface

**File**: `defaults/agent/product-strategist.md`

**Specialization**:
- Amazon-style PRFAQ creation
- Customer obsession and working backwards methodology
- Product vision and strategy
- Press release writing in future tense

**Tools**: write, edit, read, glob (no bash)

**Temperature**: 0.3 (balanced creativity for product vision)

## Data Models

### Command Frontmatter Schema

```yaml
description: string  # Brief description shown in help
subtask: boolean     # Whether command runs as subtask (true for SDLC commands)
```

### Agent Frontmatter Schema

```yaml
description: string  # Agent purpose and expertise
mode: string         # "subagent" for delegated tasks
temperature: number  # 0.0-1.0, lower = more deterministic
tools:
  write: boolean     # Can create files
  edit: boolean      # Can modify files
  read: boolean      # Can read files (optional, usually implicit)
  glob: boolean      # Can search files (optional)
  bash: boolean      # Can execute shell commands
permission:
  edit: string       # "allow" or "deny"
```

### GitHub Issue Structure (Backlog Output)

```yaml
title: string        # "Epic: [Use Case Name]"
body: string         # Use case description + acceptance criteria
labels: string[]     # ["epic", "sdlc-generated", priority label]
```

## Correctness Properties

*A property is a characteristic or behavior that should hold true across all valid executions of a system—essentially, a formal statement about what the system should do. Properties serve as the bridge between human-readable specifications and machine-verifiable correctness guarantees.*



Based on the prework analysis, most acceptance criteria are example-based (specific file operations and configurations). Three properties emerge that should hold universally:

### Property 1: SDLC Command Format Consistency

*For any* SDLC command file in `defaults/command/sdlc/`, the file SHALL have valid YAML frontmatter containing `description` (string) and `subtask` (boolean) fields, followed by markdown content with Instructions, Template Reference (if applicable), Output Location, and Quality Standards sections.

**Validates: Requirements 1.5, 2.5**

### Property 2: Agent Rename Content Preservation

*For any* agent file that is renamed (architect.md → software-architect.md, requirements.md → requirements-analyst.md), the content of the renamed file SHALL be byte-for-byte identical to the original file content.

**Validates: Requirements 4.2, 5.2**

### Property 3: Agent Format Consistency

*For any* agent file in `defaults/agent/`, the file SHALL have valid YAML frontmatter containing `description` (string), `mode` (string), `temperature` (number), `tools` (object with boolean fields), and `permission` (object) fields, followed by markdown content describing the agent's role and responsibilities.

**Validates: Requirements 6.4**

## Error Handling

### Command Errors

| Error Condition | Handling |
|-----------------|----------|
| Source document not found | Display error message with expected path, suggest creating source document first |
| Template not found | Display error message, this indicates installation issue |
| Output directory doesn't exist | Create directory structure automatically |
| GitHub API failure (backlog) | Display error with API response, suggest checking GITHUB_TOKEN |
| Invalid repository format | Display error with expected format (owner/repo) |

### Agent Errors

| Error Condition | Handling |
|-----------------|----------|
| Invalid YAML frontmatter | OpenCode will fail to load agent, syntax error displayed |
| Missing required fields | OpenCode may use defaults or fail gracefully |
| File permission issues | OS-level error, user must fix permissions |

### Graceful Degradation

- If `--dry-run` fails to parse PRD, display parsing error with line number
- If GitHub MCP tools unavailable, suggest checking MCP server configuration
- If agent not found, OpenCode falls back to default agent behavior

## Testing Strategy

### Unit Tests

Unit tests verify specific examples and edge cases:

1. **Command File Validation**
   - Verify each new command file has valid YAML frontmatter
   - Verify required sections exist in command content
   - Verify template paths are correct

2. **Agent File Validation**
   - Verify renamed agent files exist at new locations
   - Verify new product-strategist agent has required fields
   - Verify agent tool permissions are correctly configured

3. **User Guide Updates**
   - Verify roadmap agent is listed in agents table
   - Verify agent names match file names

### Property-Based Tests

Property tests verify universal properties across all inputs. Due to the nature of this feature (static file creation), property tests focus on structural validation:

1. **SDLC Command Structure Property**
   - Generate variations of command files
   - Verify all pass frontmatter schema validation
   - Verify all contain required sections

2. **Agent Structure Property**
   - Generate variations of agent files
   - Verify all pass frontmatter schema validation
   - Verify all contain required sections

### Integration Tests

Integration tests verify end-to-end workflows:

1. **Document Flow Test**
   - Create sample PRFAQ
   - Run `/sdlc/mrd` and verify MRD created
   - Run `/sdlc/prd` and verify PRD created
   - Run `/sdlc/backlog --dry-run` and verify issue preview

2. **Agent Discovery Test**
   - Start OpenCode container
   - Verify all agents are discoverable by name
   - Verify agent invocation works

### Test Configuration

- Property tests: Minimum 100 iterations per property
- Tag format: **Feature: sdlc-commands-and-agent-alignment, Property {number}: {property_text}**
- Integration tests require Docker and OpenCode container

## Implementation Notes

### File Locations Summary

| File | Action | Location |
|------|--------|----------|
| mrd.md | Create | defaults/command/sdlc/mrd.md |
| prd.md | Create | defaults/command/sdlc/prd.md |
| backlog.md | Create | defaults/command/sdlc/backlog.md |
| product-strategist.md | Create | defaults/agent/product-strategist.md |
| software-architect.md | Rename | defaults/agent/software-architect.md (from architect.md) |
| requirements-analyst.md | Rename | defaults/agent/requirements-analyst.md (from requirements.md) |
| USERGUIDE.md | Update | docs/USERGUIDE.md |

### Dependencies

- Existing templates at `defaults/templates/mrd.md` and `defaults/templates/prd.md` (already exist)
- GitHub MCP server for backlog command
- OpenCode component discovery system
