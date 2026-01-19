# Design Document: Fix Release Binary Artifacts

## Overview

This design addresses the issue where GitHub releases only contain source code instead of compiled binary artifacts. The root cause is a mismatch between the GoReleaser configuration (`owner: actualyze-ai`) and the actual repository location (`actualyze-ai/kdo`). This fix involves updating configuration files and documentation to ensure binary artifacts are properly published to GitHub Releases.

## Architecture

The release pipeline consists of three main components that must be aligned:

```mermaid
graph TD
    A[Git Tag Push] --> B[GitHub Actions Workflow]
    B --> C[CI Job]
    C --> D{CI Passed?}
    D -->|Yes| E[Release Job - GoReleaser]
    D -->|Yes| F[Docker Job - Buildx]
    E --> G[GitHub Releases<br/>actualyze-ai/kdo]
    F --> H[GHCR<br/>ghcr.io/actualyze-ai/kdo]
    
    style G fill:#f96,stroke:#333
    style H fill:#9f6,stroke:#333
```

**Current State:**
- Docker images → `ghcr.io/actualyze-ai/kdo` ✅ (correct)
- Binary releases → `actualyze-ai/kdo` ❌ (incorrect)

**Target State:**
- Docker images → `ghcr.io/actualyze-ai/kdo` ✅
- Binary releases → `actualyze-ai/kdo` ✅

## Components and Interfaces

### Component 1: GoReleaser Configuration

**File:** `.goreleaser.yml`

**Current Configuration:**
```yaml
release:
  github:
    owner: actualyze-ai  # INCORRECT
    name: kdo
```

**Target Configuration:**
```yaml
release:
  github:
    owner: actualyze-ai  # CORRECT
    name: kdo
```

**Interface:** GoReleaser reads this configuration and uses the GitHub API to create releases and upload artifacts.

### Component 2: Documentation Updates

**Files to Update:**
- `docs/RELEASE.md` - Release guide with workflow URLs
- `README.md` - Installation instructions and repository links

**Changes Required:**
1. Replace all `actualyze-ai/kdo` references with `actualyze-ai/kdo`
2. Add binary installation instructions to README.md

### Component 3: Binary Installation Instructions

**New Section in README.md:**

The installation instructions will provide:
1. Direct download links for each platform
2. Extraction commands
3. Executable permission setup
4. Optional system-wide installation via `kdo install`

## Data Models

No new data models are required. This fix only modifies configuration and documentation.

## Correctness Properties

*A property is a characteristic or behavior that should hold true across all valid executions of a system—essentially, a formal statement about what the system should do. Properties serve as the bridge between human-readable specifications and machine-verifiable correctness guarantees.*

### Property Analysis

Most acceptance criteria in this spec relate to configuration correctness and documentation content, which are best verified through manual review or simple validation scripts rather than property-based testing.

**Property 1: Repository Owner Consistency**

*For any* release configuration file in the repository, all GitHub repository owner references SHALL be `actualyze-ai`.

**Validates: Requirements 1.1, 1.2, 4.1**

**Property 2: Documentation URL Consistency**

*For any* documentation file containing GitHub URLs, all repository references SHALL point to `actualyze-ai/kdo`.

**Validates: Requirements 2.1, 2.2, 2.3**

### Non-Testable Criteria

The following criteria are verified through manual release testing:
- 1.3: Binary archives included in release (requires actual release)
- 1.4: Checksums file included (requires actual release)
- 3.1-3.6: Installation instructions (documentation review)
- 4.2, 4.3: Release verification (manual testing)

## Error Handling

### Configuration Errors

If GoReleaser configuration is invalid:
- `mage release:check` will fail with descriptive error
- CI pipeline will catch errors before release

### Release Failures

If release job fails after fix:
- Check GitHub Actions logs for specific error
- Verify GITHUB_TOKEN has correct permissions
- Use manual recovery procedures in RELEASE.md

## Testing Strategy

### Validation Approach

Since this is a configuration fix, testing focuses on:

1. **Configuration Validation**
   - Run `mage release:check` to validate GoReleaser config
   - Run `mage release:dry` to test build process locally

2. **Documentation Review**
   - Manual review of all changed documentation
   - Verify all URLs are correct and accessible

3. **End-to-End Validation**
   - Use `mage release:e2e` with a test tag to validate full pipeline
   - Verify binary artifacts appear in GitHub Release
   - Verify checksums.txt is present
   - Test downloading and running binaries

### Test Commands

```bash
# Validate GoReleaser configuration
mage release:check

# Dry-run release build
mage release:dry

# Full end-to-end validation (creates test release)
mage release:e2e
```

### Verification Checklist

After applying the fix:
- [ ] `mage release:check` passes
- [ ] `mage release:dry` completes successfully
- [ ] All documentation URLs point to `actualyze-ai/kdo`
- [ ] Test release includes all 5 binary archives
- [ ] Test release includes checksums.txt
- [ ] Downloaded binary runs correctly
- [ ] `kdo version` shows correct version info
