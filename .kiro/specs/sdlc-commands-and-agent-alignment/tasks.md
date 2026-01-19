    # Implementation Plan: SDLC Commands and Agent Alignment

## Overview

This implementation creates missing SDLC commands, renames agents to match documentation, and creates a new product-strategist agent. All changes are markdown file operations following established OpenCode patterns.

## Tasks

- [x] 1. Rename existing agents to match documentation
  - [x] 1.1 Rename architect.md to software-architect.md
    - Copy `defaults/agent/architect.md` to `defaults/agent/software-architect.md`
    - Delete original `defaults/agent/architect.md`
    - Verify content is preserved exactly
    - _Requirements: 4.1, 4.2, 4.3_
  
  - [x] 1.2 Rename requirements.md to requirements-analyst.md
    - Copy `defaults/agent/requirements.md` to `defaults/agent/requirements-analyst.md`
    - Delete original `defaults/agent/requirements.md`
    - Verify content is preserved exactly
    - _Requirements: 5.1, 5.2, 5.3_

- [x] 2. Create product-strategist agent
  - [x] 2.1 Create product-strategist.md agent file
    - Create `defaults/agent/product-strategist.md`
    - Include YAML frontmatter with description, mode: subagent, temperature: 0.3
    - Enable write, edit, read, glob tools (no bash)
    - Document Amazon-style PRFAQ expertise and customer obsession methodology
    - Follow existing agent format from architect.md
    - _Requirements: 6.1, 6.2, 6.3, 6.4, 6.5, 6.6_
  
  - [x] 2.2 Write property test for agent format consistency
    - **Property 3: Agent Format Consistency**
    - **Validates: Requirements 6.4**

- [x] 3. Create MRD command
  - [x] 3.1 Create mrd.md command file
    - Create `defaults/command/sdlc/mrd.md`
    - Include YAML frontmatter with description and subtask: true
    - Reference template at `defaults/templates/mrd.md`
    - Specify requirements-analyst agent usage
    - Document workflow: read PRFAQ → generate MRD → save to docs/product/mrd.md
    - Include fallback to search docs/prfaq/ if no path provided
    - Follow format of existing prfaq.md command
    - _Requirements: 1.1, 1.2, 1.3, 1.4, 1.5_
  
  - [x] 3.2 Write property test for SDLC command format consistency
    - **Property 1: SDLC Command Format Consistency**
    - **Validates: Requirements 1.5, 2.5**

- [x] 4. Create PRD command
  - [x] 4.1 Create prd.md command file
    - Create `defaults/command/sdlc/prd.md`
    - Include YAML frontmatter with description and subtask: true
    - Reference template at `defaults/templates/prd.md`
    - Specify requirements-analyst agent usage
    - Document workflow: read MRD → generate PRD → save to docs/product/prd.md
    - Include fallback to docs/product/mrd.md if no path provided
    - Follow format of existing prfaq.md command
    - _Requirements: 2.1, 2.2, 2.3, 2.4, 2.5_

- [x] 5. Create backlog command
  - [x] 5.1 Create backlog.md command file
    - Create `defaults/command/sdlc/backlog.md`
    - Include YAML frontmatter with description and subtask: true
    - Document workflow: parse PRD → extract use cases → create GitHub epic issues
    - Support --dry-run flag for preview mode
    - Support --repo flag for target repository
    - Reference GitHub MCP tools for issue creation
    - Specify epic issue format with labels and acceptance criteria
    - _Requirements: 3.1, 3.2, 3.3, 3.4, 3.5, 3.6, 3.7, 3.8_

- [x] 6. Checkpoint - Verify all commands and agents created
  - Ensure all new files exist at correct locations
  - Verify YAML frontmatter is valid in all files
  - Ask the user if questions arise

- [x] 7. Update PRFAQ command to reference product-strategist
  - [x] 7.1 Update prfaq.md to mention product-strategist agent
    - Modify `defaults/command/sdlc/prfaq.md`
    - Add reference to product-strategist agent for PRFAQ generation
    - Preserve existing workflow and output location
    - _Requirements: 7.1, 7.2_

- [x] 8. Update user guide documentation
  - [x] 8.1 Add roadmap agent to user guide agents table
    - Update `docs/USERGUIDE.md`
    - Add roadmap agent entry to the agents table in Core Concepts section
    - Include description: "Product roadmap generation"
    - _Requirements: 8.1, 8.2, 8.3_
  
  - [x] 8.2 Verify agent names in user guide match new filenames
    - Confirm software-architect and requirements-analyst are listed correctly
    - Confirm product-strategist is listed
    - _Requirements: 4.3, 5.3, 6.1_

- [x] 9. Final checkpoint - Verify complete implementation
  - Verify all agent files exist with correct names
  - Verify all command files exist with correct structure
  - Verify user guide is updated
  - Ensure all tests pass, ask the user if questions arise

## Notes

- All files are markdown with YAML frontmatter - no Go code changes required
- Agent renames are file operations only - content is preserved
- Property tests validate structural consistency across all files
