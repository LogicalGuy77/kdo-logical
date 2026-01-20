# Design Document: Container Go Toolchain Sync

## Overview

This design describes the implementation of automatic Go toolchain synchronization for the KodeOps container. The feature enables the container to detect the required Go version from the mounted workspace's `go.mod` file and automatically download, cache, and activate the correct Go toolchain at container startup.

The solution leverages Go's official download infrastructure and implements a caching layer to ensure fast subsequent startups. It integrates seamlessly with the existing entrypoint script and follows the 12-factor app principles by supporting environment variable overrides.

### Key Design Decisions

1. **Entrypoint-based approach**: All toolchain sync logic runs in the entrypoint script before the main command executes, ensuring the correct Go version is available for any subsequent operations.

2. **Shell script implementation**: The sync logic is implemented in bash within `entrypoint.sh` to avoid bootstrap problems (needing Go to compile Go version detection code).

3. **Cache-first strategy**: Downloaded toolchains are cached in `/root/.kdo/toolchains/` which persists via the `~/.kdo` volume mount, making subsequent startups fast.

4. **Graceful degradation**: If toolchain detection or download fails, the container falls back to the base Go version rather than failing to start.

## Architecture

```mermaid
flowchart TD
    A[Container Start] --> A1[Phase 1: Environment Validation]
    A1 --> A2[Display: ━━━ Environment Validation ━━━]
    A2 --> B{KDO_GO_VERSION set?}
    
    B -->|Yes, specific version| C[Use specified version]
    B -->|Yes, "base"| D[Use base Go version]
    B -->|No| E1[Phase 2: Go Toolchain Sync]
    
    E1 --> E2[Display: ━━━ Go Toolchain Sync ━━━]
    E2 --> E{/workspace/go.mod exists?}
    
    E -->|No| D
    E -->|Yes| F[Parse go.mod]
    
    F --> F1[Display: Detecting Go version...]
    F1 --> G{toolchain directive?}
    G -->|Yes| H[Extract toolchain version]
    G -->|No| I{go directive?}
    I -->|Yes| J[Extract go version]
    I -->|No| D
    
    H --> K[Display: Found toolchain goX.Y.Z]
    J --> K
    C --> K
    
    K --> L{Version matches base?}
    L -->|Yes| M[Use base Go]
    L -->|No| N{Cached in /root/.kdo/toolchains?}
    
    N -->|Yes| N1[Display: Using cached toolchain]
    N1 --> O[Use cached toolchain]
    N -->|No| P1[Display: Downloading...]
    P1 --> P[Download from go.dev with progress bar]
    
    P --> Q{Download successful?}
    Q -->|Yes| R[Extract to cache]
    Q -->|No| S[Display warning, use base]
    
    R --> O
    O --> T[Update PATH]
    M --> T
    S --> T
    D --> T
    
    T --> U[Verify: go version]
    U --> U1[Display: ✓ Go toolchain ready]
    U1 --> V1[Phase 3: Development Setup]
    V1 --> V2[Display: ━━━ Development Setup ━━━]
    V2 --> V{magefiles/ exists?}
    V -->|Yes| W[Display: Running mage setup...]
    W --> W1[Run mage setup]
    V -->|No| X{Makefile with setup?}
    X -->|Yes| Y[Display: Running make setup...]
    Y --> Y1[Run make setup]
    X -->|No| Z[Skip setup]
    
    W1 --> Z1[Phase 4: Ready]
    Y1 --> Z1
    Z --> Z1
    Z1 --> Z2[Display: ━━━ KodeOps Ready ━━━]
    Z2 --> AA[Execute main command]
```

## Components and Interfaces

### Component 1: Go Version Detector

**Purpose**: Parse go.mod and extract the required Go version.

**Location**: Functions within `docker/entrypoint.sh`

**Interface**:
```bash
# detect_go_version <go_mod_path>
# Returns: Go version string (e.g., "1.24.12") or empty string if not found
# Exit code: 0 on success, 1 on parse error

detect_go_version() {
    local go_mod_path="$1"
    # Implementation details below
}
```

**Behavior**:
1. Check if file exists
2. Look for `toolchain go<version>` line first (preferred)
3. Fall back to `go <version>` line
4. Return extracted version or empty string

### Component 2: Toolchain Cache Manager

**Purpose**: Manage the local cache of downloaded Go toolchains.

**Location**: Functions within `docker/entrypoint.sh`

**Interface**:
```bash
# Cache directory structure
TOOLCHAIN_CACHE="/root/.kdo/toolchains"

# is_toolchain_cached <version>
# Returns: 0 if cached, 1 if not
is_toolchain_cached() {
    local version="$1"
    # Check if /root/.kdo/toolchains/go${version}/bin/go exists
}

# get_cached_toolchain_path <version>
# Returns: Path to cached toolchain root
get_cached_toolchain_path() {
    local version="$1"
    echo "${TOOLCHAIN_CACHE}/go${version}"
}
```

### Component 3: Toolchain Downloader

**Purpose**: Download and extract Go toolchains from the official Go download server.

**Location**: Functions within `docker/entrypoint.sh`

**Interface**:
```bash
# download_toolchain <version>
# Downloads and extracts Go toolchain to cache
# Returns: 0 on success, 1 on failure

download_toolchain() {
    local version="$1"
    local arch=$(detect_architecture)
    local url="https://go.dev/dl/go${version}.linux-${arch}.tar.gz"
    # Download and extract to cache
}

# detect_architecture
# Returns: "amd64" or "arm64"
detect_architecture() {
    case $(uname -m) in
        x86_64) echo "amd64" ;;
        aarch64) echo "arm64" ;;
        *) echo "amd64" ;;  # Default fallback
    esac
}
```

### Component 4: Toolchain Activator

**Purpose**: Configure the environment to use a specific Go toolchain.

**Location**: Functions within `docker/entrypoint.sh`

**Interface**:
```bash
# activate_toolchain <toolchain_path>
# Updates PATH to use the specified toolchain
# Returns: 0 on success, 1 if toolchain invalid

activate_toolchain() {
    local toolchain_path="$1"
    # Prepend toolchain bin to PATH
    # Verify with go version
}
```

### Component 5: Development Setup Runner

**Purpose**: Run standard development setup commands after toolchain is ready.

**Location**: Functions within `docker/entrypoint.sh`

**Interface**:
```bash
# run_dev_setup
# Detects and runs appropriate setup command
# Returns: 0 on success or no setup needed, 1 on failure (non-fatal)

run_dev_setup() {
    # Check for magefiles/ -> mage setup
    # Check for Makefile with setup target -> make setup
    # Otherwise skip
}
```

### Component 6: Progress Reporter

**Purpose**: Provide real-time feedback to the user during container preparation phases.

**Location**: Functions within `docker/entrypoint.sh`

**Interface**:
```bash
# Status message functions with consistent formatting
# Uses color codes for visual distinction

print_phase() {
    local phase="$1"
    echo -e "${CYAN}━━━ ${phase} ━━━${NC}"
}

print_step() {
    local step="$1"
    echo -e "${BLUE}→ ${step}${NC}"
}

print_progress() {
    local message="$1"
    echo -e "  ${message}"
}

print_success() {
    local message="$1"
    echo -e "${GREEN}✓ ${message}${NC}"
}

print_warning() {
    local message="$1"
    echo -e "${YELLOW}⚠ ${message}${NC}"
}

print_error() {
    local message="$1"
    echo -e "${RED}✗ ${message}${NC}"
}
```

**Progress Phases**:

1. **Environment Validation Phase**
   ```
   ━━━ Environment Validation ━━━
   → Checking required environment variables...
   ✓ OPENROUTER_API_KEY is set
   ✓ GITHUB_TOKEN is set
   ⚠ TAVILY_API_KEY not set - Web search will be disabled
   ```

2. **Go Toolchain Sync Phase**
   ```
   ━━━ Go Toolchain Sync ━━━
   → Detecting Go version from /workspace/go.mod...
     Found: toolchain go1.24.12
   → Checking toolchain cache...
     Cache miss - downloading go1.24.12
   → Downloading Go 1.24.12 for linux/amd64...
     Downloading from https://go.dev/dl/go1.24.12.linux-amd64.tar.gz
     [████████████████████████████████] 100%
   → Extracting to /root/.kdo/toolchains/go1.24.12...
   ✓ Go toolchain ready: go1.24.12
   ```

3. **Development Setup Phase**
   ```
   ━━━ Development Setup ━━━
   → Detected magefiles/ - running mage setup...
     Installing golangci-lint...
   ✓ Development setup complete
   ```

4. **Ready Phase**
   ```
   ━━━ KodeOps Ready ━━━
   ✓ Go version: go1.24.12 linux/amd64
   ✓ Workspace: /workspace
   ✓ OpenCode defaults: /root/.opencode
   
   Starting OpenCode...
   ```

**Download Progress Indicator**:

For toolchain downloads, display a progress bar using curl's built-in progress or a custom implementation:

```bash
download_with_progress() {
    local url="$1"
    local output="$2"
    
    # Use curl with progress bar
    curl -# -fSL "$url" -o "$output" 2>&1 | \
        stdbuf -oL tr '\r' '\n' | \
        while IFS= read -r line; do
            # Parse curl progress and display custom format
            if [[ "$line" =~ ([0-9]+)% ]]; then
                local pct="${BASH_REMATCH[1]}"
                local filled=$((pct / 3))
                local empty=$((33 - filled))
                printf "\r     [%s%s] %3d%%" \
                    "$(printf '█%.0s' $(seq 1 $filled))" \
                    "$(printf '░%.0s' $(seq 1 $empty))" \
                    "$pct"
            fi
        done
    echo  # Newline after progress bar
}
```

## Data Models

### Go Version Format

Go versions follow the pattern `<major>.<minor>.<patch>` where:
- Major: Currently always 1
- Minor: Feature release number (e.g., 24)
- Patch: Bug fix release number (e.g., 3)

Examples: `1.24.12`, `1.23.4`, `1.22.0`

### Cache Directory Structure

```
/root/.kdo/
└── toolchains/
    ├── go1.24.12/
    │   ├── bin/
    │   │   ├── go
    │   │   └── gofmt
    │   ├── src/
    │   ├── pkg/
    │   └── ...
    ├── go1.23.4/
    │   └── ...
    └── go1.22.0/
        └── ...
```

### Environment Variables

| Variable | Purpose | Default |
|----------|---------|---------|
| `KDO_GO_VERSION` | Override automatic version detection | (not set) |
| `KDO_GO_SKIP_SETUP` | Skip development setup commands | (not set) |
| `TOOLCHAIN_CACHE` | Cache directory path | `/root/.kdo/toolchains` |

### go.mod Parsing Patterns

```
# Toolchain directive (preferred)
toolchain go1.24.12

# Go directive (fallback)
go 1.24.0
```

Regex patterns:
- Toolchain: `^toolchain\s+go([0-9]+\.[0-9]+\.?[0-9]*)$`
- Go directive: `^go\s+([0-9]+\.[0-9]+\.?[0-9]*)$`



## Correctness Properties

*A property is a characteristic or behavior that should hold true across all valid executions of a system—essentially, a formal statement about what the system should do. Properties serve as the bridge between human-readable specifications and machine-verifiable correctness guarantees.*

### Property 1: go.mod Version Extraction Round-Trip

*For any* valid go.mod file containing either a `toolchain go<version>` directive or a `go <version>` directive, the version detector SHALL extract the correct version string, and the extracted version SHALL match the version specified in the directive.

**Validates: Requirements 1.1, 1.2, 1.3**

### Property 2: Cache Lookup Correctness

*For any* cache directory state containing zero or more Go toolchain versions, and *for any* requested version, the cache lookup function SHALL return true if and only if the directory `/root/.kdo/toolchains/go<version>/bin/go` exists and is executable.

**Validates: Requirements 2.3, 3.3**

### Property 3: Cache Path Generation

*For any* valid Go version string, the cache path generator SHALL produce a path of the form `/root/.kdo/toolchains/go<version>` where `<version>` exactly matches the input version string.

**Validates: Requirements 3.4**

### Property 4: PATH Configuration Correctness

*For any* toolchain path, after activation, the PATH environment variable SHALL have the toolchain's `bin` directory prepended, and `which go` SHALL resolve to the activated toolchain's go binary.

**Validates: Requirements 2.4**

### Property 5: Setup Detection Logic

*For any* workspace directory state, the setup detector SHALL return "mage" if `/workspace/magefiles/` exists, "make" if `/workspace/Makefile` exists with a setup target and magefiles doesn't exist, or "none" otherwise.

**Validates: Requirements 4.4**

### Property 6: Download URL Generation

*For any* valid Go version string and *for any* supported architecture (amd64, arm64), the download URL generator SHALL produce a URL of the form `https://go.dev/dl/go<version>.linux-<arch>.tar.gz` where the architecture matches the detected system architecture.

**Validates: Requirements 6.1, 6.2**

### Property 7: Environment Variable Override

*For any* value of `KDO_GO_VERSION` that matches the pattern `<major>.<minor>.<patch>`, the version resolver SHALL return that version without consulting go.mod. *For any* value that does not match this pattern (except "base"), the resolver SHALL fall back to go.mod detection.

**Validates: Requirements 7.1, 7.3**

## Error Handling

### Parse Errors

| Error Condition | Behavior | User Message |
|-----------------|----------|--------------|
| go.mod not found | Use base Go version | `⚠ No go.mod found, using base Go version` |
| go.mod parse failure | Use base Go version | `⚠ Could not parse go.mod, using base Go version` |
| Invalid version format | Use base Go version | `⚠ Invalid Go version format, using base Go version` |

### Download Errors

| Error Condition | Behavior | User Message |
|-----------------|----------|--------------|
| Network unreachable | Use base Go version | `⚠ Cannot reach go.dev, using base Go version` |
| Download timeout | Use base Go version | `⚠ Download timed out, using base Go version` |
| Invalid archive | Use base Go version | `⚠ Downloaded archive is invalid, using base Go version` |
| Disk full | Use base Go version | `⚠ Insufficient disk space for toolchain, using base Go version` |

### Verification Errors

| Error Condition | Behavior | User Message |
|-----------------|----------|--------------|
| Toolchain corrupt | Re-download or use base | `⚠ Cached toolchain is corrupt, re-downloading...` |
| go version fails | Use base Go version | `⚠ Toolchain verification failed, using base Go version` |

### Setup Errors

| Error Condition | Behavior | User Message |
|-----------------|----------|--------------|
| mage setup fails | Continue startup | `⚠ mage setup failed, continuing...` |
| make setup fails | Continue startup | `⚠ make setup failed, continuing...` |

## Testing Strategy

### Unit Tests

Unit tests focus on the pure functions that can be tested in isolation:

1. **Version parsing tests**: Test `detect_go_version` with various go.mod content
   - Valid toolchain directive
   - Valid go directive only
   - Both directives (toolchain takes precedence)
   - Empty file
   - Malformed content

2. **Cache path tests**: Test `get_cached_toolchain_path` with various versions
   - Standard versions (1.24.12)
   - Two-part versions (1.24)
   - Edge cases

3. **Architecture detection tests**: Test `detect_architecture` output mapping
   - x86_64 → amd64
   - aarch64 → arm64
   - Unknown → amd64 (default)

4. **URL generation tests**: Test download URL construction
   - Various versions and architectures
   - URL format validation

5. **Version validation tests**: Test version format validation
   - Valid formats
   - Invalid formats
   - Edge cases ("base", empty, etc.)

### Property-Based Tests

Property-based tests use generated inputs to verify universal properties:

1. **go.mod parsing property test**
   - Generate random valid go.mod content with version directives
   - Verify extracted version matches input
   - **Feature: container-go-toolchain-sync, Property 1: go.mod Version Extraction Round-Trip**

2. **Cache path property test**
   - Generate random valid version strings
   - Verify path format is consistent
   - **Feature: container-go-toolchain-sync, Property 3: Cache Path Generation**

3. **URL generation property test**
   - Generate random versions and architectures
   - Verify URL format is correct
   - **Feature: container-go-toolchain-sync, Property 6: Download URL Generation**

4. **Environment override property test**
   - Generate random version strings (valid and invalid)
   - Verify override behavior matches specification
   - **Feature: container-go-toolchain-sync, Property 7: Environment Variable Override**

### Integration Tests

Integration tests verify the complete flow in a container environment:

1. **Toolchain sync flow**: Start container with workspace containing go.mod, verify correct Go version is active
2. **Cache persistence**: Start container, download toolchain, restart, verify cache is used
3. **Fallback behavior**: Start container with invalid go.mod, verify base version is used
4. **Setup execution**: Start container with magefiles/, verify mage setup runs

### Test Configuration

- Property-based tests: Minimum 100 iterations per property
- Integration tests: Require `KDO_INTEGRATION=1` environment variable
- All tests tagged appropriately for selective execution

### Test File Organization

```
test/
├── toolchain_sync_test.go          # Unit tests for parsing/path functions
├── toolchain_sync_property_test.go # Property-based tests (requires -tags=property)
└── integration/
    └── toolchain_sync_test.go      # Integration tests (requires -tags=integration)
```
