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
  - Delete `defaults/agent/_placeholder.md`
  - Delete `defaults/command/sdlc/_placeholder.md`
  - Delete `defaults/command/dev/.gitkeep`
  - Delete `defaults/command/reports/.gitkeep`
  - Delete `defaults/skill/_placeholder/` directory
  - Delete `defaults/templates/.gitkeep`
  - _Requirements: 7.1, 7.2, 7.3_

---

## Phase 2: Migrate Agents

- [x] 2.1 Copy all agent files from `.opencode/agent/` to `defaults/agent/`
  - Copy `requirements-analyst.md`
  - Copy `software-architect.md`
  - Copy `implementer.md`
  - Copy `reviewer.md`
  - Copy `roadmap.md`
  - Copy `product-strategist.md`
  - Copy `program-manager.md`
  - _Requirements: 1.1, 1.2, 1.3, 1.4_

- [x] 2.2 Verify agent count (expect 7 files)
  - _Requirements: 9.1_

---

## Phase 3: Migrate Commands

- [x] 3.1 Copy dev commands to `defaults/command/dev/`
  - Copy `spec.md`
  - Copy `design.md`
  - Copy `tasks.md`
  - Copy `implement.md`
  - Copy `implement-all.md`
  - Copy `review.md`
  - Copy `feature.md`
  - Copy `status.md`
  - _Requirements: 2.1_

- [x] 3.2 Copy SDLC commands to `defaults/command/sdlc/`
  - Copy `prfaq.md`
  - Copy `concept.md`
  - Copy `persona.md`
  - Copy `usecase.md`
  - Copy `hla.md`
  - Copy `hld.md`
  - Copy `lld.md`
  - Copy `mrd.md`
  - Copy `prd.md`
  - Copy `backlog.md`
  - Copy `roadmap.md`
  - _Requirements: 2.1_

- [x] 3.3 Copy report commands to `defaults/command/reports/`
  - Copy `wbr.md`
  - Copy `mbr.md`
  - Copy `qbr.md`
  - _Requirements: 2.1_

- [x] 3.4 Verify command count (expect 22 files total)
  - _Requirements: 9.1_

---

## Phase 4: Migrate Skills

- [x] 4.1 Copy all skill directories, renaming SKILL.md to skill.md
  - Copy `concept/SKILL.md` -> `defaults/skill/concept/skill.md`
  - Copy `hla/SKILL.md` -> `defaults/skill/hla/skill.md`
  - Copy `hld/SKILL.md` -> `defaults/skill/hld/skill.md`
  - Copy `lld/SKILL.md` -> `defaults/skill/lld/skill.md`
  - Copy `persona/SKILL.md` -> `defaults/skill/persona/skill.md`
  - Copy `prfaq/SKILL.md` -> `defaults/skill/prfaq/skill.md`
  - Copy `use-case/SKILL.md` -> `defaults/skill/use-case/skill.md`
  - Copy `requirements-gathering/SKILL.md` -> `defaults/skill/requirements-gathering/skill.md`
  - Copy `task-breakdown/SKILL.md` -> `defaults/skill/task-breakdown/skill.md`
  - Copy `technical-design/SKILL.md` -> `defaults/skill/technical-design/skill.md`
  - _Requirements: 3.1, 3.2, 3.3, 3.4_

- [x] 4.2 Verify skill count (expect 10 directories)
  - _Requirements: 9.1_

---

## Phase 5: Migrate Templates

- [x] 5.1 Copy existing templates from docs/product/templates/
  - Copy `docs/product/templates/epic.md` -> `defaults/templates/epic.md`
  - Copy `docs/product/templates/feature.md` -> `defaults/templates/feature.md`
  - Copy `docs/product/templates/mrd.md` -> `defaults/templates/mrd.md`
  - Copy `docs/product/templates/persona.md` -> `defaults/templates/persona.md`
  - Copy `docs/product/templates/prd.md` -> `defaults/templates/prd.md`
  - Copy `docs/product/templates/prfaq.md` -> `defaults/templates/prfaq.md`
  - Copy `docs/product/templates/roadmap.md` -> `defaults/templates/roadmap.md`
  - Copy `docs/product/templates/usecase.md` -> `defaults/templates/usecase.md`
  - _Requirements: 5.1, 5.2, 5.3_

- [x] 5.2 Verify template count (expect 8 files)
  - _Requirements: 9.1_

---

## Phase 6: Migrate Documentation

- [x] 6.1 Create `defaults/docs/` directory and copy documentation
  - Create directory `defaults/docs/`
  - Copy `GIT_COMMIT_GUIDELINES.md` -> `defaults/docs/GIT_COMMIT_GUIDELINES.md`
  - _Requirements: 6.1, 6.2_

- [x] 6.2 Copy README
  - Copy `.opencode/README.md` -> `defaults/README.md`
  - _Requirements: 6.2_

---

## Phase 7: Configuration Updates

- [x] 7.1 Review and update opencode.json
  - Verify component paths point to `/root/.opencode/`
  - Verify MCP server configurations
  - _Requirements: 8.1, 8.2, 8.3_

- [x] 7.2 Verify Dockerfile copies defaults correctly
  - Check `docker/Dockerfile` copies all components to `/root/.opencode/`
  - _Requirements: 8.4_

---

## Phase 8: Verification

- [x] 8.1 Verify no placeholder files remain
  - Run: `find defaults/ -name "_placeholder*" -o -name ".gitkeep"`
  - Expect: No results
  - _Requirements: 7.3_

- [x] 8.2 Verify component counts
  - Agents: 7
  - Commands: 22
  - Skills: 10
  - Templates: 8
  - _Requirements: 9.1_

- [x] 8.3 Run Docker build
  - Run: `mage docker:buildProd`
  - Expect: Success
  - _Requirements: 9.2_

- [x] 8.4 Test container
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
| 3. Commands | 4 | Complete |
| 4. Skills | 2 | Complete |
| 5. Templates | 2 | Complete |
| 6. Docs | 2 | Complete |
| 7. Config | 2 | Complete |
| 8. Verify | 4 | Complete |
| **Total** | **19** | **19/19 Complete** |
