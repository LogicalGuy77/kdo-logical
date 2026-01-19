# Design Document: Operational Memory

## Overview

The Operational Memory feature implements a two-layer memory system for AI agents to remember operational knowledge (gotchas, fixes, workarounds) across session compactions and share lessons with the team.

### Architecture Summary

```
┌─────────────────────────────────────────────────────────────┐
│                     MEMORY HIERARCHY                        │
├─────────────────────────────────────────────────────────────┤
│                                                             │
│  SESSION-SCOPED (ephemeral)                                 │
│  └── ~/.local/state/kdo/operational-memory/<repoKey>/       │
│      └── <sessionID>.json                                   │
│      • Dies with session                                    │
│      • Auto-injected on compaction                          │
│      • Tools: remember_issue, list_issues, forget_issue     │
│                                                             │
│          ↓ promote_lesson (explicit promotion)              │
│                                                             │
│  REPO-SCOPED (persistent, version-controlled)               │
│  └── .kdo/lessons-learned.md                                │
│      • Persists in git                                      │
│      • Shared with team                                     │
│      • Tools: add_lesson, list_lessons, remove_lesson       │
│                                                             │
└─────────────────────────────────────────────────────────────┘
```

### Design Goals

1. **Survive compaction** - Session memory persists through context window compaction
2. **Team sharing** - Repo lessons are version-controlled and shared via git
3. **Context budget** - Strict limits prevent context bloat (15 session issues, 25 repo lessons)
4. **Native Go** - Integrates with existing kdo MCP server patterns
5. **CLI + MCP** - Both human and AI agent interfaces

## Architecture

### Component Diagram

```
┌─────────────────────────────────────────────────────────────────┐
│                         kdo CLI                                  │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────────────────┐  │
│  │ kdo lesson  │  │ kdo mcp     │  │ Other commands          │  │
│  │ (human CLI) │  │ serve       │  │ (start, stop, etc.)     │  │
│  └──────┬──────┘  └──────┬──────┘  └─────────────────────────┘  │
│         │                │                                       │
└─────────┼────────────────┼───────────────────────────────────────┘
          │                │
          ▼                ▼
┌─────────────────────────────────────────────────────────────────┐
│                    internal/memory                               │
│  ┌─────────────────────┐  ┌─────────────────────────────────┐   │
│  │   SessionStore      │  │   LessonStore                   │   │
│  │   (session.go)      │  │   (lesson.go)                   │   │
│  ├─────────────────────┤  ├─────────────────────────────────┤   │
│  │ • Remember(issue)   │  │ • Add(lesson)                   │   │
│  │ • List() []Issue    │  │ • List() []Lesson               │   │
│  │ • Forget(title)     │  │ • Remove(title)                 │   │
│  │ • Detect(query)     │  │ • Check() Stats                 │   │
│  │ • Promote(title)    │  │ • Parse(markdown)               │   │
│  └──────────┬──────────┘  └──────────┬──────────────────────┘   │
│             │                        │                           │
│             ▼                        ▼                           │
│  ┌─────────────────────┐  ┌─────────────────────────────────┐   │
│  │ JSON File Storage   │  │ Markdown File Storage           │   │
│  │ ~/.local/state/kdo/ │  │ .kdo/lessons-learned.md         │   │
│  │ operational-memory/ │  │                                 │   │
│  └─────────────────────┘  └─────────────────────────────────┘   │
└─────────────────────────────────────────────────────────────────┘
          │                        │
          ▼                        ▼
┌─────────────────────────────────────────────────────────────────┐
│                    internal/mcp                                  │
│  ┌─────────────────────────────────────────────────────────┐    │
│  │   Memory Tools (memory_tools.go)                        │    │
│  ├─────────────────────────────────────────────────────────┤    │
│  │ • remember_issue    • add_lesson                        │    │
│  │ • list_issues       • promote_lesson                    │    │
│  │ • forget_issue      • list_lessons                      │    │
│  │ • detect_issues     • remove_lesson                     │    │
│  │                     • check_lessons                     │    │
│  └─────────────────────────────────────────────────────────┘    │
└─────────────────────────────────────────────────────────────────┘
```

### Package Structure

```
internal/
├── memory/                    # Domain layer (entities + use cases)
│   ├── issue.go              # Issue entity and validation
│   ├── lesson.go             # Lesson entity and validation
│   ├── session_store.go      # Session memory storage
│   ├── lesson_store.go       # Repo lesson storage
│   ├── detector.go           # Issue detection/matching
│   ├── markdown.go           # Markdown parser/formatter
│   └── limits.go             # Budget limit constants
├── mcp/
│   ├── memory_tools.go       # MCP tool definitions for memory
│   └── memory_handlers.go    # MCP tool handlers
cmd/kdo/
└── lesson.go                 # CLI commands for lessons
```

## Components and Interfaces

### Issue Entity

```go
// Issue represents an operational issue discovered during a session.
type Issue struct {
    Title     string   `json:"title"`
    Symptom   string   `json:"symptom"`
    RootCause string   `json:"rootCause"`
    FixSteps  []string `json:"fixSteps"`
    Files     []string `json:"files"`
    Commands  []string `json:"commands"`
    CreatedAt time.Time `json:"createdAt"`
    UpdatedAt time.Time `json:"updatedAt"`
}

// Validate checks all field constraints.
func (i *Issue) Validate() error
```

### Lesson Entity

```go
// Lesson represents a promoted issue stored in the repo.
type Lesson struct {
    Title     string   
    Symptom   string   
    RootCause string   
    Fix       []string // Renamed from FixSteps for Markdown clarity
    Files     []string 
}

// Validate checks all field constraints.
func (l *Lesson) Validate() error

// ToMarkdown formats the lesson as Markdown.
func (l *Lesson) ToMarkdown() string

// FromMarkdown parses a lesson from Markdown.
func FromMarkdown(section string) (*Lesson, error)
```

### SessionStore Interface

```go
// SessionStore manages ephemeral session memory.
type SessionStore interface {
    // Remember stores an issue in session memory.
    Remember(issue Issue) error
    
    // List returns all issues in the current session.
    List() ([]Issue, error)
    
    // Forget removes an issue by title.
    Forget(title string) error
    
    // Detect searches for matching issues across session and repo.
    Detect(query string) ([]Issue, error)
    
    // Promote moves a session issue to repo lessons.
    Promote(title string, lessonStore LessonStore) error
    
    // Count returns the current number of issues.
    Count() (int, error)
}
```

### LessonStore Interface

```go
// LessonStore manages persistent repo lessons.
type LessonStore interface {
    // Add creates a new lesson in the repo.
    Add(lesson Lesson) error
    
    // List returns all lessons from the repo.
    List() ([]Lesson, error)
    
    // Remove deletes a lesson by title.
    Remove(title string) error
    
    // Check validates the lessons file and returns stats.
    Check() (Stats, error)
    
    // Find searches lessons by query.
    Find(query string) ([]Lesson, error)
}

// Stats contains lesson file statistics.
type Stats struct {
    Count         int
    TotalSize     int
    RemainingSlots int
    RemainingBytes int
}
```

### MCP Tool Definitions

```go
// GetMemoryToolDefinitions returns MCP tool definitions for operational memory.
func GetMemoryToolDefinitions() []ToolDefinition {
    return []ToolDefinition{
        {
            Name:        "remember_issue",
            Description: "Store an operational issue in session memory",
            Parameters: []ParameterDef{
                {Name: "title", Type: "string", Required: true},
                {Name: "symptom", Type: "string", Required: true},
                {Name: "rootCause", Type: "string", Required: true},
                {Name: "fixSteps", Type: "array", Required: true},
                {Name: "files", Type: "array", Required: false},
                {Name: "commands", Type: "array", Required: false},
            },
        },
        {
            Name:        "list_issues",
            Description: "List all issues in the current session",
        },
        {
            Name:        "forget_issue",
            Description: "Remove an issue from session memory",
            Parameters: []ParameterDef{
                {Name: "title", Type: "string", Required: true},
            },
        },
        {
            Name:        "detect_issues",
            Description: "Search for matching issues in session and repo",
            Parameters: []ParameterDef{
                {Name: "query", Type: "string", Required: true},
            },
        },
        {
            Name:        "add_lesson",
            Description: "Add a lesson directly to repo lessons",
            Parameters: []ParameterDef{
                {Name: "title", Type: "string", Required: true},
                {Name: "symptom", Type: "string", Required: true},
                {Name: "rootCause", Type: "string", Required: true},
                {Name: "fix", Type: "array", Required: true},
                {Name: "files", Type: "array", Required: false},
            },
        },
        {
            Name:        "promote_lesson",
            Description: "Promote a session issue to repo lessons",
            Parameters: []ParameterDef{
                {Name: "title", Type: "string", Required: true},
                {Name: "removeFromSession", Type: "boolean", Required: false},
            },
        },
        {
            Name:        "list_lessons",
            Description: "List all lessons from the repo",
        },
        {
            Name:        "remove_lesson",
            Description: "Remove a lesson from repo lessons",
            Parameters: []ParameterDef{
                {Name: "title", Type: "string", Required: true},
            },
        },
        {
            Name:        "check_lessons",
            Description: "Validate lessons file and return statistics",
        },
    }
}
```

## MCP Server Configuration

### CLI Flags for Memory Tools

The `kdo mcp serve` command needs to configure memory tools with worktree path and session ID:

```go
var (
    mcpWorktree  string
    mcpSessionID string
)

var mcpServeCmd = &cobra.Command{
    Use:   "serve",
    Short: "Start the MCP server",
    Long: `Start an MCP server that exposes Mage build targets and memory tools.

The server communicates via stdio using the JSON-RPC protocol.
AI assistants can connect to this server to invoke build, test,
lint, release, and memory operations.

Memory tools require a worktree path (auto-detected from current directory)
and session ID (auto-generated or provided via --session-id).

Examples:
  kdo mcp serve
  kdo mcp serve --verbose
  kdo mcp serve --session-id my-session
  kdo mcp serve --worktree /path/to/repo`,
    RunE: runMCPServe,
}

func init() {
    mcpCmd.AddCommand(mcpServeCmd)
    mcpServeCmd.Flags().StringVar(&mcpWorktree, "worktree", "", "worktree path for memory tools (default: current directory)")
    mcpServeCmd.Flags().StringVar(&mcpSessionID, "session-id", "", "session ID for memory tools (default: auto-generated UUID)")
}
```

### Session ID Generation

When no session ID is provided, generate a UUID v4:

```go
import "github.com/google/uuid"

// getOrGenerateSessionID returns the provided session ID or generates a new UUID.
func getOrGenerateSessionID(provided string) string {
    if provided != "" {
        return provided
    }
    return uuid.New().String()
}
```

### Worktree Path Detection

When no worktree path is provided, use the current working directory:

```go
// getWorktreePath returns the provided worktree path or the current directory.
func getWorktreePath(provided string) (string, error) {
    if provided != "" {
        return filepath.Abs(provided)
    }
    return os.Getwd()
}
```

### Updated runMCPServe Function

```go
func runMCPServe(cmd *cobra.Command, args []string) error {
    // Get worktree path (auto-detect or from flag)
    worktreePath, err := getWorktreePath(mcpWorktree)
    if err != nil {
        return fmt.Errorf("getting worktree path: %w", err)
    }
    
    // Get session ID (auto-generate or from flag)
    sessionID := getOrGenerateSessionID(mcpSessionID)
    
    if verbose {
        fmt.Fprintf(os.Stderr, "Starting MCP server with session ID: %s\n", sessionID)
        fmt.Fprintf(os.Stderr, "Worktree path: %s\n", worktreePath)
    }
    
    srv := mcp.NewServer(mcp.ServerConfig{
        Name:         "kdo",
        Version:      version.Get().Version,
        Verbose:      verbose,
        WorktreePath: worktreePath,
        SessionID:    sessionID,
    })

    ctx, cancel := context.WithCancel(cmd.Context())
    defer cancel()

    sigChan := setupSignalHandler()
    errChan := startServer(ctx, srv)

    return waitForShutdown(ctx, cancel, sigChan, errChan)
}
```

### UUID Dependency

Add the Google UUID package to go.mod:

```
go get github.com/google/uuid
```

This is a lightweight, well-maintained package for UUID generation that follows RFC 4122.

## Data Models

### Session Memory JSON Schema

```json
{
  "$schema": "http://json-schema.org/draft-07/schema#",
  "type": "object",
  "properties": {
    "sessionID": { "type": "string" },
    "repoKey": { "type": "string", "maxLength": 16 },
    "createdAt": { "type": "string", "format": "date-time" },
    "updatedAt": { "type": "string", "format": "date-time" },
    "issues": {
      "type": "array",
      "maxItems": 15,
      "items": {
        "type": "object",
        "required": ["title", "symptom", "rootCause", "fixSteps"],
        "properties": {
          "title": { "type": "string", "maxLength": 200 },
          "symptom": { "type": "string", "maxLength": 500 },
          "rootCause": { "type": "string", "maxLength": 300 },
          "fixSteps": {
            "type": "array",
            "maxItems": 6,
            "items": { "type": "string", "maxLength": 200 }
          },
          "files": {
            "type": "array",
            "maxItems": 10,
            "items": { "type": "string" }
          },
          "commands": {
            "type": "array",
            "maxItems": 5,
            "items": { "type": "string", "maxLength": 200 }
          },
          "createdAt": { "type": "string", "format": "date-time" },
          "updatedAt": { "type": "string", "format": "date-time" }
        }
      }
    }
  }
}
```

### Repo Lessons Markdown Format

```markdown
# Lessons Learned

> Repository-specific operational knowledge. Auto-consulted by AI agents.
> Maximum 25 lessons to prevent context bloat.

## Docker build fails on M1

**Symptom**: exec format error when running container

**Root Cause**: Base image doesn't support ARM64

**Fix**:
1. Add --platform linux/amd64 to build command
2. Or use multi-arch base image

**Files**: `Dockerfile`, `docker-compose.yml`

---

## Tests require DATABASE_URL

**Symptom**: Tests fail with "connection refused" error

**Root Cause**: Database URL not set in test environment

**Fix**:
1. Set DATABASE_URL environment variable
2. Or use test container with docker-compose

**Files**: `.env.test`, `docker-compose.test.yml`

---
```

### Budget Limits

```go
const (
    // Session memory limits
    MaxSessionIssues     = 15
    MaxTitleLength       = 200
    MaxSymptomLength     = 500
    MaxRootCauseLength   = 300
    MaxFixSteps          = 6
    MaxFixStepLength     = 200
    MaxFiles             = 10
    MaxCommands          = 5
    MaxCommandLength     = 200
    
    // Repo lesson limits
    MaxRepoLessons       = 25
    MaxLessonWords       = 200
    MaxLessonsFileSize   = 6 * 1024 // 6KB
)
```

### Storage Paths

```go
// SessionStoragePath returns the path for session memory.
// Format: ~/.local/state/kdo/operational-memory/<repoKey>/<sessionID>.json
func SessionStoragePath(repoKey, sessionID string) string {
    stateDir := os.Getenv("XDG_STATE_HOME")
    if stateDir == "" {
        home, _ := os.UserHomeDir()
        stateDir = filepath.Join(home, ".local", "state")
    }
    return filepath.Join(stateDir, "kdo", "operational-memory", repoKey, sessionID+".json")
}

// RepoLessonsPath returns the path for repo lessons.
// Format: .kdo/lessons-learned.md (relative to repo root)
func RepoLessonsPath() string {
    return ".kdo/lessons-learned.md"
}

// ComputeRepoKey generates a unique key for the repository.
// Uses first 16 characters of SHA256 hash of worktree path.
func ComputeRepoKey(worktreePath string) string {
    hash := sha256.Sum256([]byte(worktreePath))
    return hex.EncodeToString(hash[:])[:16]
}
```


## Correctness Properties

*A property is a characteristic or behavior that should hold true across all valid executions of a system—essentially, a formal statement about what the system should do. Properties serve as the bridge between human-readable specifications and machine-verifiable correctness guarantees.*

### Property 1: Issue JSON Round-Trip

*For any* valid Issue object, serializing to JSON then deserializing SHALL produce an equivalent object with all fields preserved exactly.

**Validates: Requirements 10.1, 10.3**

### Property 2: Lesson Markdown Round-Trip

*For any* valid Lesson object, formatting to Markdown then parsing SHALL produce an equivalent object with all fields preserved exactly.

**Validates: Requirements 10.2, 10.4**

### Property 3: Issue Field Validation

*For any* Issue with fields exceeding limits (title > 200 chars, symptom > 500 chars, rootCause > 300 chars, fixSteps > 6 items or item > 200 chars, files > 10 items, commands > 5 items or item > 200 chars), the SessionStore.Remember() SHALL return a validation error.

**Validates: Requirements 1.3, 1.4, 1.5, 1.6, 1.7, 1.8**

### Property 4: Lesson Field Validation

*For any* Lesson with content exceeding limits (> 200 words total, or would cause file to exceed 6KB), the LessonStore.Add() SHALL return a validation error.

**Validates: Requirements 4.4, 4.5**

### Property 5: Session Capacity Limit

*For any* SessionStore containing 15 issues, attempting to Remember() a new issue with a unique title SHALL return a capacity error.

**Validates: Requirements 1.9**

### Property 6: Repo Capacity Limit

*For any* LessonStore containing 25 lessons, attempting to Add() a new lesson SHALL return a capacity error with the current count.

**Validates: Requirements 4.3, 5.4**

### Property 7: Issue Upsert Behavior

*For any* Issue stored twice with the same title but different content, the SessionStore SHALL contain exactly one issue with the updated content.

**Validates: Requirements 1.10**

### Property 8: Lesson Duplicate Rejection

*For any* Lesson with a title that already exists in the LessonStore, Add() SHALL return a duplicate error without modifying the existing lesson.

**Validates: Requirements 4.6**

### Property 9: Detection Searches Both Stores

*For any* query string that matches an issue in session memory OR a lesson in repo lessons, Detect() SHALL return all matching items from both sources.

**Validates: Requirements 3.1, 3.2, 3.3**

### Property 10: Promotion Preserves Data

*For any* Issue in session memory, promoting it to repo lessons SHALL create a Lesson containing all the original issue's data (title, symptom, rootCause, fixSteps→fix, files).

**Validates: Requirements 5.1, 5.2**

### Property 11: RepoKey Computation is Deterministic

*For any* worktree path string, ComputeRepoKey() SHALL always return the same 16-character hexadecimal string, and different paths SHALL produce different keys (with high probability).

**Validates: Requirements 1.2**

### Property 12: Malformed Input Handling

*For any* malformed JSON (for session memory) or malformed Markdown (for repo lessons), parsing SHALL return a descriptive error without panicking.

**Validates: Requirements 9.1, 9.2, 9.3**

## Error Handling

### Error Types

```go
// ErrValidation indicates a field validation failure.
type ErrValidation struct {
    Field   string
    Message string
}

func (e *ErrValidation) Error() string {
    return fmt.Sprintf("validation error: %s: %s", e.Field, e.Message)
}

// ErrCapacity indicates a storage limit has been reached.
type ErrCapacity struct {
    Store    string
    Current  int
    Maximum  int
}

func (e *ErrCapacity) Error() string {
    return fmt.Sprintf("%s capacity reached: %d/%d", e.Store, e.Current, e.Maximum)
}

// ErrDuplicate indicates a duplicate entry.
type ErrDuplicate struct {
    Title string
}

func (e *ErrDuplicate) Error() string {
    return fmt.Sprintf("lesson with title %q already exists", e.Title)
}

// ErrNotFound indicates an entry was not found.
type ErrNotFound struct {
    Title string
}

func (e *ErrNotFound) Error() string {
    return fmt.Sprintf("issue or lesson with title %q not found", e.Title)
}

// ErrParse indicates a parsing failure.
type ErrParse struct {
    Source  string
    Message string
}

func (e *ErrParse) Error() string {
    return fmt.Sprintf("parse error in %s: %s", e.Source, e.Message)
}
```

### Error Handling Strategy

1. **Validation errors** - Return immediately with specific field and constraint violated
2. **Capacity errors** - Return with current count and maximum allowed
3. **Duplicate errors** - Return with the conflicting title
4. **Not found errors** - Return with the requested title
5. **Parse errors** - Return with source (JSON/Markdown) and description of issue
6. **File I/O errors** - Wrap with context and return

### Atomic Writes

To prevent file corruption, all writes use atomic operations:

```go
// atomicWrite writes data to a file atomically using a temp file and rename.
func atomicWrite(path string, data []byte, perm os.FileMode) error {
    dir := filepath.Dir(path)
    
    // Create temp file in same directory (for atomic rename)
    tmp, err := os.CreateTemp(dir, ".tmp-*")
    if err != nil {
        return fmt.Errorf("creating temp file: %w", err)
    }
    tmpPath := tmp.Name()
    
    // Clean up temp file on error
    defer func() {
        if err != nil {
            os.Remove(tmpPath)
        }
    }()
    
    // Write data
    if _, err = tmp.Write(data); err != nil {
        tmp.Close()
        return fmt.Errorf("writing temp file: %w", err)
    }
    
    // Sync to disk
    if err = tmp.Sync(); err != nil {
        tmp.Close()
        return fmt.Errorf("syncing temp file: %w", err)
    }
    
    if err = tmp.Close(); err != nil {
        return fmt.Errorf("closing temp file: %w", err)
    }
    
    // Atomic rename
    if err = os.Rename(tmpPath, path); err != nil {
        return fmt.Errorf("renaming temp file: %w", err)
    }
    
    return nil
}
```

## Testing Strategy

### Dual Testing Approach

This feature requires both unit tests and property-based tests:

- **Unit tests**: Specific examples, edge cases, error conditions, CLI integration
- **Property tests**: Universal properties across all valid inputs using gopter

### Property-Based Testing Configuration

- **Library**: `github.com/leanovate/gopter`
- **Minimum iterations**: 100 per property test
- **Tag format**: `Feature: operational-memory, Property N: <property_text>`

### Test File Organization

```
internal/memory/
├── issue_test.go              # Issue entity unit tests
├── issue_property_test.go     # Issue property tests (Property 1, 3)
├── lesson_test.go             # Lesson entity unit tests
├── lesson_property_test.go    # Lesson property tests (Property 2, 4)
├── session_store_test.go      # SessionStore unit tests
├── session_store_property_test.go  # SessionStore property tests (Property 5, 7)
├── lesson_store_test.go       # LessonStore unit tests
├── lesson_store_property_test.go   # LessonStore property tests (Property 6, 8)
├── detector_test.go           # Detector unit tests
├── detector_property_test.go  # Detector property tests (Property 9)
├── markdown_test.go           # Markdown parser unit tests
├── markdown_property_test.go  # Markdown property tests (Property 2)
test/integration/
└── memory_integration_test.go # End-to-end integration tests
```

### Property Test Examples

```go
//go:build property

package memory

import (
    "testing"
    
    "github.com/leanovate/gopter"
    "github.com/leanovate/gopter/gen"
    "github.com/leanovate/gopter/prop"
)

// Feature: operational-memory, Property 1: Issue JSON Round-Trip
func TestIssueJSONRoundTrip(t *testing.T) {
    parameters := gopter.DefaultTestParameters()
    parameters.MinSuccessfulTests = 100
    
    properties := gopter.NewProperties(parameters)
    
    properties.Property("JSON round-trip preserves Issue", prop.ForAll(
        func(issue Issue) bool {
            // Serialize to JSON
            data, err := json.Marshal(issue)
            if err != nil {
                return false
            }
            
            // Deserialize from JSON
            var restored Issue
            if err := json.Unmarshal(data, &restored); err != nil {
                return false
            }
            
            // Compare
            return issue.Equal(restored)
        },
        genValidIssue(),
    ))
    
    properties.TestingRun(t)
}

// Feature: operational-memory, Property 2: Lesson Markdown Round-Trip
func TestLessonMarkdownRoundTrip(t *testing.T) {
    parameters := gopter.DefaultTestParameters()
    parameters.MinSuccessfulTests = 100
    
    properties := gopter.NewProperties(parameters)
    
    properties.Property("Markdown round-trip preserves Lesson", prop.ForAll(
        func(lesson Lesson) bool {
            // Format to Markdown
            md := lesson.ToMarkdown()
            
            // Parse from Markdown
            restored, err := FromMarkdown(md)
            if err != nil {
                return false
            }
            
            // Compare
            return lesson.Equal(*restored)
        },
        genValidLesson(),
    ))
    
    properties.TestingRun(t)
}

// Generator for valid Issue objects
func genValidIssue() gopter.Gen {
    return gen.Struct(reflect.TypeOf(Issue{}), map[string]gopter.Gen{
        "Title":     gen.AlphaString().SuchThat(func(s string) bool { return len(s) > 0 && len(s) <= 200 }),
        "Symptom":   gen.AlphaString().SuchThat(func(s string) bool { return len(s) <= 500 }),
        "RootCause": gen.AlphaString().SuchThat(func(s string) bool { return len(s) <= 300 }),
        "FixSteps":  gen.SliceOfN(6, gen.AlphaString().SuchThat(func(s string) bool { return len(s) <= 200 })),
        "Files":     gen.SliceOfN(10, gen.AlphaString()),
        "Commands":  gen.SliceOfN(5, gen.AlphaString().SuchThat(func(s string) bool { return len(s) <= 200 })),
    })
}

// Generator for valid Lesson objects
func genValidLesson() gopter.Gen {
    return gen.Struct(reflect.TypeOf(Lesson{}), map[string]gopter.Gen{
        "Title":     gen.AlphaString().SuchThat(func(s string) bool { return len(s) > 0 && len(s) <= 200 }),
        "Symptom":   gen.AlphaString().SuchThat(func(s string) bool { return len(s) <= 500 }),
        "RootCause": gen.AlphaString().SuchThat(func(s string) bool { return len(s) <= 300 }),
        "Fix":       gen.SliceOfN(6, gen.AlphaString().SuchThat(func(s string) bool { return len(s) <= 200 })),
        "Files":     gen.SliceOfN(10, gen.AlphaString()),
    })
}
```

### Unit Test Examples

```go
package memory

import "testing"

func TestIssueValidation(t *testing.T) {
    tests := []struct {
        name    string
        issue   Issue
        wantErr bool
        errMsg  string
    }{
        {
            name: "valid issue",
            issue: Issue{
                Title:     "Docker build fails",
                Symptom:   "exec format error",
                RootCause: "ARM64 incompatibility",
                FixSteps:  []string{"Add --platform flag"},
            },
            wantErr: false,
        },
        {
            name: "title too long",
            issue: Issue{
                Title:     strings.Repeat("a", 201),
                Symptom:   "test",
                RootCause: "test",
                FixSteps:  []string{"test"},
            },
            wantErr: true,
            errMsg:  "title",
        },
        {
            name: "too many fix steps",
            issue: Issue{
                Title:     "test",
                Symptom:   "test",
                RootCause: "test",
                FixSteps:  []string{"1", "2", "3", "4", "5", "6", "7"},
            },
            wantErr: true,
            errMsg:  "fixSteps",
        },
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            err := tt.issue.Validate()
            if (err != nil) != tt.wantErr {
                t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
            }
            if tt.wantErr && err != nil && !strings.Contains(err.Error(), tt.errMsg) {
                t.Errorf("Validate() error = %v, want error containing %q", err, tt.errMsg)
            }
        })
    }
}
```
