# Autonomous Context Management System

> **Document Type**: Design Document (Amazonian 6-Pager Format)  
> **Status**: Draft  
> **Date**: January 2026  
> **Author**: KodeOps Team  
> **Reviewers**: [TBD]

---

## 1. Introduction

### 1.1 Problem Statement

AI coding assistants like OpenCode operate within fixed context window limits (typically 128K-200K tokens). As conversations progress, context accumulates from:

- **Message history**: User prompts, assistant responses, tool calls
- **Steering files**: Coding standards, architecture guidelines, project structure documentation
- **File contents**: Source code, configuration files, documentation read during the session

When context usage approaches capacity, the AI experiences degraded performance:
- Loss of early conversation details
- Inability to reference previously discussed code
- Forced summarization that loses nuance
- Session termination requiring manual restart

**Current State**: Context management is entirely manual. Users must:
1. Monitor context usage themselves (often unaware until problems occur)
2. Manually start new sessions when approaching limits
3. Re-establish context by re-reading files and re-explaining goals
4. Lose valuable conversation history and debugging context

**Desired State**: An autonomous system that:
1. Continuously monitors context usage
2. Intelligently prunes low-value content before reaching critical thresholds
3. Dynamically loads/unloads steering files based on task relevance
4. Preserves "breadcrumbs" so the AI maintains awareness of pruned content
5. Operates transparently without requiring user intervention

### 1.2 Tenets

1. **Autonomy over interruption**: The system should manage context without requiring user decisions during flow state.
2. **Relevance over recency**: Pruning decisions should prioritize task relevance, not just chronological order.
3. **Awareness over amnesia**: Pruned content should leave breadcrumbs so the AI knows what it previously knew.
4. **Graceful degradation**: Even under extreme context pressure, the system should maintain core functionality.

---

## 2. Background

### 2.1 Context Window Economics

| Model | Context Window | Typical Session Usage | Critical Threshold |
|-------|---------------|----------------------|-------------------|
| Claude Opus | 200K tokens | 150K+ after 2 hours | ~190K (95%) |
| Claude Sonnet | 200K tokens | 100K+ after 1 hour | ~190K (95%) |
| GPT-4 | 128K tokens | 80K+ after 1 hour | ~120K (94%) |

**Token consumption by content type** (typical session):

| Content Type | Tokens | % of Budget | Volatility |
|--------------|--------|-------------|------------|
| System prompt | 2,000-5,000 | 1-3% | Static |
| Steering files | 5,000-15,000 | 3-8% | Semi-static |
| Message history | 50,000-150,000 | 25-75% | Growing |
| Tool results (file reads) | 20,000-80,000 | 10-40% | Volatile |

### 2.2 Existing kdo Architecture

KodeOps (kdo) is a Go CLI that bootstraps OpenCode in a containerized environment. The architecture includes:

**Steering Files** (`.kiro/steering/*.md`):
- Markdown files with YAML frontmatter
- Current `inclusion` modes: `always`, `manual`
- Loaded via OpenCode's `instructions` configuration
- Total ~10 files consuming 5,000-15,000 tokens

**MCP Server** (`internal/mcp/`):
- Exposes tools to OpenCode via Model Context Protocol
- Existing memory tools: `remember_issue`, `detect_issues`, `promote_lesson`
- Session-based storage in `~/.local/state/kdo/operational-memory/`

**OpenCode Plugins** (conceptual):
- TypeScript-based plugin system
- Hook-based architecture for intercepting conversation flow
- Planned hooks: `messages.transform`, `task.change`, `session.start`

### 2.3 Related Work

| System | Approach | Limitations |
|--------|----------|-------------|
| ChatGPT Memory | Stores facts extracted from conversations | No context pruning, facts only |
| Claude Projects | Pre-loaded documents in context | No dynamic loading/unloading |
| Cursor Composer | File references with lazy loading | No intelligent pruning |
| Continue.dev | Context providers with manual selection | User must manage selection |

---

## 3. Proposed Solution

### 3.1 System Overview

The Autonomous Context Management System operates at every turn boundary, implementing a three-phase cycle:

```
┌─────────────────────────────────────────────────────────────────────────────────┐
│                         Context Management Cycle                                 │
│                         (Executes at Turn Boundary)                             │
└─────────────────────────────────────────────────────────────────────────────────┘

     ┌──────────────┐         ┌──────────────┐         ┌──────────────┐
     │   PHASE 1    │         │   PHASE 2    │         │   PHASE 3    │
     │  INVENTORY   │────────▶│   DECISION   │────────▶│    ACTION    │
     │              │         │              │         │              │
     │ Build token  │         │ Score items  │         │ Apply prune  │
     │ budget and   │         │ by relevance │         │ decisions,   │
     │ catalog all  │         │ to current   │         │ store bread- │
     │ context      │         │ task context │         │ crumbs       │
     └──────────────┘         └──────────────┘         └──────────────┘
```

### 3.2 Architecture

```
┌─────────────────────────────────────────────────────────────────────────────────┐
│                              OpenCode (Main LLM)                                 │
│                              claude-opus-4-5                                     │
│  ┌───────────────────────────────────────────────────────────────────────────┐  │
│  │                    Context Manager Plugin (TypeScript)                     │  │
│  │                                                                            │  │
│  │  ┌────────────────────────────────────────────────────────────────────┐   │  │
│  │  │                      messages.transform Hook                        │   │  │
│  │  │                                                                     │   │  │
│  │  │  1. Build inventory (messages, steering files, tool results)       │   │  │
│  │  │  2. Check against threshold (default: 70% warning, 85% critical)   │   │  │
│  │  │  3. If critical → trigger autonomous pruning                       │   │  │
│  │  │  4. Apply pruning decisions to message array                       │   │  │
│  │  │  5. Inject breadcrumbs into system prompt                          │   │  │
│  │  └────────────────────────────────────────────────────────────────────┘   │  │
│  │                                     │                                      │  │
│  │                                     ▼                                      │  │
│  │  ┌────────────────────────────────────────────────────────────────────┐   │  │
│  │  │                    MCP Calls to kdo Server                          │   │  │
│  │  │                                                                     │   │  │
│  │  │  • list_steering_files() → inventory with token costs              │   │  │
│  │  │  • get_steering_relevance(task) → relevance scores                 │   │  │
│  │  │  • unload_steering_file(file, summary) → store breadcrumb          │   │  │
│  │  │  • load_steering_file(file) → dynamic inclusion                    │   │  │
│  │  │  • store_breadcrumbs(items) → persist pruned content summaries     │   │  │
│  │  │  • recall_breadcrumbs() → retrieve for system prompt               │   │  │
│  │  └────────────────────────────────────────────────────────────────────┘   │  │
│  └───────────────────────────────────────────────────────────────────────────┘  │
│                                        │                                         │
│                                        ▼                                         │
│  ┌───────────────────────────────────────────────────────────────────────────┐  │
│  │                         Pruning Server (Optional)                          │  │
│  │                         Separate OpenCode Instance                         │  │
│  │                         claude-sonnet (cost-optimized)                     │  │
│  │                                                                            │  │
│  │  Input:  Context inventory with relevance scores                          │  │
│  │  Output: Pruning decisions: ["msg_12", "msg_15", "github-issues.md"]     │  │
│  │                                                                            │  │
│  │  Benefits:                                                                 │  │
│  │  • Isolates pruning logic from main conversation                          │  │
│  │  • Uses cheaper model for meta-decisions                                  │  │
│  │  • Main LLM has no choice in pruning (autonomous)                         │  │
│  └───────────────────────────────────────────────────────────────────────────┘  │
└─────────────────────────────────────────────────────────────────────────────────┘
                                         │
                                         ▼
┌─────────────────────────────────────────────────────────────────────────────────┐
│                           kdo MCP Server (Go)                                    │
│                                                                                  │
│  ┌─────────────────┐  ┌─────────────────┐  ┌─────────────────┐                 │
│  │ Steering Tools  │  │ Breadcrumb      │  │ Existing Memory │                 │
│  │                 │  │ Storage         │  │ Tools           │                 │
│  │ list_steering   │  │                 │  │                 │                 │
│  │ load_steering   │  │ store_crumbs    │  │ remember_issue  │                 │
│  │ unload_steering │  │ recall_crumbs   │  │ detect_issues   │                 │
│  │ get_relevance   │  │ clear_crumbs    │  │ promote_lesson  │                 │
│  └─────────────────┘  └─────────────────┘  └─────────────────┘                 │
│                                         │                                        │
│                                         ▼                                        │
│  ┌───────────────────────────────────────────────────────────────────────────┐  │
│  │                         File System Storage                                │  │
│  │                                                                            │  │
│  │  ~/.local/state/kdo/                                                      │  │
│  │  ├── operational-memory/           # Existing session/issue storage       │  │
│  │  │   └── <repo-key>/                                                      │  │
│  │  │       └── <session-id>.json                                            │  │
│  │  └── context-management/           # NEW: Context management state        │  │
│  │      └── <repo-key>/                                                      │  │
│  │          ├── steering-state.json   # Loaded/unloaded steering files       │  │
│  │          └── breadcrumbs.json      # Pruned content summaries             │  │
│  └───────────────────────────────────────────────────────────────────────────┘  │
└─────────────────────────────────────────────────────────────────────────────────┘
```

### 3.3 Steering File Conditional Inclusion

#### 3.3.1 Extended Frontmatter Schema

Current steering files use simple `inclusion: always|manual`. We extend this with granular control:

```yaml
---
# Required fields
inclusion: conditional          # always | manual | conditional

# Conditional inclusion fields (when inclusion: conditional)
priority: 3                     # 1=critical, 2=high, 3=medium, 4=low, 5=optional
contexts:                       # Keywords that trigger auto-inclusion
  - github
  - issues
  - pull-request
  - backlog

# Context budget fields
min_context_budget: 5           # Unload if remaining context drops below 5%
token_cost: 2100                # Cached token count (auto-calculated if omitted)

# Summarization fields
summarizable: true              # Can be replaced with summary under pressure
summary: |
  GitHub workflow guidance using Strata methodology.
  Issue hierarchy: Use Case → Epic → Feature → Task → Sub-task.
  Required labels: kind/*, priority/*, size/*, area/*.
---
# Full document content below...
```

#### 3.3.2 Inclusion Mode Definitions

| Mode | Behavior | Use Case |
|------|----------|----------|
| `always` | Never unloaded, always in context | Core coding standards, architecture principles |
| `manual` | Only loaded when explicitly requested | Specialized workflows (documentation, releases) |
| `conditional` | Auto-loaded/unloaded based on task context and budget | Task-specific guidance (GitHub issues, testing) |

#### 3.3.3 Steering File Lifecycle

```
┌─────────────────────────────────────────────────────────────────────────────────┐
│                        Steering File State Machine                               │
└─────────────────────────────────────────────────────────────────────────────────┘

                              Session Start
                                    │
                                    ▼
                    ┌───────────────────────────────┐
                    │          UNLOADED             │
                    │   (manual or conditional)     │
                    └───────────────────────────────┘
                         │                    ▲
         Task context    │                    │  Context budget
         matches         │                    │  drops below
         keywords        │                    │  min_context_budget
                         ▼                    │
                    ┌───────────────────────────────┐
                    │           LOADED              │◀──── always files
                    │    (consuming tokens)         │      start here
                    └───────────────────────────────┘
                         │                    ▲
         Context         │                    │  Task context
         critical AND    │                    │  matches again
         summarizable    │                    │
                         ▼                    │
                    ┌───────────────────────────────┐
                    │         SUMMARIZED            │
                    │  (breadcrumb only, minimal    │
                    │   tokens, full content        │
                    │   available on demand)        │
                    └───────────────────────────────┘
```

### 3.4 Message Pruning Strategy

#### 3.4.1 Pruning Candidates

Not all message content is equal. The system scores content by:

| Content Type | Base Score | Modifiers |
|--------------|------------|-----------|
| User instructions | 100 | +20 if referenced recently |
| Code blocks (written) | 90 | +10 if file still open |
| Error messages | 80 | -30 if resolved |
| Tool results (file reads) | 60 | -20 per turn since read |
| Explanatory text | 40 | -10 per turn since written |
| Acknowledgments ("I'll do that") | 10 | Always low priority |

#### 3.4.2 Pruning Actions

| Action | Token Reduction | Information Loss | When to Use |
|--------|-----------------|------------------|-------------|
| **Ignore** | 100% | Moderate | Old file reads, resolved errors |
| **Summarize** | 70-90% | Low | Explanatory content, discussions |
| **Truncate** | Variable | Low-Moderate | Long code blocks (keep signature) |
| **Keep** | 0% | None | Recent user instructions, active code |

#### 3.4.3 Pruning Algorithm

```
function selectPruningTargets(inventory, targetReduction):
    candidates = []
    
    # Phase 1: Identify candidates
    for item in inventory.messages:
        score = calculateRelevanceScore(item, currentTask)
        if score < PRUNE_THRESHOLD:
            candidates.append({item, score, tokenCost})
    
    for file in inventory.steeringFiles:
        if file.inclusion == 'conditional':
            relevance = matchContextKeywords(file.contexts, currentTask)
            if relevance < 0.3:
                candidates.append({file, relevance, file.tokenCost})
    
    # Phase 2: Sort by score (lowest first = prune first)
    candidates.sortBy(score, ascending=True)
    
    # Phase 3: Select until target reached
    selected = []
    reduction = 0
    for candidate in candidates:
        if reduction >= targetReduction:
            break
        selected.append(candidate)
        reduction += candidate.tokenCost
    
    return selected
```

### 3.5 Breadcrumb System

Breadcrumbs preserve awareness of pruned content without consuming significant tokens.

#### 3.5.1 Breadcrumb Structure

```go
type Breadcrumb struct {
    ID          string    `json:"id"`
    Type        string    `json:"type"`        // "message" | "steering" | "file_read"
    OriginalRef string    `json:"original_ref"` // Message ID or filename
    Summary     string    `json:"summary"`      // 1-2 sentence summary
    TokensSaved int       `json:"tokens_saved"`
    CreatedAt   time.Time `json:"created_at"`
    ExpiresAt   time.Time `json:"expires_at"`   // Auto-cleanup after session
}
```

#### 3.5.2 Breadcrumb Injection

Breadcrumbs are injected into the system prompt at each turn:

```
## Previously Pruned Content

The following content was pruned to manage context. You previously knew this information:

- [Message] Initial project discussion about authentication requirements (~2,100 tokens)
- [File Read] README.md - Project overview and setup instructions (~800 tokens)
- [Steering] github-issues.md - Strata methodology for issue management (~2,100 tokens)

If you need any of this information, you can:
1. Ask the user to re-provide specific details
2. Re-read files using available tools
3. Request steering file reload via MCP
```

### 3.6 Threshold Configuration

```yaml
# Context management thresholds (configurable)
context_management:
  # Usage thresholds (percentage of max context)
  thresholds:
    comfortable: 50     # No action needed
    warning: 70         # Start monitoring, prepare candidates
    elevated: 85        # Begin pruning low-value content
    critical: 95        # Aggressive pruning, summarize steering files
    emergency: 98       # Last resort: summarize everything possible
  
  # Steering file behavior
  steering:
    always_keep:        # Never unload these (even at emergency)
      - coding-style.md
      - clean-principles.md
    conditional_threshold: 70  # Start considering unload at this usage
    summarize_threshold: 90    # Replace with summary at this usage
  
  # Message pruning behavior  
  messages:
    min_keep_turns: 3   # Always keep last N turns
    prune_batch_size: 5 # Prune N items at a time
    
  # Breadcrumb limits
  breadcrumbs:
    max_count: 50       # Maximum breadcrumbs to store
    max_age_hours: 24   # Auto-expire after this duration
    max_summary_tokens: 100  # Max tokens per breadcrumb summary
```

---

## 4. Implementation

### 4.1 Component Breakdown

| Component | Language | Location | Effort |
|-----------|----------|----------|--------|
| Steering Tools (MCP) | Go | `internal/mcp/steering_tools.go` | M |
| Breadcrumb Storage | Go | `internal/mcp/breadcrumb_handlers.go` | S |
| Steering State Entity | Go | `internal/entities/steering_state.go` | S |
| Breadcrumb Entity | Go | `internal/entities/breadcrumb.go` | S |
| Storage Adapter | Go | `internal/adapters/storage/context_file.go` | M |
| Context Manager Plugin | TypeScript | `defaults/plugin/context-manager/` | L |
| Pruning Server (optional) | TypeScript | Separate OpenCode instance | L |
| Frontmatter Parser | Go | `internal/adapters/steering/parser.go` | M |
| Token Counter | Go | `internal/adapters/steering/tokenizer.go` | S |

### 4.2 MCP Tool Definitions

```go
// internal/mcp/steering_tools.go

var steeringTools = []ToolDefinition{
    {
        Name:        "list_steering_files",
        Description: "List all steering files with metadata, token costs, and current load state",
        Parameters:  []ParameterDef{},
    },
    {
        Name:        "get_steering_relevance",
        Description: "Score steering file relevance against current task context",
        Parameters: []ParameterDef{
            {Name: "task_context", Type: "string", Description: "Current task description", Required: true},
        },
    },
    {
        Name:        "load_steering_file",
        Description: "Dynamically load a steering file into context",
        Parameters: []ParameterDef{
            {Name: "filename", Type: "string", Description: "Steering file to load", Required: true},
        },
    },
    {
        Name:        "unload_steering_file",
        Description: "Unload a steering file and optionally store breadcrumb",
        Parameters: []ParameterDef{
            {Name: "filename", Type: "string", Description: "Steering file to unload", Required: true},
            {Name: "store_summary", Type: "boolean", Description: "Store summary as breadcrumb", Required: false},
        },
    },
    {
        Name:        "store_breadcrumbs",
        Description: "Store breadcrumbs for pruned content",
        Parameters: []ParameterDef{
            {Name: "breadcrumbs", Type: "array", Description: "Array of breadcrumb objects", Required: true},
        },
    },
    {
        Name:        "recall_breadcrumbs",
        Description: "Retrieve breadcrumbs for system prompt injection",
        Parameters: []ParameterDef{
            {Name: "limit", Type: "number", Description: "Maximum breadcrumbs to return", Required: false},
        },
    },
    {
        Name:        "clear_breadcrumbs",
        Description: "Clear all breadcrumbs (typically at session end)",
        Parameters:  []ParameterDef{},
    },
}
```

### 4.3 Entity Definitions

```go
// internal/entities/steering_state.go

package entities

import "time"

// SteeringFile represents a steering file's metadata and state
type SteeringFile struct {
    Filename      string            `json:"filename"`
    Inclusion     InclusionMode     `json:"inclusion"`
    Priority      int               `json:"priority"`
    Contexts      []string          `json:"contexts"`
    MinBudget     int               `json:"min_context_budget"`
    TokenCost     int               `json:"token_cost"`
    Summarizable  bool              `json:"summarizable"`
    Summary       string            `json:"summary"`
    State         SteeringFileState `json:"state"`
    LoadedAt      *time.Time        `json:"loaded_at,omitempty"`
    UnloadedAt    *time.Time        `json:"unloaded_at,omitempty"`
}

type InclusionMode string

const (
    InclusionAlways      InclusionMode = "always"
    InclusionManual      InclusionMode = "manual"
    InclusionConditional InclusionMode = "conditional"
)

type SteeringFileState string

const (
    StateLoaded     SteeringFileState = "loaded"
    StateUnloaded   SteeringFileState = "unloaded"
    StateSummarized SteeringFileState = "summarized"
)

// SteeringState tracks all steering files for a session
type SteeringState struct {
    SessionID string          `json:"session_id"`
    RepoKey   string          `json:"repo_key"`
    Files     []SteeringFile  `json:"files"`
    UpdatedAt time.Time       `json:"updated_at"`
}

// Validate ensures the steering state is valid
func (s *SteeringState) Validate() error {
    if s.SessionID == "" {
        return NewValidationError("session_id", "cannot be empty")
    }
    if s.RepoKey == "" {
        return NewValidationError("repo_key", "cannot be empty")
    }
    return nil
}

// GetLoadedFiles returns all currently loaded steering files
func (s *SteeringState) GetLoadedFiles() []SteeringFile {
    var loaded []SteeringFile
    for _, f := range s.Files {
        if f.State == StateLoaded {
            loaded = append(loaded, f)
        }
    }
    return loaded
}

// TotalTokenCost returns the total token cost of loaded files
func (s *SteeringState) TotalTokenCost() int {
    total := 0
    for _, f := range s.Files {
        if f.State == StateLoaded {
            total += f.TokenCost
        }
    }
    return total
}
```

```go
// internal/entities/breadcrumb.go

package entities

import "time"

// Breadcrumb represents a summary of pruned content
type Breadcrumb struct {
    ID          string        `json:"id"`
    Type        BreadcrumbType `json:"type"`
    OriginalRef string        `json:"original_ref"`
    Summary     string        `json:"summary"`
    TokensSaved int           `json:"tokens_saved"`
    CreatedAt   time.Time     `json:"created_at"`
    ExpiresAt   time.Time     `json:"expires_at"`
}

type BreadcrumbType string

const (
    BreadcrumbMessage  BreadcrumbType = "message"
    BreadcrumbSteering BreadcrumbType = "steering"
    BreadcrumbFileRead BreadcrumbType = "file_read"
)

// BreadcrumbStore holds all breadcrumbs for a session
type BreadcrumbStore struct {
    SessionID   string       `json:"session_id"`
    RepoKey     string       `json:"repo_key"`
    Breadcrumbs []Breadcrumb `json:"breadcrumbs"`
    UpdatedAt   time.Time    `json:"updated_at"`
}

// Add adds a breadcrumb to the store
func (bs *BreadcrumbStore) Add(b Breadcrumb) {
    bs.Breadcrumbs = append(bs.Breadcrumbs, b)
    bs.UpdatedAt = time.Now()
}

// Prune removes expired breadcrumbs
func (bs *BreadcrumbStore) Prune() int {
    now := time.Now()
    kept := []Breadcrumb{}
    pruned := 0
    for _, b := range bs.Breadcrumbs {
        if b.ExpiresAt.After(now) {
            kept = append(kept, b)
        } else {
            pruned++
        }
    }
    bs.Breadcrumbs = kept
    bs.UpdatedAt = now
    return pruned
}

// FormatForPrompt returns breadcrumbs formatted for system prompt injection
func (bs *BreadcrumbStore) FormatForPrompt(limit int) string {
    if len(bs.Breadcrumbs) == 0 {
        return ""
    }
    
    var sb strings.Builder
    sb.WriteString("## Previously Pruned Content\n\n")
    sb.WriteString("The following content was pruned to manage context:\n\n")
    
    count := 0
    for _, b := range bs.Breadcrumbs {
        if limit > 0 && count >= limit {
            break
        }
        sb.WriteString(fmt.Sprintf("- [%s] %s (~%d tokens)\n", 
            b.Type, b.Summary, b.TokensSaved))
        count++
    }
    
    return sb.String()
}
```

### 4.4 OpenCode Plugin Structure

```typescript
// defaults/plugin/context-manager/index.ts

import { definePlugin, Message, PluginContext } from 'opencode';

interface ContextInventory {
  totalTokens: number;
  maxTokens: number;
  usagePercent: number;
  messages: MessageItem[];
  steeringFiles: SteeringFileItem[];
}

interface PruningDecision {
  messagesToPrune: string[];      // Message IDs
  steeringToUnload: string[];     // Filenames
  steeringToSummarize: string[];  // Filenames
}

const THRESHOLDS = {
  warning: 70,
  elevated: 85,
  critical: 95,
  emergency: 98,
};

export default definePlugin({
  name: 'context-manager',
  version: '1.0.0',
  
  hooks: {
    /**
     * messages.transform - Called at every turn boundary
     * This is where autonomous context management happens
     */
    'messages.transform': async (
      messages: Message[],
      ctx: PluginContext
    ): Promise<Message[]> => {
      // Phase 1: Build inventory
      const inventory = await buildContextInventory(messages, ctx);
      
      // Check if we need to act
      if (inventory.usagePercent < THRESHOLDS.warning) {
        return messages; // No action needed
      }
      
      // Phase 2: Get pruning decisions
      let decisions: PruningDecision;
      
      if (inventory.usagePercent >= THRESHOLDS.critical) {
        // Use pruning server for complex decisions
        decisions = await callPruningServer(inventory, ctx);
      } else {
        // Use local heuristics for simpler cases
        decisions = calculateLocalPruning(inventory, THRESHOLDS.warning);
      }
      
      // Phase 3: Apply decisions
      
      // Unload steering files
      for (const filename of decisions.steeringToUnload) {
        await ctx.mcp.call('unload_steering_file', {
          filename,
          store_summary: true,
        });
      }
      
      // Summarize steering files (emergency only)
      for (const filename of decisions.steeringToSummarize) {
        await ctx.mcp.call('unload_steering_file', {
          filename,
          store_summary: true,
        });
      }
      
      // Prune messages
      const prunedMessages = messages.map(msg => {
        if (decisions.messagesToPrune.includes(msg.id)) {
          return {
            ...msg,
            ignored: true,
            content: `[Pruned: ${summarizeMessage(msg)}]`,
          };
        }
        return msg;
      });
      
      // Store breadcrumbs for pruned messages
      const breadcrumbs = decisions.messagesToPrune.map(id => {
        const msg = messages.find(m => m.id === id);
        return {
          type: 'message',
          original_ref: id,
          summary: summarizeMessage(msg),
          tokens_saved: estimateTokens(msg.content),
        };
      });
      
      if (breadcrumbs.length > 0) {
        await ctx.mcp.call('store_breadcrumbs', { breadcrumbs });
      }
      
      return prunedMessages;
    },
    
    /**
     * session.start - Initialize context management for new session
     */
    'session.start': async (ctx: PluginContext): Promise<void> => {
      // Clear old breadcrumbs
      await ctx.mcp.call('clear_breadcrumbs');
      
      // Initialize steering state
      const steeringFiles = await ctx.mcp.call('list_steering_files');
      
      // Pre-load conditional files based on initial context
      // (typically just keep always files loaded)
    },
    
    /**
     * task.change - Re-evaluate steering files when task context changes
     */
    'task.change': async (
      newTask: { description: string },
      ctx: PluginContext
    ): Promise<void> => {
      // Get relevance scores for new task
      const relevance = await ctx.mcp.call('get_steering_relevance', {
        task_context: newTask.description,
      });
      
      // Load high-relevance files that aren't loaded
      for (const file of relevance.highRelevance) {
        if (!file.isLoaded) {
          await ctx.mcp.call('load_steering_file', { filename: file.name });
        }
      }
      
      // Consider unloading low-relevance files
      for (const file of relevance.lowRelevance) {
        if (file.isLoaded && file.inclusion === 'conditional') {
          await ctx.mcp.call('unload_steering_file', {
            filename: file.name,
            store_summary: true,
          });
        }
      }
    },
  },
});

async function buildContextInventory(
  messages: Message[],
  ctx: PluginContext
): Promise<ContextInventory> {
  // Get steering file info from kdo
  const steeringFiles = await ctx.mcp.call('list_steering_files');
  
  // Calculate message tokens
  const messageTokens = messages.reduce(
    (sum, msg) => sum + estimateTokens(msg.content),
    0
  );
  
  // Get max context from model config
  const maxTokens = ctx.model.maxContextTokens || 200000;
  
  const steeringTokens = steeringFiles
    .filter(f => f.state === 'loaded')
    .reduce((sum, f) => sum + f.tokenCost, 0);
  
  const totalTokens = messageTokens + steeringTokens + ctx.systemPromptTokens;
  
  return {
    totalTokens,
    maxTokens,
    usagePercent: (totalTokens / maxTokens) * 100,
    messages: messages.map(m => ({
      id: m.id,
      tokens: estimateTokens(m.content),
      age: calculateAge(m.timestamp),
      type: classifyMessage(m),
    })),
    steeringFiles: steeringFiles.map(f => ({
      ...f,
      isLoaded: f.state === 'loaded',
    })),
  };
}

async function callPruningServer(
  inventory: ContextInventory,
  ctx: PluginContext
): Promise<PruningDecision> {
  // The pruning server is a separate OpenCode instance running claude-sonnet
  // It receives the inventory and returns pruning decisions
  // This isolates the "meta" decision from the main conversation
  
  const response = await ctx.http.post(ctx.config.pruningServerUrl, {
    inventory,
    targetUsage: THRESHOLDS.warning,
  });
  
  return response.data as PruningDecision;
}

function calculateLocalPruning(
  inventory: ContextInventory,
  targetUsage: number
): PruningDecision {
  const targetTokens = (inventory.maxTokens * targetUsage) / 100;
  const reductionNeeded = inventory.totalTokens - targetTokens;
  
  if (reductionNeeded <= 0) {
    return { messagesToPrune: [], steeringToUnload: [], steeringToSummarize: [] };
  }
  
  // Simple heuristic: prune oldest, lowest-value content first
  const candidates = [
    ...inventory.messages
      .filter(m => m.type === 'acknowledgment' || m.type === 'explanation')
      .sort((a, b) => b.age - a.age),
    ...inventory.steeringFiles
      .filter(f => f.inclusion === 'conditional' && f.isLoaded)
      .sort((a, b) => a.priority - b.priority),
  ];
  
  let reduction = 0;
  const messagesToPrune: string[] = [];
  const steeringToUnload: string[] = [];
  
  for (const candidate of candidates) {
    if (reduction >= reductionNeeded) break;
    
    if ('id' in candidate) {
      messagesToPrune.push(candidate.id);
      reduction += candidate.tokens;
    } else {
      steeringToUnload.push(candidate.filename);
      reduction += candidate.tokenCost;
    }
  }
  
  return { messagesToPrune, steeringToUnload, steeringToSummarize: [] };
}

function estimateTokens(content: string): number {
  // Rough estimate: 4 characters per token for English text
  // More accurate: use tiktoken or similar
  return Math.ceil(content.length / 4);
}

function summarizeMessage(msg: Message): string {
  // Create a brief summary of the message content
  const maxLength = 100;
  const content = msg.content.slice(0, maxLength);
  return content.length < msg.content.length ? `${content}...` : content;
}

function classifyMessage(msg: Message): string {
  // Classify message type for pruning priority
  if (msg.role === 'user') return 'instruction';
  if (msg.content.includes('```')) return 'code';
  if (msg.content.includes('error') || msg.content.includes('Error')) return 'error';
  if (msg.content.length < 100) return 'acknowledgment';
  return 'explanation';
}

function calculateAge(timestamp: Date): number {
  return Date.now() - timestamp.getTime();
}
```

### 4.5 Migration of Existing Steering Files

Existing steering files need updated frontmatter:

| File | Current | Proposed | Rationale |
|------|---------|----------|-----------|
| `structure.md` | `always` | `always` | Core project understanding |
| `tech.md` | `always` | `always` | Technology stack reference |
| `coding-style.md` | `always` | `always` | Code quality standards |
| `clean-principles.md` | `always` | `always` | Architecture principles |
| `12-factor-principles.md` | `always` | `conditional` | Only relevant for deployment tasks |
| `product.md` | `always` | `conditional` | Only relevant for product discussions |
| `mcp-build-tools.md` | `always` | `conditional` | Only relevant for build tasks |
| `github-issues.md` | `manual` | `conditional` | Auto-load for GitHub work |
| `documentation-guidelines.md` | `manual` | `conditional` | Auto-load for docs work |

**Example migration for `github-issues.md`**:

```yaml
---
# Before
inclusion: manual
---

# After
inclusion: conditional
priority: 3
contexts:
  - github
  - issue
  - issues
  - pull-request
  - pr
  - backlog
  - epic
  - feature
  - bug
min_context_budget: 10
token_cost: 2100
summarizable: true
summary: |
  GitHub workflow guidance using Strata methodology.
  Issue hierarchy: Use Case → Epic → Feature → Task → Sub-task.
  Required labels: kind/*, priority/*, size/*, area/*.
  Epic joint ownership between Product Owner and Engineering Lead.
---
```

---

## 5. Operational Excellence

### 5.1 Observability

The system should emit structured logs for monitoring and debugging:

```json
{
  "event": "context_management",
  "session_id": "ses_abc123",
  "phase": "inventory",
  "data": {
    "total_tokens": 156000,
    "max_tokens": 200000,
    "usage_percent": 78,
    "message_count": 45,
    "steering_files_loaded": 6,
    "threshold_state": "warning"
  }
}
```

```json
{
  "event": "context_management",
  "session_id": "ses_abc123",
  "phase": "action",
  "data": {
    "messages_pruned": 5,
    "steering_unloaded": ["github-issues.md"],
    "tokens_recovered": 12500,
    "new_usage_percent": 71,
    "breadcrumbs_created": 6
  }
}
```

### 5.2 Metrics

| Metric | Type | Description |
|--------|------|-------------|
| `context.usage.percent` | Gauge | Current context utilization |
| `context.pruning.count` | Counter | Number of items pruned |
| `context.pruning.tokens` | Counter | Tokens recovered by pruning |
| `context.steering.loads` | Counter | Steering file load events |
| `context.steering.unloads` | Counter | Steering file unload events |
| `context.breadcrumbs.count` | Gauge | Current breadcrumb count |
| `context.threshold.triggers` | Counter | Threshold crossing events |

### 5.3 Failure Modes

| Failure | Impact | Mitigation |
|---------|--------|------------|
| Pruning server unavailable | Falls back to local heuristics | Local algorithm as default |
| MCP call timeout | Context continues to grow | Retry with exponential backoff |
| Breadcrumb storage full | Old breadcrumbs lost | LRU eviction policy |
| Token estimation inaccurate | Premature or delayed pruning | Calibration against actual model counts |
| Steering file parse error | File not loaded | Skip with warning, continue |

### 5.4 Testing Strategy

| Test Type | Coverage | Tools |
|-----------|----------|-------|
| Unit tests | Entity validation, algorithms | Go testing, gopter |
| Integration tests | MCP tool execution | Go testing with mocks |
| Property tests | Pruning invariants | gopter |
| E2E tests | Full cycle with OpenCode | Integration test harness |

**Key invariants to test**:
1. Pruning never removes content from last N turns
2. `always` steering files are never unloaded
3. Breadcrumb count never exceeds limit
4. Token estimates are within 20% of actual
5. System remains functional at all threshold levels

---

## 6. Rollout Plan

### 6.1 Phases

| Phase | Scope | Duration | Success Criteria |
|-------|-------|----------|------------------|
| **P0: Foundation** | Entity definitions, storage adapters | 1 week | Unit tests pass |
| **P1: MCP Tools** | Steering and breadcrumb tools | 1 week | Integration tests pass |
| **P2: Local Pruning** | Plugin with local heuristics | 2 weeks | E2E tests pass |
| **P3: Conditional Steering** | Frontmatter extension, migration | 1 week | All steering files migrated |
| **P4: Pruning Server** | Separate instance for decisions | 2 weeks | Full system operational |
| **P5: Optimization** | Tuning, monitoring, refinement | Ongoing | Metrics within targets |

### 6.2 Feature Flags

```yaml
feature_flags:
  context_management:
    enabled: true
    
    # Phase rollout
    local_pruning: true        # P2
    conditional_steering: true  # P3
    pruning_server: false       # P4 (disabled until ready)
    
    # Safety limits
    max_prune_per_turn: 10     # Never prune more than 10 items per turn
    min_keep_turns: 3          # Always keep last 3 turns
    dry_run: false             # Log decisions without applying
```

### 6.3 Rollback Plan

If issues are detected:
1. Set `dry_run: true` to disable pruning while keeping monitoring
2. Set `enabled: false` to fully disable context management
3. Clear breadcrumbs: `kdo mcp call clear_breadcrumbs`
4. Restart session to reset steering state

---

## 7. Appendices

### 7.1 Glossary

| Term | Definition |
|------|------------|
| **Context window** | Maximum tokens a model can process in a single request |
| **Turn boundary** | The point between user message and assistant response |
| **Steering file** | Markdown document providing AI guidance and standards |
| **Breadcrumb** | Summary of pruned content for awareness preservation |
| **Token** | Unit of text processing (~4 characters in English) |
| **MCP** | Model Context Protocol - standard for AI tool integration |

### 7.2 References

- [OpenCode Plugin Documentation](https://opencode.ai/docs/plugins)
- [Model Context Protocol Specification](https://modelcontextprotocol.io)
- [kdo Architecture Document](../development/ARCHITECTURE.md)
- [kdo MCP Server Documentation](../development/MCP-SERVER.md)
- [Claude Context Window Documentation](https://docs.anthropic.com/claude/docs/context-windows)

### 7.3 Open Questions

1. **Pruning server model selection**: Should we use claude-sonnet or a smaller/cheaper model for pruning decisions?
2. **Cross-session breadcrumbs**: Should breadcrumbs persist across sessions for long-running projects?
3. **User override**: Should users be able to "pin" content to prevent pruning?
4. **Steering file versioning**: How do we handle steering file updates mid-session?
5. **Multi-repo support**: How does context management work when switching between repositories?

### 7.4 Decision Log

| Date | Decision | Rationale |
|------|----------|-----------|
| 2026-01 | Autonomous over interactive | Users should not be interrupted during flow state |
| 2026-01 | Breadcrumbs over full replay | Full content replay defeats purpose of pruning |
| 2026-01 | Separate pruning server | Isolates meta-decisions from main conversation |
| 2026-01 | Extended frontmatter | Backward compatible with existing steering files |
