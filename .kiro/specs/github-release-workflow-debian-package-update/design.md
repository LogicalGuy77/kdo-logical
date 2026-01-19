# Design Document

## Overview

This design specifies the integration of Debian package (.deb) generation into the existing GitHub release workflow. The solution extends the current GoReleaser configuration with NFPM (Native Package Manager) support to automatically generate .deb packages alongside existing release artifacts (binaries, archives, Homebrew formula, Docker images).

The design leverages GoReleaser's built-in NFPM functionality to create Ubuntu/Debian-compatible packages that provide the same installation experience as the existing Homebrew formula. The packages will include proper system integration (binary in PATH, man page installation), post-installation messaging, and cleanup scripts that mirror the Homebrew formula's behavior.

Key design principles:
- **Backward Compatibility**: Existing release artifacts and workflows remain unchanged
- **Consistency**: .deb packages provide equivalent functionality to Homebrew formula
- **Integration**: Seamless integration with existing Cosign signing and GitHub Actions workflow
- **Maintainability**: Configuration follows existing GoReleaser patterns and conventions

## Architecture

### System Overview

```mermaid
graph TD
    A[Git Tag Push v*.*.*] --> B[GitHub Actions Release Workflow]
    B --> C[CI Job: Lint & Test]
    C --> D{CI Passed?}
    D -->|No| E[Fail Workflow]
    D -->|Yes| F[Release Job: GoReleaser]
    
    F --> G[Build Binaries]
    F --> H[Create Archives]
    F --> I[Generate .deb Packages via NFPM]
    F --> J[Create Homebrew Formula]
    F --> K[Generate Checksums]
    
    G --> L[Upload to GitHub Release]
    H --> L
    I --> L
    J --> M[Push to Homebrew Tap]
    K --> N[Cosign Signing]
    N --> O[Upload Signatures]
    
    B --> P[Docker Job: Build Images]
    P --> Q[Push to GHCR]
```

### Component Integration

The .deb package generation integrates into the existing release pipeline at the GoReleaser stage, running in parallel with binary building, archive creation, and Homebrew formula generation.

**Existing Components (Unchanged)**:
- GitHub Actions workflow structure
- Binary building for 5 platforms
- Archive creation (tar.gz/zip)
- Homebrew formula generation
- Docker image building
- Cosign signing process

**New Components**:
- NFPM configuration in `.goreleaser.yml`
- Post-installation script for .deb packages
- Pre-removal script for .deb packages
- Updated release documentation

## Detailed Design

### GoReleaser NFPM Configuration

**Location**: `.goreleaser.yml` - new `nfpms` section

**Configuration Structure**:

```yaml
# Native Package Manager (NFPM) - Debian packages
nfpms:
  - id: kdo-deb
    package_name: kdo
    
    # Package metadata
    vendor: Actualyze AI
    homepage: https://github.com/actualyze-ai/kdo
    maintainer: Actualyze AI <support@actualyze.ai>
    description: AI-powered SDLC automation platform
    license: Apache-2.0
    
    # Debian-specific metadata
    section: utils
    priority: optional
    
    # Target architectures (subset of builds)
    builds:
      - kdo
    
    # Only generate .deb packages
    formats:
      - deb
    
    # File installation mapping
    contents:
      # Binary installation
      - src: kdo
        dst: /usr/bin/kdo
        file_info:
          mode: 0755
          owner: root
          group: root
      
      # Man page installation (compressed)
      - src: docs/man/kdo.1
        dst: /usr/share/man/man1/kdo.1.gz
        file_info:
          mode: 0644
          owner: root
          group: root
        packager: gzip
    
    # Package naming
    file_name_template: "{{ .ProjectName }}_{{ .Version }}_{{ .Arch }}"
    
    # Architecture mapping (GoReleaser -> Debian)
    replacements:
      amd64: amd64
      arm64: arm64
    
    # Installation scripts
    scripts:
      postinstall: scripts/deb-postinstall.sh
      preremove: scripts/deb-preremove.sh
    
    # Dependencies (none - Docker is optional)
    dependencies: []
    
    # Package metadata
    version_metadata: release
```

**Key Design Decisions**:

1. **Architecture Filtering**: Only `linux/amd64` and `linux/arm64` packages are generated (Windows/macOS not applicable for .deb)
2. **File Permissions**: Binary gets 755 (executable), man page gets 644 (readable)
3. **No Dependencies**: Docker is not specified as a hard dependency to allow flexibility
4. **Gzip Compression**: Man page is automatically compressed during packaging
5. **Standard Paths**: Follows Debian filesystem hierarchy standards

### Installation Scripts

#### Post-Installation Script

**Location**: `scripts/deb-postinstall.sh`

**Purpose**: Display setup instructions after package installation

**Content**:

```bash
#!/bin/bash
# Post-installation script for kdo .deb package
# Displays setup instructions similar to Homebrew caveats

set -e

cat << 'EOF'

kdo has been installed successfully!

kdo requires Docker to be running.

To get started:
  export OPENROUTER_API_KEY="your-api-key"
  kdo install
  kdo start

Man page installed. View with: man kdo

For more information: https://github.com/actualyze-ai/kdo

EOF

# Exit successfully even if any informational commands fail
exit 0
```

**Design Considerations**:
- **Non-failing**: Script always exits 0 to prevent installation failure
- **Informational Only**: No system modifications, only user guidance
- **Consistent Messaging**: Matches Homebrew formula caveats
- **Executable Check**: Not needed since script is informational only

#### Pre-Removal Script

**Location**: `scripts/deb-preremove.sh`

**Purpose**: Clean up KDO resources before package removal

**Content**:

```bash
#!/bin/bash
# Pre-removal script for kdo .deb package
# Cleans up containers, images, and data before package removal

set -e

# Check if kdo binary exists and is executable
if [ -x "/usr/bin/kdo" ]; then
    echo "Cleaning up KDO containers and data..."
    
    # Run cleanup with force flag, suppress errors
    /usr/bin/kdo uninstall --force 2>/dev/null || {
        echo "Warning: Could not clean up all KDO resources"
        echo "You may need to manually remove Docker containers and images"
    }
else
    echo "kdo binary not found, skipping cleanup"
fi

# Always exit successfully to allow package removal to proceed
exit 0
```

**Design Considerations**:
- **Graceful Failure**: Cleanup errors don't prevent package removal
- **Binary Check**: Verifies kdo exists before attempting cleanup
- **Error Suppression**: Redirects stderr to prevent confusing error messages
- **User Notification**: Informs user if manual cleanup may be needed

### GitHub Actions Workflow Integration

**File**: `.github/workflows/release.yml`

**Changes Required**: None - GoReleaser automatically handles NFPM packages

**Verification**: The existing workflow step:

```yaml
- name: Run GoReleaser
  uses: goreleaser/goreleaser-action@v6
  with:
    distribution: goreleaser
    version: latest
    args: release --clean
  env:
    GITHUB_TOKEN: ${{ secrets.GITHUB_TOKEN }}
    HOMEBREW_TAP_GITHUB_TOKEN: ${{ secrets.HOMEBREW_TAP_TOKEN || secrets.GITHUB_TOKEN }}
```

Will automatically:
1. Generate .deb packages based on NFPM configuration
2. Include .deb packages in GitHub Release assets
3. Include .deb checksums in `checksums.txt`
4. Upload .deb packages alongside other artifacts

### Cosign Signature Integration

**Integration Point**: Existing Cosign signing step

**Changes Required**: None - .deb packages are automatically included

**Process Flow**:
1. GoReleaser generates .deb packages
2. GoReleaser includes .deb checksums in `checksums.txt`
3. Existing Cosign step signs `checksums.txt`
4. Users can verify .deb packages using signed checksums

**Verification Commands**:
```bash
# Download release artifacts
curl -LO https://github.com/actualyze-ai/kdo/releases/download/v1.2.3/kdo_1.2.3_amd64.deb
curl -LO https://github.com/actualyze-ai/kdo/releases/download/v1.2.3/checksums.txt
curl -LO https://github.com/actualyze-ai/kdo/releases/download/v1.2.3/checksums.txt.sig
curl -LO https://github.com/actualyze-ai/kdo/releases/download/v1.2.3/checksums.txt.pem

# Verify signature
cosign verify-blob --certificate checksums.txt.pem --signature checksums.txt.sig checksums.txt

# Verify package checksum
sha256sum -c checksums.txt --ignore-missing
```

### Release Documentation Updates

**File**: `.goreleaser.yml` - `release.footer` section

**Addition**: New Debian/Ubuntu installation section

**Updated Footer**:

```yaml
release:
  footer: |
    ## Installation

    ### Homebrew (macOS/Linux)
    ```bash
    brew install actualyze-ai/tap/kdo
    kdo install  # pulls the Docker container
    ```

    ### Debian/Ubuntu (.deb package)
    ```bash
    # Download for your architecture
    curl -LO https://github.com/actualyze-ai/kdo/releases/download/{{ .Tag }}/kdo_{{ .Version }}_amd64.deb
    
    # Verify checksum (optional)
    curl -LO https://github.com/actualyze-ai/kdo/releases/download/{{ .Tag }}/checksums.txt
    sha256sum -c checksums.txt --ignore-missing
    
    # Install package
    sudo dpkg -i kdo_{{ .Version }}_amd64.deb
    
    # Set up and start
    export OPENROUTER_API_KEY="your-api-key"
    kdo install
    kdo start
    ```

    ### Binary (Linux/macOS)
    ```bash
    curl -LO https://github.com/actualyze-ai/kdo/releases/download/{{ .Tag }}/kdo_{{ .Version }}_linux_amd64.tar.gz
    tar -xzf kdo_{{ .Version }}_linux_amd64.tar.gz
    chmod +x kdo
    sudo mv kdo /usr/local/bin/
    kdo install  # pulls the Docker container
    ```

    ### Verify Signatures
    ```bash
    cosign verify-blob --certificate checksums.txt.pem --signature checksums.txt.sig checksums.txt
    sha256sum -c checksums.txt --ignore-missing
    ```

    See [README](https://github.com/actualyze-ai/kdo#installation) for all platforms.
```

## Configuration Changes

### File Structure

```
.
├── .goreleaser.yml          # Add nfpms section
├── scripts/                 # New directory
│   ├── deb-postinstall.sh  # New file
│   └── deb-preremove.sh    # New file
└── .github/workflows/
    └── release.yml          # No changes needed
```

### GoReleaser Configuration Placement

The `nfpms` section should be added after the `archives` section and before the `checksum` section in `.goreleaser.yml` to maintain logical grouping:

```yaml
# ... existing builds and universal_binaries sections ...

archives:
  # ... existing archive configuration ...

# NEW: Native Package Manager (NFPM) - Debian packages
nfpms:
  # ... NFPM configuration as detailed above ...

checksum:
  # ... existing checksum configuration ...
```

### Script File Permissions

The installation scripts must be executable:

```bash
chmod +x scripts/deb-postinstall.sh
chmod +x scripts/deb-preremove.sh
```

## Integration Points

### GoReleaser Build Integration

**Build Filtering**: The NFPM configuration references the existing `kdo` build ID, which automatically filters to appropriate architectures:

```yaml
nfpms:
  - builds:
      - kdo  # References existing build configuration
```

This ensures .deb packages are only generated for Linux architectures where the binary was built.

### File Content Integration

**Binary Source**: The NFPM configuration references the built binary:

```yaml
contents:
  - src: kdo  # Built binary from builds section
    dst: /usr/bin/kdo
```

**Man Page Source**: References the existing man page:

```yaml
contents:
  - src: docs/man/kdo.1  # Existing man page
    dst: /usr/share/man/man1/kdo.1.gz
    packager: gzip  # Automatic compression
```

### Template Variable Integration

The configuration uses existing GoReleaser template variables:

- `{{ .ProjectName }}` - "kdo"
- `{{ .Version }}` - Version extracted from git tag
- `{{ .Arch }}` - Architecture (amd64, arm64)

This ensures consistency with other release artifacts.

## Error Handling

### NFPM Generation Failures

**Scenario**: NFPM package generation fails during GoReleaser execution

**Handling**:
- GoReleaser will fail the entire release process
- Other artifacts (binaries, archives) will not be published
- GitHub Release will not be created
- Error details will be available in GitHub Actions logs

**Recovery**:
1. Fix NFPM configuration issue
2. Delete failed tag: `git tag -d v1.2.3 && git push origin :refs/tags/v1.2.3`
3. Re-push tag to trigger new release

### Script Execution Failures

**Post-Install Script Failure**:
- Script is designed to always exit 0
- Package installation will succeed even if informational commands fail
- User receives setup instructions regardless of system state

**Pre-Remove Script Failure**:
- Script is designed to always exit 0
- Package removal will proceed even if cleanup fails
- User is notified if manual cleanup may be required

### Package Installation Failures

**Common Issues**:
1. **Architecture Mismatch**: User downloads wrong architecture package
2. **Permission Issues**: User lacks sudo privileges for dpkg
3. **Dependency Conflicts**: Rare, as package has no dependencies

**User Guidance**:
- Release notes include architecture-specific download links
- Installation instructions include sudo requirement
- Fallback to binary installation method available

### Validation Failures

**Package Validation**:
GoReleaser automatically validates generated packages using `dpkg --info` and `dpkg --contents`.

**Checksum Validation**:
Users can verify package integrity using provided checksums and Cosign signatures.

## Testing Strategy

### Unit Tests

Unit tests are not applicable for this configuration-based feature. Validation occurs through integration testing and property-based testing.

### Integration Tests

**Test Environment**: GitHub Actions workflow with test tags

**Test Scenarios**:

1. **Successful .deb Generation**
   - Push test tag (e.g., `v0.0.1-test`)
   - Verify .deb packages are generated for amd64 and arm64
   - Verify packages are uploaded to GitHub Release
   - Verify checksums include .deb packages

2. **Package Installation Test**
   - Download generated .deb package
   - Install in Ubuntu container: `dpkg -i kdo_*.deb`
   - Verify binary is in PATH: `which kdo`
   - Verify man page is available: `man kdo`
   - Verify post-install message is displayed

3. **Package Removal Test**
   - Install .deb package
   - Create mock containers/data
   - Remove package: `dpkg -r kdo`
   - Verify cleanup script executed
   - Verify binary and man page removed

4. **Checksum Verification Test**
   - Download .deb package and checksums.txt
   - Compute package checksum: `sha256sum kdo_*.deb`
   - Verify checksum matches checksums.txt entry

### Property-Based Tests

**Property 1: Package Metadata Consistency**
*For any* generated .deb package, extracting the control file should show package name "kdo", version matching the git tag, and maintainer "Actualyze AI <support@actualyze.ai>".

```bash
# Test implementation
dpkg --info kdo_1.2.3_amd64.deb | grep "Package: kdo"
dpkg --info kdo_1.2.3_amd64.deb | grep "Version: 1.2.3"
dpkg --info kdo_1.2.3_amd64.deb | grep "Maintainer: Actualyze AI"
```

**Property 2: File Installation Paths**
*For any* generated .deb package, listing the package contents should show `/usr/bin/kdo` and `/usr/share/man/man1/kdo.1.gz` with correct permissions.

```bash
# Test implementation
dpkg --contents kdo_1.2.3_amd64.deb | grep "rwxr-xr-x.*./usr/bin/kdo"
dpkg --contents kdo_1.2.3_amd64.deb | grep "rw-r--r--.*./usr/share/man/man1/kdo.1.gz"
```

**Property 3: Architecture Consistency**
*For any* generated .deb package, the package architecture should match the filename architecture and be either "amd64" or "arm64".

```bash
# Test implementation
dpkg --info kdo_1.2.3_amd64.deb | grep "Architecture: amd64"
dpkg --info kdo_1.2.3_arm64.deb | grep "Architecture: arm64"
```

**Property 4: Script Inclusion**
*For any* generated .deb package, extracting the control scripts should show postinst and prerm scripts are present and executable.

```bash
# Test implementation
dpkg --control kdo_1.2.3_amd64.deb /tmp/control
test -x /tmp/control/postinst
test -x /tmp/control/prerm
```

### Manual Testing

**Manual Test Cases**:

1. **Ubuntu 20.04 LTS Installation**
   - Download .deb package
   - Install: `sudo dpkg -i kdo_*.deb`
   - Verify installation message displayed
   - Test binary: `kdo version`
   - Test man page: `man kdo`

2. **Ubuntu 22.04 LTS Installation**
   - Repeat Ubuntu 20.04 test
   - Verify compatibility with newer Ubuntu version

3. **WSL Ubuntu Installation**
   - Install .deb package in WSL environment
   - Verify Docker integration works
   - Test full workflow: install → start → use

4. **Package Removal**
   - Install package
   - Create test containers: `kdo install && kdo start --detach`
   - Remove package: `sudo dpkg -r kdo`
   - Verify cleanup message displayed
   - Verify containers removed

5. **Upgrade Scenario**
   - Install older version .deb package
   - Install newer version .deb package
   - Verify upgrade works correctly
   - Verify no duplicate files or conflicts

## Rollout Plan

### Phase 1: Configuration Implementation

**Tasks**:
1. Add NFPM configuration to `.goreleaser.yml`
2. Create installation scripts in `scripts/` directory
3. Update release footer documentation
4. Validate configuration with `goreleaser check`

**Validation**:
- Local test with `goreleaser release --snapshot`
- Verify .deb packages are generated
- Test package installation in local Ubuntu container

### Phase 2: Test Release

**Tasks**:
1. Create test tag (e.g., `v0.1.0-deb-test`)
2. Monitor GitHub Actions workflow execution
3. Verify .deb packages uploaded to release
4. Test installation from GitHub Release

**Validation**:
- Download and install .deb packages
- Verify checksums and signatures
- Test package removal
- Validate user experience

### Phase 3: Production Release

**Tasks**:
1. Include .deb packages in next regular release
2. Update README.md with .deb installation instructions
3. Announce .deb package availability
4. Monitor for user feedback and issues

**Validation**:
- Monitor GitHub Issues for .deb-related problems
- Verify download statistics for .deb packages
- Collect user feedback on installation experience

### Rollback Plan

**If Issues Arise**:
1. **Configuration Issues**: Remove NFPM section from `.goreleaser.yml`
2. **Script Issues**: Update scripts and create patch release
3. **User Issues**: Provide alternative installation methods in documentation

**Rollback Process**:
1. Create hotfix branch
2. Remove or fix problematic configuration
3. Create patch release (e.g., v1.2.4)
4. Update documentation with workarounds

## Implementation Notes

### GoReleaser Version Compatibility

**Minimum Version**: GoReleaser v2.0+ (current workflow uses "latest")

**NFPM Support**: NFPM is built into GoReleaser v2, no additional dependencies required

### GitHub Actions Environment

**Ubuntu Runner**: The ubuntu-latest runner includes all necessary tools for .deb package generation:
- `dpkg` for package validation
- `gzip` for man page compression
- Standard filesystem tools

**No Additional Setup**: No workflow changes required, GoReleaser handles all .deb generation

### File Ownership and Permissions

**Package Files**: All files in .deb packages are owned by root:root (standard for system packages)

**Script Permissions**: Installation scripts must be executable in the repository:
```bash
git add scripts/deb-postinstall.sh scripts/deb-preremove.sh
chmod +x scripts/deb-postinstall.sh scripts/deb-preremove.sh
git commit -m "Add .deb package installation scripts"
```

### Template Variable Usage

**Consistency**: NFPM configuration uses the same template variables as other GoReleaser sections:
- `{{ .ProjectName }}` - Ensures consistent naming
- `{{ .Version }}` - Matches other artifacts
- `{{ .Arch }}` - Proper architecture mapping

### Architecture Mapping

**GoReleaser → Debian**:
- `amd64` → `amd64` (direct mapping)
- `arm64` → `arm64` (direct mapping)

**Excluded Architectures**:
- Windows architectures (not applicable for .deb)
- Other Linux architectures not currently built

### Package Naming Convention

**Pattern**: `kdo_{{ .Version }}_{{ .Arch }}.deb`

**Examples**:
- `kdo_1.2.3_amd64.deb`
- `kdo_1.2.3_arm64.deb`
- `kdo_1.2.4-alpha.1_amd64.deb`

This follows Debian package naming conventions and matches the existing archive naming pattern.

### Maintenance Considerations

**Configuration Updates**: NFPM configuration should be updated when:
- Package metadata changes (description, maintainer, etc.)
- File installation paths change
- New dependencies are added
- Installation/removal procedures change

**Script Updates**: Installation scripts should be updated when:
- Setup instructions change
- Cleanup procedures change
- New environment variables are required
- Docker integration changes

**Testing Updates**: Test cases should be updated when:
- New Ubuntu LTS versions are released
- Package structure changes
- Installation procedures change
- New validation requirements are added

## 📝 Suggested Memory Persistence

**Type**: Architecture Decision  
**Path**: `.basic-memory/decisions/adr-2026-01-19-debian-package-integration.md`  
**Summary**: Integrated Debian package generation into GoReleaser workflow using NFPM, maintaining backward compatibility while adding native Ubuntu/WSL installation method with proper system integration and cleanup scripts.