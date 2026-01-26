# Toolchain Isolation

This document describes the toolchain isolation approach implemented in the KodeOps project, ensuring consistent development environments across all contributors and CI/CD systems.

## Overview

KodeOps implements **zero-magic toolchain isolation** using Go's native toolchain management and module system. This approach eliminates the need for manual tool installation while ensuring consistent versions across all environments.

## Core Principles

### 1. Go Version Management

**Automatic Toolchain Management**: Go 1.21+ includes built-in toolchain management that automatically downloads and uses the correct Go version.

```go
// go.mod
module github.com/actualyze-ai/kdo

go 1.24.9          // Minimum Go version required
toolchain go1.24.11  // Exact Go version to use
```

**Benefits**:
- **Consistency**: Same Go version used everywhere (local, CI, production)
- **Automatic**: No manual Go installation required
- **Isolation**: Each project can use different Go versions
- **Reproducible**: Builds are deterministic across environments

### 2. Development Tool Isolation

**No Global Tool Installation**: All development tools are executed via `go run` with pinned versions.

```makefile
# Tool isolation - use go run with module paths for isolated tools
# The @version pins the TOOL version, Go version comes from go.mod toolchain
# This ensures consistent tool versions across all environments without global installs
GOLINT=go run github.com/golangci/golangci-lint/cmd/golangci-lint@v1.64.8
GOSEC=go run github.com/securego/gosec/v2/cmd/gosec@v2.18.2
GOPHERBADGER=go run github.com/jpoles1/gopherbadger@v2.5.0
```

**Benefits**:
- **Version Locked**: Exact tool versions specified and enforced
- **No Installation**: Tools downloaded automatically on first use
- **Isolated**: Different projects can use different tool versions
- **Cached**: Tools cached locally after first download
- **CI Friendly**: Works identically in CI environments

### 3. Zero Configuration Setup

**Immediate Productivity**: Clone and build - no setup required.

```bash
# This is all you need:
git clone https://github.com/actualyze-ai/kdo.git
cd kdo
go build ./...  # Downloads correct Go version and dependencies automatically
```

## Implementation Details

### Go Version Control

The project uses Go's toolchain management to ensure version consistency:

```go
// go.mod specifies both minimum and exact versions
go 1.24.9          // Minimum version (compatibility requirement)
toolchain go1.24.11  // Exact version (what everyone should use)
```

**How it works**:
1. When you run `go build`, Go checks the `toolchain` directive
2. If your local Go version doesn't match, Go automatically downloads the correct version
3. All subsequent commands use the downloaded toolchain version
4. This happens transparently - no user intervention required

### Development Tool Management

All development tools are managed through the Makefile using `go run` with version pinning:

```makefile
# Linting
lint:
	$(GOLINT) run --config .golangci.yml ./...

# Security scanning  
security:
	$(GOSEC) ./...

# Coverage badge generation
coverage-badge:
	$(GOPHERBADGER) -png=false -md="README.md"
```

**Tool Download Process**:
1. First run: `go run github.com/tool/cmd@version` downloads and caches the tool
2. Subsequent runs: Uses cached version for fast execution
3. Version pinning ensures everyone uses identical tool versions
4. No global installation or PATH management required

### Verification and Troubleshooting

The Makefile includes comprehensive verification commands:

```bash
# Check Go version consistency
make check-go-version

# Verify all tools are available
make tools

# Comprehensive setup verification
make verify-setup

# Diagnose common issues
make troubleshoot
```

## Best Practices

### 1. Version Updates

**Go Version Updates**:
```bash
# Update go.mod
go 1.24.10
toolchain go1.24.12

# Clean and rebuild
make clean
go mod tidy
make build
```

**Tool Version Updates**:
```makefile
# Update tool versions in Makefile
GOLINT=go run github.com/golangci/golangci-lint/cmd/golangci-lint@v1.65.0
```

### 2. CI/CD Integration

**GitHub Actions Example**:
```yaml
- name: Set up Go
  uses: actions/setup-go@v4
  with:
    go-version-file: 'go.mod'  # Uses toolchain directive
    
- name: Build
  run: make build  # Uses isolated tools automatically
```

**Benefits**:
- CI uses exact same Go version as local development
- Tools download automatically in CI
- No need to install or cache tools separately
- Consistent behavior across all environments

### 3. Team Onboarding

**New Developer Setup**:
1. Install Go 1.21+ (any recent version)
2. Clone repository
3. Run `make build`
4. Everything works automatically

**No Manual Steps Required**:
- ❌ Install specific Go version
- ❌ Install golangci-lint globally
- ❌ Install other development tools
- ❌ Configure PATH or environment variables
- ❌ Manage tool versions manually

## Advantages Over Alternative Approaches

### vs. Global Tool Installation

| Approach | Toolchain Isolation | Global Installation |
|----------|-------------------|-------------------|
| **Setup** | Zero configuration | Manual installation |
| **Consistency** | Guaranteed identical versions | Version drift common |
| **CI/CD** | Works automatically | Requires tool caching |
| **Team Sync** | Automatic | Manual coordination |
| **Multiple Projects** | Isolated versions | Version conflicts |

### vs. Docker Development

| Approach | Toolchain Isolation | Docker Dev Environment |
|----------|-------------------|----------------------|
| **Performance** | Native speed | Container overhead |
| **IDE Integration** | Full native support | Limited integration |
| **Resource Usage** | Minimal | High memory/disk usage |
| **Complexity** | Simple Makefile | Dockerfile + compose |
| **Platform Support** | All Go platforms | Docker platforms only |

### vs. Tool Version Managers

| Approach | Toolchain Isolation | Version Managers (gvm, g, etc.) |
|----------|-------------------|--------------------------------|
| **Installation** | Built into Go | Additional tool required |
| **Configuration** | go.mod only | Multiple config files |
| **Automation** | Fully automatic | Manual switching |
| **Reliability** | Go team maintained | Third-party tools |

## Troubleshooting

### Common Issues

**Go Version Mismatch**:
```bash
make check-go-version
# Shows current vs required versions
# Go will auto-download correct version when needed
```

**Tool Download Failures**:
```bash
make tools
# Verifies all tools can be downloaded
# Check network connectivity and proxy settings
```

**Module Cache Issues**:
```bash
go clean -modcache
make tools
# Clears cache and re-downloads everything
```

### Environment-Specific Issues

**Corporate Networks**:
```bash
# Configure Go proxy if needed
export GOPROXY=https://your-corporate-proxy.com
export GOSUMDB=sum.golang.org
```

**Air-Gapped Environments**:
- Use `go mod vendor` to include dependencies
- Set up internal module proxy
- Pre-download tools in connected environment

## Migration Guide

### From Global Tools to Toolchain Isolation

1. **Remove Global Tools** (optional):
   ```bash
   # Remove globally installed tools
   rm $(which golangci-lint)
   rm $(which gosec)
   ```

2. **Update Makefile**:
   ```makefile
   # Replace direct tool calls
   golangci-lint run ./...
   
   # With isolated tool calls
   go run github.com/golangci/golangci-lint/cmd/golangci-lint@v1.64.8 run ./...
   ```

3. **Update CI/CD**:
   ```yaml
   # Remove tool installation steps
   - name: Install golangci-lint
     run: curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/master/install.sh | sh -s -- -b $(go env GOPATH)/bin v1.64.8
   
   # Use go.mod for Go version
   - uses: actions/setup-go@v4
     with:
       go-version-file: 'go.mod'
   ```

### From Manual Go Management to Toolchain

1. **Update go.mod**:
   ```go
   go 1.24.9
   toolchain go1.24.11
   ```

2. **Remove Version Managers**:
   ```bash
   # Remove gvm, g, or other Go version managers
   # Go's built-in toolchain management replaces them
   ```

3. **Update Documentation**:
   - Remove Go installation instructions
   - Update setup to just "clone and build"

## Conclusion

Toolchain isolation provides a **zero-configuration, maximum-consistency** development experience. By leveraging Go's native toolchain management and module system, KodeOps ensures that every developer and CI environment uses identical tool versions without any manual setup.

This approach eliminates entire classes of "works on my machine" problems while maintaining the simplicity and performance of native Go development.

## Container Go Toolchain Sync

When running KodeOps in a container, the entrypoint script automatically synchronizes the Go toolchain with the mounted workspace's requirements. This ensures the container uses the exact Go version specified in your project's `go.mod`.

### How It Works

1. **Version Detection**: On container startup, the entrypoint reads `/workspace/go.mod` and extracts the required Go version from the `toolchain` directive (preferred) or `go` directive (fallback).

2. **Cache Check**: The script checks if the required toolchain is already cached in `/root/.kdo/toolchains/`.

3. **Download**: If not cached, the toolchain is downloaded from `go.dev` with a progress bar.

4. **Activation**: The toolchain's `bin` directory is prepended to `PATH`, making it the active Go version.

### Environment Variables

| Variable | Description | Example |
|----------|-------------|---------|
| `KDO_GO_VERSION` | Override automatic version detection | `1.24.12` |
| `KDO_GO_VERSION=base` | Use the container's base Go version | `base` |
| `KDO_GO_SKIP_SETUP` | Skip development setup (mage/make) | `1` |

### Cache Persistence

The toolchain cache is stored at `/root/.kdo/toolchains/`. To persist downloaded toolchains across container restarts, mount a volume:

```bash
docker run -v ~/.kdo:/root/.kdo ...
```

### Startup Phases

The container startup follows these phases:

1. **Phase 1: Environment Validation** - Checks required environment variables (OPENROUTER_API_KEY)
2. **Phase 2: Go Toolchain Sync** - Detects, downloads (if needed), and activates the correct Go version
3. **Phase 3: Development Setup** - Runs `mage setup` or `make setup` if available
4. **Phase 4: Ready** - Container is ready for use

### Example Output

```
━━━ Phase 1: Environment Validation ━━━
→ Checking required environment variables...
✓ OPENROUTER_API_KEY is set
✓ GITHUB_TOKEN is set
✓ KodeOps defaults configured at /root/.opencode

━━━ Phase 2: Go Toolchain Sync ━━━
→ Resolving Go version...
  Required Go version: 1.24.12
  Toolchain not cached, downloading...
→ Downloading Go 1.24.12 for linux/amd64...
  URL: https://go.dev/dl/go1.24.12.linux-amd64.tar.gz
     [████████████████████████████████░] 97%
→ Extracting to /root/.kdo/toolchains/go1.24.12...
✓ Go 1.24.12 downloaded and cached
→ Activating Go 1.24.12...
✓ Go toolchain activated: go version go1.24.12 linux/amd64

━━━ Phase 3: Development Setup ━━━
→ Detected magefiles/ - running mage setup...
✓ Development setup complete (mage setup)

━━━ Phase 4: Ready ━━━
✓ KodeOps container is ready
```

### Fallback Behavior

- If `go.mod` doesn't exist, the base Go version is used
- If download fails, the base Go version is used with a warning
- If `KDO_GO_VERSION` is invalid, it falls back to `go.mod` detection

## References

- [Go Toolchain Management](https://go.dev/doc/toolchain)
- [Go Modules Reference](https://go.dev/ref/mod)
- [Go Module Versioning](https://go.dev/doc/modules/version-numbers)
- [Makefile Best Practices](https://tech.davis-hansson.com/p/make/)
