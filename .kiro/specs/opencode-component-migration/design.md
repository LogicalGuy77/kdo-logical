# Design Document: OpenCode Component Migration

## Overview

This design describes a straightforward file migration from `.opencode/` to `defaults/`. The existing components are fully functional and require no redesign - only relocation and minor organizational adjustments.

### Design Principles

1. **Copy, Don't Rewrite**: Preserve existing component content exactly as-is
2. **Organize by Convention**: Structure `defaults/` to match architecture specification
3. **Minimal Transformation**: Only change what's absolutely necessary (file names, paths)
4. **Verify After Migration**: Confirm components work in container context

### Scope

| Component Type | Source | Target | Count |
|----------------|--------|--------|-------|
| Agents | `.opencode/agent/*.md` | `defaults/agents/*.md` | 6 |
| Commands | `.opencode/command/*.md` | `defaults/commands/**/*.md` | 31 |
| Skills | `.opencode/skill/*/SKILL.md` | `defaults/skills/*/skill.md` | 10 |
| Plugins | `.opencode/plugin/*.js` | `defaults/plugins/*.js` | 0 |
| Templates | `docs/product/templates/*.md` | `defaults/templates/*.md` | 8 |
| Docs | `.opencode/docs/*.md` | `defaults/docs/*.md` | 3 |

## Architecture

### Source Structure (Existing)

```
.opencode/
├── agent/
│   ├── requirements.md
│   ├── architect.md
│   ├── implementer.md
│   ├── reviewer.md
│   ├── amazon-roadmap.md
│   └── amazon-program-manager.md
├── command/
│   ├── dev:spec.md
│   ├── dev:design.md
│   ├── dev:tasks.md
│   ├── dev:implement.md
│   ├── dev:implement-all.md
│   ├── dev:review.md
│   ├── dev:feature.md
│   ├── dev:status.md
│   ├── amzn:prfaq.md
│   ├── amzn:concept.md
│   ├── amzn:persona.md
│   ├── amzn:usecase.md
│   ├── amzn:hla.md
│   ├── amzn:hld.md
│   ├── amzn:lld.md
│   ├── amzn:roadmap.md
│   ├── amzn:wbr.md
│   ├── amzn:mbr.md
│   ├── amzn:qbr.md
│   ├── roadmap:1-normalize-use-cases.md
│   ├── roadmap:2-build-capability-map.md
│   ├── roadmap:3-define-team-capacity.md
│   ├── roadmap:4-create-estimation-rubric.md
│   ├── roadmap:5-design-value-slices.md
│   ├── roadmap:6-create-3-horizon-roadmap.md
│   ├── roadmap:7-create-90-day-plan.md
│   ├── roadmap:8-create-execution-board.md
│   ├── roadmap:9-roadmap-audit.md
│   ├── complete-roadmap-workflow.md
│   ├── update-roadmap-with-methodology-changes.md
│   └── debug-fix-workflow.md
├── skill/
│   ├── amazon-concept/SKILL.md
│   ├── amazon-hla/SKILL.md
│   ├── amazon-hld/SKILL.md
│   ├── amazon-lld/SKILL.md
│   ├── amazon-persona/SKILL.md
│   ├── amazon-prfaq/SKILL.md
│   ├── amazon-use-case/SKILL.md
│   ├── requirements-gathering/SKILL.md
│   ├── task-breakdown/SKILL.md
│   └── technical-design/SKILL.md
├── plugin/
│   └── .gitkeep
├── docs/
│   ├── SPEC_DRIVEN_DEVELOPMENT.md
│   ├── GIT_COMMIT_GUIDELINES.md
│   └── basic-memory-integration.md
└── README.md
```

### Target Structure (After Migration)

```
defaults/
├── agents/
│   ├── requirements.md
│   ├── architect.md
│   ├── implementer.md
│   ├── reviewer.md
│   ├── amazon-roadmap.md
│   └── amazon-program-manager.md
├── commands/
│   ├── dev/
│   │   ├── spec.md
│   │   ├── design.md
│   │   ├── tasks.md
│   │   ├── implement.md
│   │   ├── implement-all.md
│   │   ├── review.md
│   │   ├── feature.md
│   │   └── status.md
│   ├── sdlc/
│   │   ├── prfaq.md
│   │   ├── concept.md
│   │   ├── persona.md
│   │   ├── usecase.md
│   │   ├── hla.md
│   │   ├── hld.md
│   │   ├── lld.md
│   │   └── roadmap.md
│   ├── reports/
│   │   ├── wbr.md
│   │   ├── mbr.md
│   │   └── qbr.md
│   ├── workflow/
│   │   └── debug-fix.md
│   └── roadmap/
│       ├── 1-normalize-use-cases.md
│       ├── 2-build-capability-map.md
│       ├── 3-define-team-capacity.md
│       ├── 4-create-estimation-rubric.md
│       ├── 5-design-value-slices.md
│       ├── 6-create-3-horizon-roadmap.md
│       ├── 7-create-90-day-plan.md
│       ├── 8-create-execution-board.md
│       ├── 9-roadmap-audit.md
│       ├── complete-workflow.md
│       └── update-methodology.md
├── skills/
│   ├── amazon-concept/skill.md
│   ├── amazon-hla/skill.md
│   ├── amazon-hld/skill.md
│   ├── amazon-lld/skill.md
│   ├── amazon-persona/skill.md
│   ├── amazon-prfaq/skill.md
│   ├── amazon-use-case/skill.md
│   ├── requirements-gathering/skill.md
│   ├── task-breakdown/skill.md
│   └── technical-design/skill.md
├── plugins/
│   └── .gitkeep
├── templates/
│   ├── epic.md
│   ├── feature.md
│   ├── mrd.md
│   ├── persona.md
│   ├── prd.md
│   ├── prfaq.md
│   ├── roadmap.md
│   └── usecase.md
├── docs/
│   ├── SPEC_DRIVEN_DEVELOPMENT.md
│   ├── GIT_COMMIT_GUIDELINES.md
│   └── basic-memory-integration.md
├── base-config.json
└── README.md
```

## Migration Strategy

### Phase 1: Clean Target Directory

Remove all placeholder files from `defaults/`:
- `defaults/agents/_placeholder.md`
- `defaults/commands/sdlc/_placeholder.md`
- `defaults/commands/*/.gitkeep`
- `defaults/skills/_placeholder/`
- `defaults/plugins/.gitkeep`
- `defaults/templates/.gitkeep`

### Phase 2: Copy Agents (Direct Copy)

```bash
cp .opencode/agent/*.md defaults/agents/
```

No modifications needed - files are already in correct format.

### Phase 3: Copy and Organize Commands

Commands need to be organized by pillar. The filename prefix becomes the subdirectory:

| Source Pattern | Target Directory |
|----------------|------------------|
| `dev:*.md` | `defaults/commands/dev/` (remove `dev:` prefix) |
| `amzn:*.md` (documents) | `defaults/commands/sdlc/` (remove `amzn:` prefix) |
| `amzn:*br.md` (reports) | `defaults/commands/reports/` (remove `amzn:` prefix) |
| `roadmap:*.md` | `defaults/commands/roadmap/` (remove `roadmap:` prefix) |
| `*-workflow.md` | `defaults/commands/workflow/` |

**Alternative**: Keep flat structure with original names if OpenCode supports it. Verify OpenCode's command discovery mechanism before reorganizing.

### Phase 4: Copy Skills (Rename SKILL.md to skill.md)

```bash
for skill in .opencode/skill/*/; do
  name=$(basename "$skill")
  mkdir -p "defaults/skills/$name"
  cp "$skill/SKILL.md" "defaults/skills/$name/skill.md"
done
```

### Phase 5: Plugins (None)

No plugins to migrate. The `defaults/plugins/` directory remains empty (with `.gitkeep` for version control).

### Phase 6: Copy Templates

Templates are currently in `docs/product/templates/`. Copy to `defaults/templates/`:

```bash
cp docs/product/templates/*.md defaults/templates/
```

### Phase 7: Copy Documentation

```bash
cp .opencode/docs/*.md defaults/docs/
cp .opencode/README.md defaults/README.md
```

### Phase 8: Update base-config.json

Ensure `defaults/base-config.json` points to correct paths:

```json
{
  "components": {
    "agents": "/root/.opencode/agents",
    "commands": "/root/.opencode/commands",
    "skills": "/root/.opencode/skills",
    "plugins": "/root/.opencode/plugins",
    "templates": "/root/.opencode/templates"
  }
}
```

### Phase 9: Update Dockerfile

Ensure `docker/Dockerfile` copies defaults correctly:

```dockerfile
# Copy all OpenCode components to /root/.opencode/
COPY defaults/ /root/.opencode/
```

## Correctness Properties

### Property 1: Component Count Preservation

*For any* component type (agents, commands, skills, plugins), the count in `defaults/` after migration SHALL equal or exceed the count in `.opencode/`.

**Validates: Requirements 1, 2, 3, 4**

### Property 2: Content Preservation

*For any* migrated file, the content (excluding path references) SHALL be identical to the source file.

**Validates: Requirements 1.3, 2.3, 3.4, 4.3**

### Property 3: No Placeholders Remain

*For any* file in `defaults/`, the filename SHALL NOT contain `_placeholder` or be named `.gitkeep`.

**Validates: Requirement 7**

### Property 4: Skill Naming Convention

*For any* skill directory in `defaults/skills/`, the skill file SHALL be named `skill.md` (lowercase).

**Validates: Requirement 3.2**

### Property 5: Command Discoverability

*For any* command file in `defaults/commands/`, OpenCode SHALL be able to discover and invoke the command by its slash-command name.

**Validates: Requirements 2, 9.3**

### Property 6: Agent Invocability

*For any* agent file in `defaults/agents/`, OpenCode SHALL be able to load and invoke the agent by name.

**Validates: Requirements 1, 9.4**

### Property 7: Skill Loading

*For any* skill referenced by a command or agent, the skill SHALL be loadable from `defaults/skills/`.

**Validates: Requirements 3, 9.5**

### Property 8: Docker Build Success

*For any* valid migration state, `mage docker:build` SHALL complete successfully.

**Validates: Requirement 9.2**

### Property 9: Path Reference Validity

*For any* path reference in migrated files, the referenced file SHALL exist at the specified path in the container context.

**Validates: Requirement 8**

### Property 10: Template Availability

*For any* template referenced by a skill or command, the template file SHALL exist in `defaults/templates/`.

**Validates: Requirement 5**

## Testing Strategy

### Manual Verification

1. **File Count Check**: Verify component counts match expectations
2. **Docker Build**: Run `mage docker:build` and confirm success
3. **Container Inspection**: Start container and verify `/root/.opencode/` contents
4. **Command Test**: Invoke a sample command (e.g., `/dev/spec test`) in container
5. **Agent Test**: Invoke a sample agent in container

### Automated Verification (Optional)

Add a Mage target `mage verify:migration` that:
1. Counts files in `defaults/` subdirectories
2. Checks for placeholder files
3. Validates skill file naming
4. Runs Docker build

## Risks and Mitigations

### Risk 1: OpenCode Command Discovery

**Risk**: OpenCode may not discover commands in subdirectories.
**Mitigation**: Test command discovery before reorganizing. If subdirectories don't work, keep flat structure.

### Risk 2: Path Reference Breakage

**Risk**: Skills reference `docs/templates/` which won't exist in container.
**Mitigation**: Update skill files to use container-relative paths or copy templates to expected location.



## Timeline

| Phase | Duration | Effort |
|-------|----------|--------|
| Phase 1: Clean placeholders | 5 min | Trivial |
| Phase 2: Copy agents | 5 min | Trivial |
| Phase 3: Copy commands | 15 min | Low |
| Phase 4: Copy skills | 10 min | Low |
| Phase 5: Plugins (none) | 0 min | N/A |
| Phase 6: Copy templates | 5 min | Trivial |
| Phase 7: Copy docs | 5 min | Trivial |
| Phase 8: Update config | 10 min | Low |
| Phase 9: Update Dockerfile | 5 min | Low |
| Verification | 30 min | Medium |
| **Total** | **~1.5 hours** | **Low** |

## Decision Log

| Decision | Rationale |
|----------|-----------|
| Copy without modification | Components are already functional; no need to rewrite |
| Organize commands by pillar | Matches architecture specification; improves discoverability |
| Rename SKILL.md to skill.md | Consistency with lowercase conventions |
| Keep original content | Minimizes risk of breaking working components |
