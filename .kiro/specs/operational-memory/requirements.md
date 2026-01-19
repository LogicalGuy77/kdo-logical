# Requirements Document

## Introduction

The Operational Memory feature implements a two-layer memory system that helps AI agents remember operational knowledge (gotchas, fixes, workarounds) across session compactions and share lessons with the team. This addresses the problem of auto-compactions losing hard-won operational knowledge, causing agents to repeatedly debug the same issues.

The system consists of:
1. **Session-scoped memory** - Ephemeral storage that survives compaction within a session
2. **Repo-scoped lessons** - Persistent, version-controlled knowledge shared with the team

### Relationship to basic-memory MCP Server

The basic-memory MCP server is a general-purpose knowledge graph tool that stores free-form Markdown notes with semantic patterns. While valuable for general knowledge management, our operational memory feature has specialized requirements that basic-memory doesn't address:

| Requirement | basic-memory | Operational Memory |
|-------------|--------------|-------------------|
| Session-scoped ephemeral storage | ❌ Persistent only | ✅ Session dies with session |
| Structured issue format | ❌ Free-form notes | ✅ symptom/rootCause/fixSteps |
| Budget limits (prevent context bloat) | ❌ Unlimited | ✅ 25 lessons, 6KB max |
| Promotion workflow (session → repo) | ❌ N/A | ✅ Explicit promotion |
| Auto-detection of known issues | ❌ Manual search | ✅ Pattern matching |
| Repo-scoped version control | ❌ User home directory | ✅ `.kdo/lessons-learned.md` |

The two systems are complementary: basic-memory for general knowledge graphs, operational memory for structured debugging knowledge with strict limits.

### Relationship to memories-with-lessons MCP Server

The [memories-with-lessons](https://github.com/T1nker-1220/memories-with-lessons-mcp-server) MCP server implements a lesson system for error tracking. While conceptually similar, our requirements differ:

| Feature | memories-with-lessons | Our Operational Memory |
|---------|----------------------|------------------------|
| Language | TypeScript/Node.js | Go (kdo is a Go project) |
| Session scoping | ❌ No session concept | ✅ Session-scoped ephemeral storage |
| Repo-scoped storage | ❌ User home directory | ✅ `.kdo/lessons-learned.md` in repo |
| Budget limits | ❌ Unlimited (file splitting) | ✅ 25 lessons, 6KB max |
| Version control | ❌ JSON files | ✅ Markdown in git |
| CLI integration | ❌ MCP only | ✅ `kdo lesson` commands |
| Promotion workflow | ❌ N/A | ✅ Session → Repo promotion |

Our implementation must be in Go to integrate with the existing kdo codebase and follow the established MCP server patterns in `internal/mcp/`. The operational memory tools will be exposed through the existing `kdo mcp serve` command alongside the current Mage build tools.

### Why Not Use basic-memory for Repo-Scoped Lessons?

While basic-memory supports custom project paths, it's not suitable for repo-scoped lessons because:

1. **Database location** - SQLite index stored in `~/.basic-memory/`, not version-controlled
2. **No budget limits** - No mechanism to limit lessons and prevent context bloat
3. **Python dependency** - Requires `uvx` and Python runtime vs Go-native
4. **Format mismatch** - Free-form Markdown vs structured issue format

The repo-scoped lessons (`.kdo/lessons-learned.md`) must be:
- Self-contained Markdown (no external index)
- Version-controlled in git
- Budget-limited (25 lessons, 6KB max)
- Parseable without external dependencies

basic-memory remains valuable for general knowledge management but is complementary to, not a replacement for, operational memory.

## Glossary

- **Session_Memory**: Ephemeral storage for operational issues discovered during a single session, stored at `~/.local/state/kdo/operational-memory/<repoKey>/<sessionID>.json`
- **Repo_Lessons**: Persistent, version-controlled lessons stored in `.kdo/lessons-learned.md` within the repository
- **Issue**: A structured record of a problem encountered, including symptom, root cause, and fix steps
- **Lesson**: A promoted issue that has been validated as valuable for the team
- **RepoKey**: SHA256 hash (first 16 characters) of the worktree directory path
- **SessionID**: Unique identifier for the current session
- **MCP_Server**: Model Context Protocol server that exposes tools to AI agents
- **CLI**: Command-line interface for human interaction with the memory system

## Requirements

### Requirement 1: Session Memory Storage

**User Story:** As an AI agent, I want to store operational issues discovered during a session, so that I can recall them after compaction events.

#### Acceptance Criteria

1. WHEN an issue is remembered, THE Session_Memory SHALL store it at `~/.local/state/kdo/operational-memory/<repoKey>/<sessionID>.json`
2. WHEN the RepoKey is computed, THE Session_Memory SHALL use the first 16 characters of the SHA256 hash of the worktree directory path
3. WHEN an issue is stored, THE Session_Memory SHALL validate that the title does not exceed 200 characters
4. WHEN an issue is stored, THE Session_Memory SHALL validate that the symptom does not exceed 500 characters
5. WHEN an issue is stored, THE Session_Memory SHALL validate that the rootCause does not exceed 300 characters
6. WHEN an issue is stored, THE Session_Memory SHALL validate that fixSteps contains at most 6 items, each not exceeding 200 characters
7. WHEN an issue is stored, THE Session_Memory SHALL validate that files contains at most 10 paths
8. WHEN an issue is stored, THE Session_Memory SHALL validate that commands contains at most 5 items, each not exceeding 200 characters
9. WHEN the session memory reaches 15 issues, THE Session_Memory SHALL reject new issues until existing ones are removed
10. IF an issue with the same title already exists, THEN THE Session_Memory SHALL update the existing issue rather than create a duplicate

### Requirement 2: Session Memory Retrieval

**User Story:** As an AI agent, I want to list and search stored issues, so that I can recall relevant operational knowledge.

#### Acceptance Criteria

1. WHEN issues are listed, THE Session_Memory SHALL return all issues for the current session
2. WHEN issues are listed, THE Session_Memory SHALL include title, symptom, rootCause, fixSteps, files, and commands for each issue
3. WHEN an issue is forgotten, THE Session_Memory SHALL remove it from storage
4. WHEN the session ends, THE Session_Memory SHALL retain issues until explicitly cleaned or the session file is deleted

### Requirement 3: Issue Detection

**User Story:** As an AI agent, I want to automatically detect when I'm encountering a previously seen issue, so that I can apply known fixes immediately.

#### Acceptance Criteria

1. WHEN detecting issues, THE Session_Memory SHALL search both session memory and repo lessons
2. WHEN a match is found, THE Session_Memory SHALL return the matching issue with its fix steps
3. WHEN searching, THE Session_Memory SHALL match against title, symptom, files, and commands fields
4. WHEN multiple matches are found, THE Session_Memory SHALL return all matches ranked by relevance

### Requirement 4: Repo Lessons Storage

**User Story:** As a developer, I want to persist valuable lessons in the repository, so that the team can benefit from shared operational knowledge.

#### Acceptance Criteria

1. WHEN a lesson is added, THE Repo_Lessons SHALL store it in `.kdo/lessons-learned.md`
2. WHEN a lesson is added, THE Repo_Lessons SHALL format it as Markdown with Symptom, Root Cause, Fix, and Files sections
3. WHEN the repo reaches 25 lessons, THE Repo_Lessons SHALL reject new lessons until existing ones are removed
4. WHEN a lesson is added, THE Repo_Lessons SHALL validate that the total file size does not exceed 6KB
5. WHEN a lesson is added, THE Repo_Lessons SHALL validate that the lesson content does not exceed approximately 200 words
6. IF a lesson with the same title already exists, THEN THE Repo_Lessons SHALL return an error indicating the duplicate

### Requirement 5: Lesson Promotion

**User Story:** As a developer, I want to promote session issues to repo lessons, so that valuable knowledge is preserved for the team.

#### Acceptance Criteria

1. WHEN a session issue is promoted, THE Repo_Lessons SHALL create a new lesson from the issue data
2. WHEN promoting, THE Repo_Lessons SHALL preserve all fields from the original issue
3. WHEN promotion succeeds, THE Session_Memory SHALL optionally remove the original issue
4. IF the repo lesson limit is reached, THEN THE Repo_Lessons SHALL return an error with the current count

### Requirement 6: Repo Lessons Retrieval

**User Story:** As an AI agent, I want to check repo lessons when starting work, so that I can apply team knowledge immediately.

#### Acceptance Criteria

1. WHEN lessons are listed, THE Repo_Lessons SHALL return all lessons from `.kdo/lessons-learned.md`
2. WHEN lessons are checked, THE Repo_Lessons SHALL return statistics including count, total size, and remaining capacity
3. WHEN a lesson is removed, THE Repo_Lessons SHALL delete it from the file and reformat the remaining content

### Requirement 7: CLI Commands

**User Story:** As a developer, I want CLI commands to manage lessons, so that I can interact with the memory system without using AI tools.

#### Acceptance Criteria

1. WHEN `kdo lesson` is run without arguments, THE CLI SHALL list session issues and offer to promote them interactively
2. WHEN `kdo lesson save <title>` is run, THE CLI SHALL promote the specified session issue to repo lessons
3. WHEN `kdo lesson add` is run, THE CLI SHALL prompt for lesson details and add it directly to repo lessons
4. WHEN `kdo lesson list` is run, THE CLI SHALL display all repo lessons with their titles and summaries
5. WHEN `kdo lesson remove <title>` is run, THE CLI SHALL remove the specified lesson from repo lessons
6. WHEN `kdo lesson check` is run, THE CLI SHALL validate the lessons file and display statistics

### Requirement 8: MCP Tool Integration

**User Story:** As an AI agent, I want MCP tools to interact with the memory system, so that I can remember and recall operational knowledge programmatically.

#### Acceptance Criteria

1. THE MCP_Server SHALL expose a `remember_issue` tool that stores an issue in session memory
2. THE MCP_Server SHALL expose a `list_issues` tool that returns all session issues
3. THE MCP_Server SHALL expose a `forget_issue` tool that removes an issue from session memory
4. THE MCP_Server SHALL expose a `detect_issues` tool that searches for matching issues
5. THE MCP_Server SHALL expose an `add_lesson` tool that adds a lesson directly to repo lessons
6. THE MCP_Server SHALL expose a `promote_lesson` tool that promotes a session issue to repo lessons
7. THE MCP_Server SHALL expose a `list_lessons` tool that returns all repo lessons
8. THE MCP_Server SHALL expose a `remove_lesson` tool that removes a lesson from repo lessons
9. THE MCP_Server SHALL expose a `check_lessons` tool that validates and returns statistics
10. WHEN the MCP server starts, THE MCP_Server SHALL register all operational memory tools alongside existing Mage build tools
11. THE MCP_Server SHALL follow the existing tool registration patterns in `internal/mcp/tools.go`

### Requirement 11: MCP Server Configuration for Memory Tools

**User Story:** As an AI agent, I want the MCP server to automatically configure memory tools when started, so that I can use operational memory without manual configuration.

#### Acceptance Criteria

1. WHEN `kdo mcp serve` is run, THE CLI SHALL auto-detect the current working directory as the worktree path
2. WHEN `kdo mcp serve` is run, THE CLI SHALL generate a unique session ID if not provided via `--session-id` flag
3. WHEN `kdo mcp serve --session-id <id>` is run, THE CLI SHALL use the provided session ID
4. WHEN `kdo mcp serve --worktree <path>` is run, THE CLI SHALL use the provided worktree path instead of auto-detecting
5. WHEN the MCP server starts with valid worktree path and session ID, THE MCP_Server SHALL register all memory tools
6. WHEN the MCP server starts, THE CLI SHALL log the session ID being used (in verbose mode)
7. THE session ID generation SHALL use a UUID v4 format to ensure uniqueness across sessions

### Requirement 9: Data Validation

**User Story:** As a system administrator, I want robust data validation, so that the memory system remains consistent and within size limits.

#### Acceptance Criteria

1. WHEN parsing the lessons file, THE Repo_Lessons SHALL handle malformed Markdown gracefully
2. WHEN parsing session memory, THE Session_Memory SHALL handle malformed JSON gracefully
3. IF validation fails, THEN THE system SHALL return descriptive error messages indicating the specific violation
4. WHEN writing files, THE system SHALL use atomic writes to prevent corruption

### Requirement 10: Serialization Round-Trip

**User Story:** As a developer, I want data to be preserved exactly through save/load cycles, so that no information is lost.

#### Acceptance Criteria

1. FOR ALL valid Issue objects, serializing to JSON then deserializing SHALL produce an equivalent object
2. FOR ALL valid Lesson objects, formatting to Markdown then parsing SHALL produce an equivalent object
3. THE Session_Memory SHALL preserve all fields exactly through JSON serialization
4. THE Repo_Lessons SHALL preserve all fields exactly through Markdown formatting
