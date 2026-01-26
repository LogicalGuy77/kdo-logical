# Design Document: Git Hooks Automation

## Overview

This design document describes the implementation of automated Git hooks for the kdo project. The feature provides a Mage-based mechanism to install, manage, and execute pre-commit and pre-push hooks that enforce code quality standards before commits and pushes.

The implementation follows the project's build system isolation principle, with all hook management code residing in the `magefiles/` directory. Hook scripts are minimal shell wrappers that invoke Mage targets, keeping the actual logic in Go.

### Key Design Decisions

1. **Mage Namespace Pattern**: Use `Hooks` namespace (e.g., `mage hooks:install`) consistent with existing patterns
2. **Marker-Based Sections**: Use `# KDO-HOOKS-START` / `# KDO-HOOKS-END` markers to identify managed content
3. **Append-Only Installation**: Preserve existing hooks (like Git LFS) by appending rather than overwriting
4. **Subprocess Execution**: Hook scripts invoke `mage` CLI rather than embedding Go code
5. **Build System Isolation**: All code in `magefiles/` with no imports from main codebase

## Architecture

```mermaid
graph TB
    subgraph "Developer Workflow"
        GC[git commit] --> PCH[Pre-Commit Hook]
        GP[git push] --> PPH[Pre-Push Hook]
    end
    
    subgraph "Hook Scripts (.git/hooks/)"
        PCH --> |invokes| MAGE1[mage hooks:preCommit]
        PPH --> |invokes| MAGE2[mage hooks:prePush]
    end
    
    subgraph "Mage Targets (magefiles/)"
        MAGE1 --> LF[Lint.Fmt]
        MAGE1 --> LC[Lint.Check]
        MAGE2 --> BB[Build.Binary]
        MAGE2 --> TU[Test.Unit]
    end
    
    subgraph "Hook Management"
        HI[mage hooks:install] --> HM[Hook Manager]
        HU[mage hooks:uninstall] --> HM
        HS[mage hooks:status] --> HM
        HM --> GHD[.git/hooks/]
    end
```

### Component Interaction Flow

1. **Installation Flow**: `mage hooks:install` → Hook Manager reads existing hooks → Generates hook scripts with markers → Writes to `.git/hooks/`
2. **Commit Flow**: `git commit` → Shell script in `.git/hooks/pre-commit` → `mage hooks:preCommit` → `lint:fmt` + `lint:check`
3. **Push Flow**: `git push` → Shell script in `.git/hooks/pre-push` → `mage hooks:prePush` → `build:binary` + `test:unit`

## Components and Interfaces

### Hooks Namespace

New Mage namespace for hook management operations.

```go
//go:build mage

package main

import "github.com/actualyze-ai/mage/mg"

type Hooks mg.Namespace

// Install creates pre-commit and pre-push hooks in .git/hooks/
func (Hooks) Install() error

// Uninstall removes kdo-managed hook sections from .git/hooks/
func (Hooks) Uninstall() error

// Status displays the current state of installed hooks
func (Hooks) Status() error

// PreCommit runs pre-commit checks (called by hook script)
func (Hooks) PreCommit() error

// PrePush runs pre-push checks (called by hook script)
func (Hooks) PrePush() error
```

### Hook Manager Functions

Internal functions for hook file operations.

```go
//go:build mage

package main

// findGitHooksDir locates the .git/hooks directory
// Returns error if not in a Git repository
func findGitHooksDir() (string, error)

// readHookFile reads existing hook content, returns empty string if not exists
func readHookFile(hooksDir, hookName string) (string, error)

// writeHookFile writes hook content with proper permissions (0755)
func writeHookFile(hooksDir, hookName, content string) error

// hasKdoSection checks if hook file contains kdo-managed section
func hasKdoSection(content string) bool

// extractKdoSection extracts the kdo-managed section from hook content
func extractKdoSection(content string) string

// removeKdoSection removes kdo-managed section, preserving other content
func removeKdoSection(content string) string

// generatePreCommitScript generates the pre-commit hook script content
func generatePreCommitScript() string

// generatePrePushScript generates the pre-push hook script content
func generatePrePushScript() string
```

### Hook Script Templates

The generated hook scripts are minimal shell wrappers:

**Pre-Commit Hook Template:**
```bash
#!/bin/sh
# KDO-HOOKS-START
# Managed by kdo - do not edit this section manually
# Run: mage hooks:uninstall to remove

if ! command -v mage >/dev/null 2>&1; then
    echo "Error: mage not found. Install with: go install github.com/actualyze-ai/mage@latest"
    exit 1
fi

mage hooks:preCommit
exit_code=$?
if [ $exit_code -ne 0 ]; then
    exit $exit_code
fi
# KDO-HOOKS-END
```

**Pre-Push Hook Template:**
```bash
#!/bin/sh
# KDO-HOOKS-START
# Managed by kdo - do not edit this section manually
# Run: mage hooks:uninstall to remove

if ! command -v mage >/dev/null 2>&1; then
    echo "Error: mage not found. Install with: go install github.com/actualyze-ai/mage@latest"
    exit 1
fi

mage hooks:prePush
exit_code=$?
if [ $exit_code -ne 0 ]; then
    exit $exit_code
fi
# KDO-HOOKS-END
```

## Data Models

### Constants

```go
const (
    kdoHooksStartMarker = "# KDO-HOOKS-START"
    kdoHooksEndMarker   = "# KDO-HOOKS-END"
    hookFilePermissions = 0755
)
```

### Hook Types

```go
type hookType string

const (
    hookPreCommit hookType = "pre-commit"
    hookPrePush   hookType = "pre-push"
)
```

### Hook Status

```go
type hookStatus struct {
    Name      hookType
    Installed bool
    Targets   []string // Mage targets this hook executes
}
```



## Correctness Properties

*A property is a characteristic or behavior that should hold true across all valid executions of a system—essentially, a formal statement about what the system should do. Properties serve as the bridge between human-readable specifications and machine-verifiable correctness guarantees.*

Based on the prework analysis, the following properties have been identified for property-based testing:

### Property 1: Installation Creates Executable Hook Files

*For any* valid Git repository, when `hooks:install` is executed, both pre-commit and pre-push hook files SHALL exist in the `.git/hooks/` directory with executable permissions (0755).

**Validates: Requirements 1.1, 1.5**

### Property 2: Content Preservation on Installation

*For any* existing hook file content (including Git LFS hooks, custom scripts, or other tool-managed sections), when `hooks:install` is executed, the original content SHALL be preserved in the resulting hook file.

**Validates: Requirements 1.3, 4.6**

### Property 3: Content Preservation on Uninstallation

*For any* hook file containing both kdo-managed sections and non-kdo content, when `hooks:uninstall` is executed, all non-kdo content SHALL be preserved while kdo-managed sections (between `KDO-HOOKS-START` and `KDO-HOOKS-END` markers) SHALL be removed.

**Validates: Requirements 2.1, 2.2**

### Property 4: Install-Uninstall Round Trip

*For any* hook file with existing non-kdo content, executing `hooks:install` followed by `hooks:uninstall` SHALL result in a file equivalent to the original (with only the non-kdo content remaining).

**Validates: Requirements 1.3, 2.1, 2.2**

### Property 5: Generated Scripts Contain Required Elements

*For any* generated hook script, the content SHALL contain:
- The `KDO-HOOKS-START` marker at the beginning of the kdo section
- The `KDO-HOOKS-END` marker at the end of the kdo section
- A mage availability check
- The appropriate mage target invocation (`hooks:preCommit` or `hooks:prePush`)

**Validates: Requirements 6.1, 6.2**

### Property 6: Marker Section Extraction Correctness

*For any* string containing `KDO-HOOKS-START` and `KDO-HOOKS-END` markers, the `extractKdoSection` function SHALL return exactly the content between these markers (inclusive), and `removeKdoSection` SHALL return the string with this section removed.

**Validates: Requirements 2.1, 6.2**

## Error Handling

### Git Repository Detection

```go
func findGitHooksDir() (string, error) {
    // Check for .git directory in current or parent directories
    // Return descriptive error if not found:
    // "not a git repository (or any parent up to mount point)"
}
```

### Mage Availability Check

The generated hook scripts include a mage availability check:

```bash
if ! command -v mage >/dev/null 2>&1; then
    echo "Error: mage not found. Install with: go install github.com/actualyze-ai/mage@latest"
    exit 1
fi
```

### File Permission Errors

```go
func writeHookFile(hooksDir, hookName, content string) error {
    // Handle permission denied errors with helpful message
    // Suggest: "Check directory permissions or run with appropriate privileges"
}
```

### Hook Execution Failures

The hook scripts propagate exit codes from mage targets:

```bash
mage hooks:preCommit
exit_code=$?
if [ $exit_code -ne 0 ]; then
    exit $exit_code
fi
```

This ensures:
- Lint failures abort commits with non-zero exit
- Build/test failures abort pushes with non-zero exit
- Error messages from mage are displayed to the user

## Testing Strategy

### Dual Testing Approach

This feature requires both unit tests and property-based tests:

- **Unit tests**: Verify specific examples, edge cases, and error conditions
- **Property tests**: Verify universal properties across all inputs

### Unit Tests

Unit tests should cover:

1. **Git repository detection**
   - Test in valid Git repository
   - Test in non-Git directory (error case)

2. **Hook file operations**
   - Read existing hook file
   - Read non-existent hook file (returns empty)
   - Write hook file with correct permissions

3. **Marker detection and manipulation**
   - Detect kdo section in file with markers
   - Detect absence of kdo section
   - Extract kdo section content
   - Remove kdo section preserving other content

4. **Script generation**
   - Pre-commit script contains correct targets
   - Pre-push script contains correct targets
   - Scripts include mage availability check

5. **Integration scenarios**
   - Install in clean repository
   - Install with existing Git LFS hooks
   - Uninstall with mixed content
   - Status reporting accuracy

### Property-Based Tests

Property-based tests using gopter library:

1. **Property 1: Installation Creates Executable Hook Files**
   - Generate random valid repository states
   - Execute install
   - Verify both hook files exist with 0755 permissions
   - Minimum 100 iterations

2. **Property 2: Content Preservation on Installation**
   - Generate random existing hook content (ASCII strings, shell scripts)
   - Execute install
   - Verify original content is present in result
   - Minimum 100 iterations

3. **Property 3: Content Preservation on Uninstallation**
   - Generate random non-kdo content + kdo section
   - Execute uninstall
   - Verify non-kdo content preserved, kdo section removed
   - Minimum 100 iterations

4. **Property 4: Install-Uninstall Round Trip**
   - Generate random existing hook content
   - Execute install then uninstall
   - Verify result equals original content
   - Minimum 100 iterations

5. **Property 5: Generated Scripts Contain Required Elements**
   - Generate pre-commit and pre-push scripts
   - Verify all required elements present
   - Minimum 100 iterations (with different hook types)

6. **Property 6: Marker Section Extraction Correctness**
   - Generate random strings with markers
   - Verify extract returns correct section
   - Verify remove returns correct remainder
   - Minimum 100 iterations

### Test Configuration

```go
//go:build mage && property

package main

import (
    "testing"
    "github.com/leanovate/gopter"
    "github.com/leanovate/gopter/gen"
    "github.com/leanovate/gopter/prop"
)

// Feature: git-hooks-automation, Property 1: Installation creates executable hook files
func TestProperty_InstallationCreatesExecutableHookFiles(t *testing.T) {
    properties := gopter.NewProperties(gopter.DefaultTestParameters())
    properties.Property("install creates executable hooks", prop.ForAll(
        // ... property implementation
    ))
    properties.TestingRun(t)
}
```

### Test File Organization

```
magefiles/
├── hooks.go              # Hook management implementation
├── hooks_test.go         # Unit tests (build tag: mage)
└── hooks_property_test.go # Property tests (build tag: mage,property)
```

### Running Tests

```bash
# Unit tests
mage test:unit

# Property tests
mage test:property

# All tests
mage test:all
```
