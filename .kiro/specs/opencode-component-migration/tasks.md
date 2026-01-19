# Implementation Plan: OpenCode Component Migration

## Overview

This document breaks down the migration of existing `.opencode/` components to `defaults/`. This is a straightforward copy operation with minimal transformation.

**Estimated Time: ~1.5 hours**

## Task Status Legend

- `[ ]` - Pending
- `[-]` - In Progress
- `[x]` - Completed
- `[!]` - Failed (with details)

---

## Phase 1: Cleanup Placeholders

- [x] 1.1 Remove placeholder files from defaults/
  - Delete `defaults/agents/_placeholder.md`
  - Delete `defaults/commands/sdlc/_placeholder.md`
  - Delete `defaults/commands/dev/.gitkeep`
  - Delete `defaults/commands/reports/.gitkeep`
  - Delete `defaults/commands/workflow/.gitkeep`
  - Delete `defaults/skills/_placeholder/` directory
  - Delete `defaults/plugins/.gitkeep`
  - Delete `defaults/templates/.gitkeep`
  - _Requirements: 7.1, 7.2, 7.3_

---

## Phase 2: Migrate Agents

- [x] 2.1 Copy all agent files from `.opencode/agent/` to `defaults/agents/`
  - Copy `requirements.md`
  - Copy `architect.md`
  - Copy `implementer.md`
  - Copy `reviewer.md`
  - Copy `amazon-roadmap.md`
  - Copy `amazon-program-manager.md`
  - _Requirements: 1.1, 1.2, 1.3, 1.4_

- [x] 2.2 Verify agent count (expect 6 files)
  - _Requirements: 9.1_

---

## Phase 3: Migrate Commands

- [x] 3.1 Copy dev commands to `defaults/commands/dev/`
  - Copy `.opencode/command/dev:spec.md` -> `defaults/commands/dev/spec.md`
  - Copy `.opencode/command/dev:design.md` -> `defaults/commands/dev/design.md`
  - Copy `.opencode/command/dev:tasks.md` -> `defaults/commands/dev/tasks.md`
  - Copy `.opencode/command/dev:implement.md` -> `defaults/commands/dev/implement.md`
  - Copy `.opencode/command/dev:implement-all.md` -> `defaults/commands/dev/implement-all.md`
  - Copy `.opencode/command/dev:review.md` -> `defaults/commands/dev/review.md`
  - Copy `.opencode/command/dev:feature.md` -> `defaults/commands/dev/feature.md`
  - Copy `.opencode/command/dev:status.md` -> `defaults/commands/dev/status.md`
  - _Requirements: 2.1_

- [x] 3.2 Copy SDLC/Amazon document commands to `defaults/commands/sdlc/`
  - Copy `.opencode/command/amzn:prfaq.md` -> `defaults/commands/sdlc/prfaq.md`
  - Copy `.opencode/command/amzn:concept.md` -> `defaults/commands/sdlc/concept.md`
  - Copy `.opencode/command/amzn:persona.md` -> `defaults/commands/sdlc/persona.md`
  - Copy `.opencode/command/amzn:usecase.md` -> `defaults/commands/sdlc/usecase.md`
  - Copy `.opencode/command/amzn:hla.md` -> `defaults/commands/sdlc/hla.md`
  - Copy `.opencode/command/amzn:hld.md` -> `defaults/commands/sdlc/hld.md`
  - Copy `.opencode/command/amzn:lld.md` -> `defaults/commands/sdlc/lld.md`
  - Copy `.opencode/command/amzn:roadmap.md` -> `defaults/commands/sdlc/roadmap.md`
  - _Requirements: 2.1_

- [x] 3.3 Copy report commands to `defaults/commands/reports/`
  - Copy `.opencode/command/amzn:wbr.md` -> `defaults/commands/reports/wbr.md`
  - Copy `.opencode/command/amzn:mbr.md` -> `defaults/commands/reports/mbr.md`
  - Copy `.opencode/command/amzn:qbr.md` -> `defaults/commands/reports/qbr.md`
  - _Requirements: 2.1_

- [x] 3.4 Create `defaults/commands/roadmap/` and copy roadmap commands
  - Create directory `defaults/commands/roadmap/`
  - Copy `.opencode/command/roadmap:1-normalize-use-cases.md` -> `defaults/commands/roadmap/1-normalize-use-cases.md`
  - Copy `.opencode/command/roadmap:2-build-capability-map.md` -> `defaults/commands/roadmap/2-build-capability-map.md`
  - Copy `.opencode/command/roadmap:3-define-team-capacity.md` -> `defaults/commands/roadmap/3-define-team-capacity.md`
  - Copy `.opencode/command/roadmap:4-create-estimation-rubric.md` -> `defaults/commands/roadmap/4-create-estimation-rubric.md`
  - Copy `.opencode/command/roadmap:5-design-value-slices.md` -> `defaults/commands/roadmap/5-design-value-slices.md`
  - Copy `.opencode/command/roadmap:6-create-3-horizon-roadmap.md` -> `defaults/commands/roadmap/6-create-3-horizon-roadmap.md`
  - Copy `.opencode/command/roadmap:7-create-90-day-plan.md` -> `defaults/commands/roadmap/7-create-90-day-plan.md`
  - Copy `.opencode/command/roadmap:8-create-execution-board.md` -> `defaults/commands/roadmap/8-create-execution-board.md`
  - Copy `.opencode/command/roadmap:9-roadmap-audit.md` -> `defaults/commands/roadmap/9-roadmap-audit.md`
  - Copy `.opencode/command/complete-roadmap-workflow.md` -> `defaults/commands/roadmap/complete-workflow.md`
  - Copy `.opencode/command/update-roadmap-with-methodology-changes.md` -> `defaults/commands/roadmap/update-methodology.md`
  - _Requirements: 2.1_

- [x] 3.5 Copy workflow commands to `defaults/commands/workflow/`
  - Copy `.opencode/command/debug-fix-workflow.md` -> `defaults/commands/workflow/debug-fix.md`
  - _Requirements: 2.1_

- [x] 3.6 Verify command count (expect 31 files total)
  - _Requirements: 9.1_

---

## Phase 4: Migrate Skills

- [x] 4.1 Copy all skill directories, renaming SKILL.md to skill.md
  - Copy `.opencode/skill/amazon-concept/SKILL.md` -> `defaults/skills/amazon-concept/skill.md`
  - Copy `.opencode/skill/amazon-hla/SKILL.md` -> `defaults/skills/amazon-hla/skill.md`
  - Copy `.opencode/skill/amazon-hld/SKILL.md` -> `defaults/skills/amazon-hld/skill.md`
  - Copy `.opencode/skill/amazon-lld/SKILL.md` -> `defaults/skills/amazon-lld/skill.md`
  - Copy `.opencode/skill/amazon-persona/SKILL.md` -> `defaults/skills/amazon-persona/skill.md`
  - Copy `.opencode/skill/amazon-prfaq/SKILL.md` -> `defaults/skills/amazon-prfaq/skill.md`
  - Copy `.opencode/skill/amazon-use-case/SKILL.md` -> `defaults/skills/amazon-use-case/skill.md`
  - Copy `.opencode/skill/requirements-gathering/SKILL.md` -> `defaults/skills/requirements-gathering/skill.md`
  - Copy `.opencode/skill/task-breakdown/SKILL.md` -> `defaults/skills/task-breakdown/skill.md`
  - Copy `.opencode/skill/technical-design/SKILL.md` -> `defaults/skills/technical-design/skill.md`
  - _Requirements: 3.1, 3.2, 3.3, 3.4_

- [x] 4.2 Verify skill count (expect 10 directories)
  - _Requirements: 9.1_

---

## Phase 5: Plugins Directory

- [x] 5.1 Verify plugins directory structure
  - Confirm `defaults/plugins/` directory exists
  - No plugins to migrate (directory empty)
  - _Requirements: 4.1, 4.2, 4.3_

---

## Phase 6: Migrate Templates

- [x] 6.1 Copy existing templates from docs/product/templates/
  - Copy `docs/product/templates/epic.md` -> `defaults/templates/epic.md`
  - Copy `docs/product/templates/feature.md` -> `defaults/templates/feature.md`
  - Copy `docs/product/templates/mrd.md` -> `defaults/templates/mrd.md`
  - Copy `docs/product/templates/persona.md` -> `defaults/templates/persona.md`
  - Copy `docs/product/templates/prd.md` -> `defaults/templates/prd.md`
  - Copy `docs/product/templates/prfaq.md` -> `defaults/templates/prfaq.md`
  - Copy `docs/product/templates/roadmap.md` -> `defaults/templates/roadmap.md`
  - Copy `docs/product/templates/usecase.md` -> `defaults/templates/usecase.md`
  - _Requirements: 5.1, 5.2, 5.3, 5.4_

- [x] 6.2 Verify template count (expect 8 files)
  - _Requirements: 9.1_

---

## Phase 7: Migrate Documentation

- [x] 7.1 Create `defaults/docs/` directory and copy documentation
  - Create directory `defaults/docs/`
  - Copy `.opencode/docs/SPEC_DRIVEN_DEVELOPMENT.md` -> `defaults/docs/SPEC_DRIVEN_DEVELOPMENT.md`
  - Copy `.opencode/docs/GIT_COMMIT_GUIDELINES.md` -> `defaults/docs/GIT_COMMIT_GUIDELINES.md`
  - Copy `.opencode/docs/basic-memory-integration.md` -> `defaults/docs/basic-memory-integration.md`
  - _Requirements: 6.1, 6.2_

- [x] 7.2 Copy README
  - Copy `.opencode/README.md` -> `defaults/README.md`
  - _Requirements: 6.2_

---

## Phase 8: Configuration Updates

- [x] 8.1 Review and update base-config.json
  - Verify component paths point to `/root/.opencode/`
  - Verify MCP server configurations
  - _Requirements: 8.1, 8.2, 8.3_

- [x] 8.2 Verify Dockerfile copies defaults correctly
  - Check `docker/Dockerfile` copies all components to `/root/.opencode/`
  - _Requirements: 8.4_

---

## Phase 9: Verification

- [x] 9.1 Verify no placeholder files remain
  - Run: `find defaults/ -name "_placeholder*" -o -name ".gitkeep"`
  - Expect: No results
  - _Requirements: 7.3_

- [x] 9.2 Verify component counts
  - Agents: 6
  - Commands: 31
  - Skills: 10
  - Plugins: 0 (directory ready for future use)
  - Templates: 8
  - _Requirements: 9.1_

- [x] 9.3 Run Docker build
  - Run: `mage docker:build`
  - Expect: Success
  - _Requirements: 9.2_

- [x] 9.4 Test container
  - Start container and verify `/root/.opencode/` contains all components
  - _Requirements: 9.1_

---

## Checkpoint: Migration Complete

- [x] All components migrated
- [x] Docker build succeeds
- [x] Container verification passes
- [x] Ask user if any questions arise

---

## Summary

| Phase | Tasks | Status |
|-------|-------|--------|
| 1. Cleanup | 1 | Complete |
| 2. Agents | 2 | Complete |
| 3. Commands | 6 | Complete |
| 4. Skills | 2 | Complete |
| 5. Plugins | 1 | Complete |
| 6. Templates | 2 | Complete |
| 7. Docs | 2 | Complete |
| 8. Config | 2 | Complete |
| 9. Verify | 4 | Complete |
| **Total** | **22** | **22/22 Complete** |
