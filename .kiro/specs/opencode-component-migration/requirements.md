# Requirements Document: OpenCode Component Migration

## Introduction

KodeOps is an AI-powered SDLC automation platform built as an OpenCode-first solution. The platform includes a complete set of OpenCode components (agents, commands, skills, plugins) in the `.opencode/` directory that are currently used for project-level customization. These components need to be migrated to the `defaults/` directory to become container-level defaults that ship with the Docker image.

The existing `.opencode/` directory contains a rich set of fully-functional components: 6 agents (requirements, architect, implementer, reviewer, amazon-roadmap, amazon-program-manager), 31 commands (dev:*, amzn:*, roadmap:*, debug-fix-workflow, etc.), and 10 skills (amazon-prfaq, amazon-hld, requirements-gathering, technical-design, etc.). These components are production-ready and actively used.

The migration is primarily a copy operation with minor adjustments for path references and directory structure alignment. The `defaults/` directory currently contains only placeholder files that need to be replaced with the actual component implementations from `.opencode/`. After migration, all components will be baked into the Docker container at `/root/.opencode/` where OpenCode discovers them.

The goal is NOT to rewrite or redesign these components - they work. The goal is to relocate them to the proper container defaults location while ensuring the directory structure matches the architecture specification and updating any internal path references.

## Glossary

- **Source_Directory**: The `.opencode/` directory containing the existing, functional OpenCode components to be migrated.

- **Target_Directory**: The `defaults/` directory where components will be copied, which gets baked into the Docker image at `/root/.opencode/`.

- **Agent**: An AI persona definition in markdown format. Source: `.opencode/agent/*.md`. Target: `defaults/agents/*.md`.

- **Command**: A slash command definition in markdown format. Source: `.opencode/command/*.md`. Target: `defaults/commands/**/*.md` (organized by pillar).

- **Skill**: A reusable knowledge module with a SKILL.md file. Source: `.opencode/skill/*/SKILL.md`. Target: `defaults/skills/*/skill.md`.

- **Plugin**: A JavaScript/TypeScript module for lifecycle hooks. Source: `.opencode/plugin/*.js`. Target: `defaults/plugins/*.js`.

- **Template**: Document templates referenced by skills. Source: Referenced in skills but stored in `docs/templates/`. Target: `defaults/templates/*.md`.

- **Placeholder_File**: Files like `_placeholder.md` and `.gitkeep` in `defaults/` that need to be removed and replaced with actual components.

- **Path_Reference**: Internal references within components that may need updating (e.g., `docs/templates/` references).

## Requirements

### Requirement 1: Agent Migration

**User Story:** As a KodeOps maintainer, I want all existing agents migrated to the defaults directory, so that they ship with the container image.

#### Acceptance Criteria

1. THE System SHALL copy all 6 agent files from `.opencode/agent/` to `defaults/agents/`:
   - `requirements.md` -> `defaults/agents/requirements.md`
   - `architect.md` -> `defaults/agents/architect.md`
   - `implementer.md` -> `defaults/agents/implementer.md`
   - `reviewer.md` -> `defaults/agents/reviewer.md`
   - `amazon-roadmap.md` -> `defaults/agents/amazon-roadmap.md`
   - `amazon-program-manager.md` -> `defaults/agents/amazon-program-manager.md`

2. THE Placeholder_File `defaults/agents/_placeholder.md` SHALL be removed after migration.

3. THE agent files SHALL retain their exact content without modification (they are already functional).

4. WHEN the Docker image is built, THE agents SHALL be available at `/root/.opencode/agents/`.

### Requirement 2: Command Migration

**User Story:** As a KodeOps maintainer, I want all existing commands migrated and organized by pillar, so that they are discoverable and ship with the container image.

#### Acceptance Criteria

1. THE System SHALL copy all 31 command files from `.opencode/command/` to `defaults/commands/` organized by pillar:

   **SDLC Commands** (`defaults/commands/sdlc/`):
   - `amzn:prfaq.md`, `amzn:concept.md`, `amzn:persona.md`, `amzn:usecase.md`
   - `amzn:hla.md`, `amzn:hld.md`, `amzn:lld.md`, `amzn:roadmap.md`

   **Dev Commands** (`defaults/commands/dev/`):
   - `dev:spec.md`, `dev:design.md`, `dev:tasks.md`
   - `dev:implement.md`, `dev:implement-all.md`, `dev:review.md`
   - `dev:feature.md`, `dev:status.md`

   **Reports Commands** (`defaults/commands/reports/`):
   - `amzn:wbr.md`, `amzn:mbr.md`, `amzn:qbr.md`

   **Workflow Commands** (`defaults/commands/workflow/`):
   - `debug-fix-workflow.md`

   **Roadmap Commands** (`defaults/commands/roadmap/`):
   - `roadmap:1-normalize-use-cases.md` through `roadmap:9-roadmap-audit.md`
   - `complete-roadmap-workflow.md`, `update-roadmap-with-methodology-changes.md`

2. THE Placeholder_Files in `defaults/commands/` SHALL be removed after migration.

3. THE command files SHALL retain their exact content without modification.

4. WHEN the Docker image is built, THE commands SHALL be available at `/root/.opencode/commands/`.

### Requirement 3: Skill Migration

**User Story:** As a KodeOps maintainer, I want all existing skills migrated to the defaults directory, so that they ship with the container image.

#### Acceptance Criteria

1. THE System SHALL copy all 10 skill directories from `.opencode/skill/` to `defaults/skills/`:
   - `amazon-concept/SKILL.md` -> `defaults/skills/amazon-concept/skill.md`
   - `amazon-hla/SKILL.md` -> `defaults/skills/amazon-hla/skill.md`
   - `amazon-hld/SKILL.md` -> `defaults/skills/amazon-hld/skill.md`
   - `amazon-lld/SKILL.md` -> `defaults/skills/amazon-lld/skill.md`
   - `amazon-persona/SKILL.md` -> `defaults/skills/amazon-persona/skill.md`
   - `amazon-prfaq/SKILL.md` -> `defaults/skills/amazon-prfaq/skill.md`
   - `amazon-use-case/SKILL.md` -> `defaults/skills/amazon-use-case/skill.md`
   - `requirements-gathering/SKILL.md` -> `defaults/skills/requirements-gathering/skill.md`
   - `task-breakdown/SKILL.md` -> `defaults/skills/task-breakdown/skill.md`
   - `technical-design/SKILL.md` -> `defaults/skills/technical-design/skill.md`

2. THE skill files SHALL be renamed from `SKILL.md` to `skill.md` (lowercase) for consistency.

3. THE Placeholder_File `defaults/skills/_placeholder/` directory SHALL be removed after migration.

4. THE skill content SHALL retain its exact content without modification.

5. WHEN the Docker image is built, THE skills SHALL be available at `/root/.opencode/skills/`.

### Requirement 4: Plugins Directory

**User Story:** As a KodeOps maintainer, I want the plugins directory structure preserved for future plugin additions.

#### Acceptance Criteria

1. THE `defaults/plugins/` directory SHALL exist with a `.gitkeep` placeholder.

2. WHEN the Docker image is built, THE plugins directory SHALL be available at `/root/.opencode/plugins/`.

3. THE directory SHALL be ready for future plugin additions.

### Requirement 5: Template Migration

**User Story:** As a KodeOps maintainer, I want document templates available in the defaults directory, so that commands can reference them consistently.

#### Acceptance Criteria

1. THE System SHALL verify that templates referenced by skills exist in `docs/product/templates/`.

2. IF templates are missing from `docs/product/templates/`, THE System SHALL create them based on the skill definitions.

3. THE existing templates in `docs/product/templates/` SHALL be copied to `defaults/templates/`:
   - `epic.md`, `feature.md`, `mrd.md`, `persona.md`, `prd.md`, `prfaq.md`, `roadmap.md`, `usecase.md`

4. THE Placeholder_File `defaults/templates/.gitkeep` SHALL be removed after migration.

5. THE skill files that reference `docs/templates/` SHALL be updated to reference `/root/.opencode/templates/` or use relative paths.

6. WHEN the Docker image is built, THE templates SHALL be available at `/root/.opencode/templates/`.

### Requirement 6: Documentation Migration

**User Story:** As a KodeOps maintainer, I want the OpenCode documentation included with the defaults, so that users have reference material.

#### Acceptance Criteria

1. THE System SHALL copy documentation from `.opencode/docs/` to `defaults/docs/`:
   - `SPEC_DRIVEN_DEVELOPMENT.md`
   - `GIT_COMMIT_GUIDELINES.md`
   - `basic-memory-integration.md`

2. THE `.opencode/README.md` SHALL be copied to `defaults/README.md` as reference documentation.

3. WHEN the Docker image is built, THE documentation SHALL be available at `/root/.opencode/docs/`.

### Requirement 7: Placeholder Cleanup

**User Story:** As a KodeOps maintainer, I want all placeholder files removed, so that the defaults directory contains only real components.

#### Acceptance Criteria

1. THE System SHALL remove all `_placeholder.md` files from `defaults/`.

2. THE System SHALL remove all `.gitkeep` files from `defaults/` after components are added.

3. THE System SHALL verify no placeholder or empty directories remain in `defaults/`.

4. AFTER cleanup, THE `defaults/` directory SHALL contain only functional component files.

### Requirement 8: Path Reference Updates

**User Story:** As a KodeOps maintainer, I want path references updated for container deployment, so that components work correctly when deployed.

#### Acceptance Criteria

1. THE skill files that reference `docs/templates/amazon-*-template.md` SHALL be reviewed for path compatibility.

2. IF skills reference project-relative paths, THE System SHALL update them to work from `/root/.opencode/`.

3. THE base-config.json SHALL be updated to point to `/root/.opencode/` for all components.

4. THE Dockerfile SHALL copy all components to `/root/.opencode/` during image build.

### Requirement 9: Verification

**User Story:** As a KodeOps maintainer, I want to verify the migration is complete, so that all components are available in the container.

#### Acceptance Criteria

1. AFTER migration, THE `defaults/` directory SHALL contain:
   - 6 agent files in `defaults/agents/`
   - 31+ command files in `defaults/commands/` (organized by pillar)
   - 10 skill directories in `defaults/skills/`
   - `defaults/plugins/` directory (empty, ready for future plugins)
   - 8+ template files in `defaults/templates/`
   - Documentation in `defaults/docs/`

2. THE System SHALL run `mage docker:build` successfully with the migrated components.

3. THE System SHALL verify that slash commands are discoverable in the built container.

4. THE System SHALL verify that agents can be invoked in the built container.

5. THE System SHALL verify that skills are loaded when referenced by commands.

## Non-Functional Requirements

### Simplicity

1. THE migration SHALL preserve existing component content without modification where possible.
2. THE migration SHALL be a straightforward copy operation with minimal transformation.
3. THE migration SHALL NOT introduce new functionality or rewrite components.

### Traceability

1. THE migration SHALL maintain a clear mapping between source and target files.
2. THE migration SHALL document any path reference changes made.

### Reversibility

1. THE original `.opencode/` directory SHALL NOT be modified during migration.
2. IF issues arise, THE migration can be reverted by removing `defaults/` content.

## Success Metrics

| Metric | Target | Measurement |
|--------|--------|-------------|
| Agents migrated | 6/6 | Count files in `defaults/agents/` |
| Commands migrated | 31/31 | Count files in `defaults/commands/**/*.md` |
| Skills migrated | 10/10 | Count directories in `defaults/skills/` |
| Plugins directory | Exists | `defaults/plugins/` directory present |
| Templates available | 8+ | Count files in `defaults/templates/` |
| Placeholders removed | 0 remaining | Count `_placeholder.md` and `.gitkeep` files |
| Docker build success | Yes | `mage docker:build` exit code 0 |
| Commands discoverable | Yes | Manual verification in container |
