# Requirements Document

## Introduction

This feature aligns the SDLC commands and agents with the documented user guide. It creates missing SDLC commands (MRD, PRD, backlog), renames agents to match documentation, and creates a new product-strategist agent. The goal is to ensure the implementation matches the user-facing documentation in `docs/USERGUIDE.md`.

## Glossary

- **Command**: A slash-invoked workflow file in `defaults/command/` that orchestrates agents and tools
- **Agent**: An AI persona definition file in `defaults/agent/` with specific capabilities and behavioral guidelines
- **PRFAQ**: Press Release / Frequently Asked Questions document - Amazon-style product vision document
- **MRD**: Market Requirements Document - defines market opportunity and customer segments
- **PRD**: Product Requirements Document - defines product features and acceptance criteria
- **Backlog**: GitHub issues created from PRD requirements
- **OpenCode**: The AI platform that KodeOps is built on, providing TUI and MCP integration

## Requirements

### Requirement 1: Create MRD Command

**User Story:** As a product manager, I want to generate a Market Requirements Document from a PRFAQ, so that I can document market opportunity and customer segments.

#### Acceptance Criteria

1. WHEN a user invokes `/sdlc/mrd` with a PRFAQ path, THE Command_System SHALL generate an MRD document using the template at `defaults/templates/mrd.md`
2. WHEN generating an MRD, THE Command_System SHALL use the requirements-analyst agent for document creation
3. WHEN the MRD is complete, THE Command_System SHALL save the output to `docs/product/mrd.md`
4. WHEN no PRFAQ path is provided, THE Command_System SHALL look for existing PRFAQs in `docs/prfaq/` directory
5. THE MRD_Command SHALL follow the same markdown frontmatter format as the existing `prfaq.md` command

### Requirement 2: Create PRD Command

**User Story:** As a product manager, I want to generate a Product Requirements Document from an MRD, so that I can define detailed product features and acceptance criteria.

#### Acceptance Criteria

1. WHEN a user invokes `/sdlc/prd` with an MRD path, THE Command_System SHALL generate a PRD document using the template at `defaults/templates/prd.md`
2. WHEN generating a PRD, THE Command_System SHALL use the requirements-analyst agent for document creation
3. WHEN the PRD is complete, THE Command_System SHALL save the output to `docs/product/prd.md`
4. WHEN no MRD path is provided, THE Command_System SHALL look for existing MRD at `docs/product/mrd.md`
5. THE PRD_Command SHALL follow the same markdown frontmatter format as the existing `prfaq.md` command

### Requirement 3: Create Backlog Command

**User Story:** As a product manager, I want to populate GitHub issues from a PRD, so that I can create an actionable backlog for the development team.

#### Acceptance Criteria

1. WHEN a user invokes `/sdlc/backlog` with a PRD path, THE Command_System SHALL parse the PRD and extract use cases
2. WHEN extracting use cases, THE Command_System SHALL create GitHub epic issues for each use case
3. WHEN the `--dry-run` flag is provided, THE Command_System SHALL preview the issues without creating them in GitHub
4. WHEN the `--repo` flag is provided, THE Command_System SHALL create issues in the specified repository
5. IF no repository is specified, THEN THE Command_System SHALL use the current repository context
6. WHEN creating issues, THE Command_System SHALL use GitHub MCP tools for issue creation
7. THE Backlog_Command SHALL create epic issues with appropriate labels based on use case priority
8. THE Backlog_Command SHALL include acceptance criteria from the PRD use cases in each epic issue body

### Requirement 4: Rename Architect Agent

**User Story:** As a developer, I want the architect agent filename to match the user guide documentation, so that the system is consistent with its documentation.

#### Acceptance Criteria

1. THE Agent_System SHALL rename `defaults/agent/architect.md` to `defaults/agent/software-architect.md`
2. WHEN renaming the agent file, THE Agent_System SHALL preserve all existing content unchanged
3. THE renamed agent file SHALL be discoverable by OpenCode as `software-architect`

### Requirement 5: Rename Requirements Agent

**User Story:** As a developer, I want the requirements agent filename to match the user guide documentation, so that the system is consistent with its documentation.

#### Acceptance Criteria

1. THE Agent_System SHALL rename `defaults/agent/requirements.md` to `defaults/agent/requirements-analyst.md`
2. WHEN renaming the agent file, THE Agent_System SHALL preserve all existing content unchanged
3. THE renamed agent file SHALL be discoverable by OpenCode as `requirements-analyst`

### Requirement 6: Create Product Strategist Agent

**User Story:** As a product manager, I want a product-strategist agent specialized in PRFAQ creation, so that I can get expert assistance with Amazon-style product vision documents.

#### Acceptance Criteria

1. THE Agent_System SHALL create a new agent file at `defaults/agent/product-strategist.md`
2. THE Product_Strategist_Agent SHALL specialize in Amazon-style PRFAQ creation and product vision
3. THE Product_Strategist_Agent SHALL understand customer obsession and working backwards methodology
4. THE Product_Strategist_Agent SHALL follow the same markdown frontmatter format as existing agents
5. THE Product_Strategist_Agent SHALL have write and edit tool permissions enabled
6. THE Product_Strategist_Agent SHALL operate in subagent mode with appropriate temperature setting

### Requirement 7: Update PRFAQ Command to Use Product Strategist

**User Story:** As a product manager, I want the PRFAQ command to use the product-strategist agent, so that I get specialized expertise for product vision documents.

#### Acceptance Criteria

1. WHEN the product-strategist agent is created, THE PRFAQ_Command SHOULD reference it for PRFAQ generation
2. THE PRFAQ_Command SHALL continue to function with its existing workflow and output location

### Requirement 8: Document Roadmap Agent Decision

**User Story:** As a maintainer, I want clarity on whether the roadmap agent should be kept, so that the codebase aligns with product vision.

#### Acceptance Criteria

1. THE Roadmap_Agent at `defaults/agent/roadmap.md` SHALL be retained as it provides useful roadmap generation functionality
2. THE User_Guide SHALL be updated to include the roadmap agent in the agents table
3. THE Roadmap_Agent documentation SHALL describe its purpose for creating product roadmaps from PRFAQs, use cases, and personas
