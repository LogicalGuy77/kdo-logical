# Design Document: Go Toolchain & Project Isolation Setup

## Overview

This design document outlines the specific environmental setup and configuration changes needed to achieve Go toolchain and project isolation in the KodeOps repository. The focus is on **direct file modifications**, **build system improvements**, and **Go best practices** to ensure clean, reproducible builds across macOS, Linux, and CI environments.

This is about **improving the current project setup** through:
1. File modifications (go.mod, Makefile, CI configs)
2. Creating missing configuration files (tools.go)
3. Updating build scripts and documentation
4. Ensuring zero-magic developer experience

## Architecture

The solution involves direct modifications to project files:

```mermaid
graph TB
    A[Current Project State] --> B[File Modifications]
    B --> C[go.mod Updates]
    B --> D[tools.go Creation]
    B --> E[Makefile Updates]
    B --> F[CI Config Updates]
    B --> G[Documentation Updates]

    C --> H[Improved Project]
    D --> H
    E --> H
    F --> H
    G --> H

    H --> I[Zero-Magic Setup]
    H --> J[Reproducible Builds]
    H --> K[Platform Independence]
```

## Current State Analysis

### ✅ Already Compliant

1. **Go Toolchain Pinning**:
   - `go.mod` has `go 1.24.0` and `toolchain go1.24.12` ✅
   - Exact toolchain version specified ✅

2. **Dependency Management**:
   - All dependencies have explicit version constraints ✅
   - `go.sum` exists with checksums ✅
   - No vendoring detected ✅

3. **Build System Foundation**:
   - Comprehensive Makefile exists ✅
   - No Docker requirements for basic operations ✅

### ⚠️ Needs Improvement

1. **Development Tools Isolation**:
   - Missing `tools.go` file ⚠️
   - Makefile uses global tool assumptions ⚠️
   - Tools not pinned to specific versions ⚠️

2. **CI Configuration**:
   - Hardcoded Go version in CI ⚠️
   - Manual tool installation in CI ⚠️

## Go Version Control Mechanism

**Key Insight**: When using `go run <module>@<version>`, there are **two separate versions**:

1. **Go Toolchain Version**: Controlled by `toolchain go1.24.12` in go.mod
2. **Tool Version**: Controlled by `@version` in the `go run` command

**How it works:**
```bash
# When you run this command:
go run github.com/golangci/golangci-lint/cmd/golangci-lint@v1.55.2

# Go automatically:
# 1. Uses Go 1.24.12 (from toolchain directive in go.mod)
# 2. Downloads golangci-lint v1.55.2 (from @version)
# 3. Runs golangci-lint v1.55.2 using Go 1.24.12
```

**Verification Commands:**
```bash
# Check which Go version is being used
go version
# Output: go version go1.24.12 darwin/arm64

# Check project's required Go version
grep "^toolchain" go.mod
# Output: toolchain go1.24.12

# These should match for consistency
```

## Components and Implementation

### 1. Development Tools Isolation

**Create `tools.go`** to pin development tool versions:

```go
//go:build tools

package main

import (
    _ "github.com/golangci/golangci-lint/cmd/golangci-lint"
    _ "github.com/securego/gosec/v2/cmd/gosec"
    _ "github.com/jpoles1/gopherbadger"
)
```

**Update `go.mod`** to include tool dependencies:

```go
require (
    // ... existing dependencies

    // Development tools (indirect)
    github.com/golangci/golangci-lint v1.55.2 // indirect
    github.com/securego/gosec/v2 v2.18.2 // indirect
    github.com/jpoles1/gopherbadger v2.8.0 // indirect
)
```

### 2. Makefile Tool Isolation

**Current problematic patterns:**
```makefile
GOLINT=$(shell which golangci-lint || echo "$(shell go env GOPATH)/bin/golangci-lint")
```

**Improved patterns:**
```makefile
# Use go run with module paths for isolated tools
# The @version pins the TOOL version, Go version comes from go.mod toolchain
GOLINT=go run github.com/golangci/golangci-lint/cmd/golangci-lint@v1.55.2
GOSEC=go run github.com/securego/gosec/v2/cmd/gosec@v2.18.2
GOPHERBADGER=go run github.com/jpoles1/gopherbadger@v2.8.0

# Verify Go version matches go.mod
.PHONY: check-go-version
check-go-version:
	@echo "Checking Go version consistency..."
	@go version
	@echo "Project requires: $(shell grep '^toolchain' go.mod | cut -d' ' -f2)"

# Ensure tools are available and Go version is correct
.PHONY: tools
tools: check-go-version
	@echo "Downloading development tools..."
	@go mod download
	@go list -f '{{.Dir}}' -m github.com/golangci/golangci-lint/cmd/golangci-lint@v1.55.2 > /dev/null

# Update lint target
lint: tools
	@echo "Running golangci-lint with Go $(shell go version | cut -d' ' -f3)..."
	$(GOLINT) run --config .golangci.yml ./...

# Update security target
security: tools
	@echo "Running security checks with Go $(shell go version | cut -d' ' -f3)..."
	$(GOSEC) ./...

# Update coverage badge target
coverage-badge: test tools
	@echo "Generating coverage badge with Go $(shell go version | cut -d' ' -f3)..."
	$(GOPHERBADGER) -png=false -md="README.md"
```

### 3. CI Configuration Updates

**Update `.github/workflows/ci.yml`:**

```yaml
name: CI

on:
  push:
    branches: [ main, develop ]
  pull_request:
    branches: [ main ]

jobs:
  test:
    runs-on: ubuntu-latest
    steps:
    - uses: actions/checkout@v4

    - name: Set up Go
      uses: actions/setup-go@v4
      with:
        go-version-file: 'go.mod'  # Use version from go.mod instead of hardcoded
        cache: true

    - name: Download dependencies
      run: go mod download

    - name: Run tests
      run: make test

    - name: Run linting
      run: make lint  # Uses project-pinned tools

    - name: Run security checks
      run: make security  # Uses project-pinned tools
```

### 4. Documentation Updates

**Update README.md** to reflect zero-magic setup:

```markdown
## Development Setup

### Prerequisites
- Go 1.24+ (will be auto-downloaded via toolchain directive)

### Quick Start
```bash
git clone https://github.com/actualyze-ai/kdo.git
cd kdo
go build ./...  # Downloads correct Go version and dependencies automatically
```

### Development Commands
```bash
make build      # Build the binary
make test       # Run tests with coverage
make lint       # Run linters (downloads tools automatically)
make clean      # Clean build artifacts
```

No manual tool installation required - all development tools are managed through Go modules.
```

## File Modification Plan

The implementation involves direct modifications to existing project files:

**Files to Create:**
- `tools.go` - Development tool isolation with build constraints

**Files to Modify:**
- `go.mod` - Add development tool dependencies
- `Makefile` - Update tool references to use `go run` pattern
- `.github/workflows/ci.yml` - Use go-version-file instead of hardcoded versions
- `README.md` - Document zero-magic setup process

**Configuration Changes:**

1. **tools.go Structure:**
   - Build constraint: `//go:build tools`
   - Package: `main`
   - Blank imports for all development tools

2. **Makefile Variable Updates:**
   - Replace global tool paths with `go run <module>@<version>`
   - Add verification targets for Go version consistency
   - Add tools availability checks

3. **CI Configuration Updates:**
   - Change from hardcoded Go version to `go-version-file: 'go.mod'`
   - Remove manual tool installation steps
   - Add Go module caching

## Implementation Steps

### Phase 1: Tool Isolation
1. Create `tools.go` with build constraint
2. Add tool dependencies to `go.mod`
3. Update Makefile tool references
4. Test local build process

### Phase 2: CI Integration
1. Update CI configuration to use `go-version-file`
2. Remove manual tool installation steps
3. Test CI build process
4. Verify cross-platform compatibility

### Phase 3: Documentation
1. Update README.md with zero-magic setup instructions
2. Remove manual installation references
3. Add troubleshooting section
4. Update contributing guidelines

### Phase 4: Validation
1. Test on clean macOS environment
2. Test on clean Linux environment
3. Test CI pipeline
4. Verify reproducible builds

## Error Handling

### Common Issues and Solutions

1. **Tool Version Conflicts**:
   - Use exact versions in go.mod
   - Pin tool versions in tools.go imports

2. **Platform Differences**:
   - Use Go's cross-platform build system
   - Avoid platform-specific commands in Makefile

3. **CI Failures**:
   - Use `go-version-file` for consistency
   - Cache Go modules for faster builds

4. **Developer Onboarding**:
   - Clear error messages for missing prerequisites
   - Automated tool downloading via Go modules

## Validation Process

### Commands to Verify Setup

```bash
# Test zero-magic setup
rm -rf ~/.cache/go-build
rm -rf ~/go/pkg/mod
git clone <repo>
cd <repo>
go build ./...  # Should work without any manual setup

# Test tool isolation
make lint       # Should download and use project-pinned tools
make security   # Should work without global installations
make test       # Should run with correct Go version

# Verify Go version consistency
go version                    # Check current Go version
grep "^toolchain" go.mod     # Check required toolchain version
make check-go-version        # Verify they match
```

### Cross-Platform Validation

1. **macOS**: Test with clean Homebrew environment
2. **Linux**: Test with clean Ubuntu container
3. **CI**: Test with GitHub Actions
4. **Windows**: Test with clean Windows environment (if applicable)

### Reproducibility Validation

```bash
# Build on different machines should produce identical results
go build -ldflags="-buildid=" ./...
shasum bin/kdo  # Should be identical across environments
```

This design focuses on **direct, practical improvements** to the current project setup rather than building new systems. The goal is to achieve Python `.venv`-equivalent isolation using Go's native toolchain and module system.
