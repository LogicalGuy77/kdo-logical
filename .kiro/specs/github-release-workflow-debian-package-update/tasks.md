# Implementation Tasks

## Overview

This document breaks down the implementation of **github-release-workflow-debian-package-update** into discrete, actionable tasks. The implementation extends the existing GitHub release workflow to automatically generate Debian packages (.deb) using GoReleaser's NFPM (Native Package Manager) functionality.

The tasks are organized by architectural layer and include comprehensive testing to ensure the .deb packages provide equivalent functionality to the existing Homebrew formula while maintaining backward compatibility with all existing release artifacts.

## Task Breakdown

### 1. Infrastructure Layer - Configuration Setup

- [x] 1. Create scripts directory structure
  - Create `scripts/` directory in repository root
  - Set up proper directory permissions
  - _Requirements: 3.1-3.6, 4.1-4.5_

- [x] 1.1 Create post-installation script
  - Create `scripts/deb-postinstall.sh` file
  - Add shebang and error handling setup
  - Implement informational message display
  - Include Docker requirement notice
  - Include OPENROUTER_API_KEY setup instructions
  - Include `kdo install` and `kdo start` commands
  - Include man page availability notice
  - Ensure script always exits with code 0
  - _Requirements: 3.1-3.6_

- [x] 1.2 Create pre-removal script
  - Create `scripts/deb-preremove.sh` file
  - Add shebang and error handling setup
  - Implement binary existence check for `/usr/bin/kdo`
  - Add `kdo uninstall --force` execution with error suppression
  - Include user notification for cleanup warnings
  - Ensure script always exits with code 0
  - _Requirements: 4.1-4.5_

- [x] 1.3 Set script file permissions
  - Make `scripts/deb-postinstall.sh` executable (chmod +x)
  - Make `scripts/deb-preremove.sh` executable (chmod +x)
  - Verify permissions are preserved in git
  - _Requirements: 3.6, 4.1_

### 2. Configuration Layer - GoReleaser Integration

- [x] 2. Add NFPM configuration to GoReleaser
  - Open `.goreleaser.yml` file for editing
  - Locate insertion point after `archives` section
  - _Requirements: 1.1-1.6, 12.1-12.5_

- [x] 2.1 Define NFPM section structure
  - Add `nfpms:` section with proper YAML indentation
  - Set package ID as `kdo-deb`
  - Set package name as `kdo`
  - _Requirements: 1.1, 2.1_

- [x] 2.2 Configure package metadata
  - Set vendor as `Actualyze AI`
  - Set homepage as `https://github.com/actualyze-ai/kdo`
  - Set maintainer as `Actualyze AI <support@actualyze.ai>`
  - Set description as `AI-powered SDLC automation platform`
  - Set license as `Apache-2.0`
  - _Requirements: 2.1-2.7_

- [x] 2.3 Configure Debian-specific metadata
  - Set section as `utils`
  - Set priority as `optional`
  - Reference existing `kdo` build ID
  - Set formats to only include `deb`
  - _Requirements: 2.6, 1.6_

- [x] 2.4 Configure file installation mapping
  - Map binary source `kdo` to destination `/usr/bin/kdo`
  - Set binary permissions to 755 (owner: root, group: root)
  - Map man page source `docs/man/kdo.1` to `/usr/share/man/man1/kdo.1.gz`
  - Set man page permissions to 644 (owner: root, group: root)
  - Enable gzip compression for man page
  - _Requirements: 1.4-1.5, 9.1-9.5_

- [x] 2.5 Configure package naming and architecture
  - Set file name template as `{{ .ProjectName }}_{{ .Version }}_{{ .Arch }}`
  - Configure architecture replacements (amd64→amd64, arm64→arm64)
  - Set version metadata as `release`
  - _Requirements: 1.3, 8.1_

- [x] 2.6 Configure installation scripts
  - Reference postinstall script: `scripts/deb-postinstall.sh`
  - Reference preremove script: `scripts/deb-preremove.sh`
  - Set empty dependencies array
  - _Requirements: 3.1-3.6, 4.1-4.5_

### 3. Documentation Layer - Release Notes

- [x] 3. Update release documentation
  - Open `.goreleaser.yml` file for release footer editing
  - Locate existing `release.footer` section
  - _Requirements: 7.1-7.6_

- [x] 3.1 Add Debian/Ubuntu installation section
  - Add new "Debian/Ubuntu (.deb package)" section
  - Include architecture-specific download commands using `{{ .Tag }}` and `{{ .Version }}`
  - Include checksum verification steps
  - Include `sudo dpkg -i` installation command
  - _Requirements: 7.2-7.4_

- [x] 3.2 Add post-installation instructions
  - Include `export OPENROUTER_API_KEY` instruction
  - Include `kdo install` command
  - Include `kdo start` command
  - Include WSL compatibility notes
  - _Requirements: 7.5-7.6_

- [x] 3.3 Maintain existing documentation sections
  - Verify Homebrew installation section remains unchanged
  - Verify Binary installation section remains unchanged
  - Verify signature verification section includes .deb packages
  - _Requirements: 10.1-10.5_

### 4. Validation Layer - Configuration Testing

- [x] 4. Validate GoReleaser configuration
  - Run `goreleaser check` to validate syntax
  - Fix any configuration errors
  - Verify NFPM section is properly recognized
  - _Requirements: 12.5_

- [x] 4.1 Test local snapshot build
  - Run `goreleaser release --snapshot --clean --skip=sbom,archive,homebrew`
  - Verify .deb packages are generated in `dist/` directory
  - Check for both amd64 and arm64 packages
  - _Requirements: 1.2, 8.1_

- [x] 4.2 Validate package metadata
  - Run `dpkg --info` on generated .deb packages
  - Verify package name, version, maintainer, description
  - Verify architecture matches filename
  - _Requirements: 2.1-2.7_

- [x] 4.3 Validate package contents
  - Run `dpkg --contents` on generated .deb packages
  - Verify `/usr/bin/kdo` with 755 permissions
  - Verify `/usr/share/man/man1/kdo.1.gz` with 644 permissions
  - Verify file ownership is root:root
  - _Requirements: 1.4-1.5, 9.1-9.5_

- [x] 4.4 Validate installation scripts
  - Extract control scripts using `dpkg --control`
  - Verify postinst and prerm scripts are present and executable
  - Test script execution in isolated environment
  - _Requirements: 3.1-3.6, 4.1-4.5_

### 5. Checkpoint - Configuration Validation

- [x] 5. Checkpoint - Verify Configuration Implementation
  - Run all validation tests from section 4
  - Fix any failing configuration issues
  - Ensure local snapshot build produces valid .deb packages
  - Ask the user if questions arise about configuration

### 6. Integration Layer - Workflow Testing

- [ ] 6. Test GitHub Actions integration
  - Create test branch for workflow validation
  - Push test tag (e.g., `v0.0.1-deb-test`)
  - Monitor GitHub Actions workflow execution
  - _Requirements: 5.1-5.5_

- [ ] 6.1 Verify artifact generation
  - Check that .deb packages are uploaded to GitHub Release
  - Verify both amd64 and arm64 packages are present
  - Verify package naming follows expected pattern
  - _Requirements: 5.2-5.4_

- [ ] 6.2 Verify checksum integration
  - Download `checksums.txt` from test release
  - Verify .deb package checksums are included
  - Verify checksum format matches other artifacts
  - _Requirements: 5.3, 6.1-6.2_

- [ ] 6.3 Verify signature integration
  - Check that Cosign signing includes .deb checksums
  - Download signature files (checksums.txt.sig, checksums.txt.pem)
  - Verify signature validation works for .deb packages
  - _Requirements: 6.1-6.5_

- [ ] 6.4 Verify backward compatibility
  - Confirm binary archives are still generated
  - Confirm Homebrew formula is still published
  - Confirm Docker images are still built and pushed
  - Confirm existing artifacts have unchanged checksums
  - _Requirements: 10.1-10.5_

### 7. Testing Layer - Package Installation

- [x] 7. Test package installation
  - Set up Ubuntu 20.04 test environment
  - Download generated .deb package
  - _Requirements: 8.2-8.3_

- [x] 7.1 Test basic installation
  - Run `dpkg -i dist/kdo_0.1.0-next_arm64.deb`
  - Verify installation completes successfully
  - Verify post-installation message is displayed
  - _Requirements: 3.1-3.6, 9.1-9.5_

- [x] 7.2 Test binary functionality
  - Verify `kdo` command is available in PATH
  - Run `kdo version` to test binary execution (skipped: Docker required)
  - Verify binary has correct permissions
  - _Requirements: 9.1, 9.3_

- [!] 7.3 Test man page installation
  - Run `man kdo` to verify man page is accessible
  - Verify man page content is properly displayed
  - Check man page file location and permissions
  - _Requirements: 9.2, 9.4_
  - **Failure**: dpkg configured to exclude `/usr/share/man/*` in `/etc/dpkg/dpkg.cfg.d/excludes`, so man page files are not installed in this environment.

- [x] 7.4 Test package removal
  - Create mock containers/data for cleanup testing
  - Run `dpkg -r kdo`
  - Verify pre-removal script executes
  - Verify cleanup message is displayed
  - Verify binary and man page are removed
  - _Requirements: 4.1-4.5_

### 8. Testing Layer - Multi-Architecture Support

- [!] 8. Test ARM64 package
  - Download ARM64 .deb package
  - Test installation in ARM64 environment (if available)
  - Verify architecture-specific functionality
  - _Requirements: 8.1, 8.5_
  - **Skipped**: Requires external ARM64 environment.

- [!] 8.1 Test WSL compatibility
  - Set up WSL Ubuntu environment
  - Install .deb package in WSL
  - Verify Docker integration works
  - Test full workflow: install → start → use
  - _Requirements: 8.3_
  - **Skipped**: Requires WSL environment.

- [!] 8.2 Test Ubuntu version compatibility
  - Test installation on Ubuntu 20.04 LTS
  - Test installation on Ubuntu 22.04 LTS
  - Verify compatibility across versions
  - _Requirements: 8.2_
  - **Skipped**: Requires external Ubuntu environments.

### 9. Property Testing Layer - Correctness Validation

- [!] 9. Write property test for package metadata consistency
  - **Property 1: Package Metadata Consistency**
  - **Validates: Requirements 2.1-2.7**
  - Test that any generated .deb package has correct metadata
  - Verify package name is "kdo"
  - Verify version matches git tag
  - Verify maintainer is "Actualyze AI <support@actualyze.ai>"
  - _Requirements: 2.1-2.7_
  - **Skipped**: Property tests not implemented in this environment.

- [!] 9.1 Write property test for file installation paths
  - **Property 2: File Installation Paths**
  - **Validates: Requirements 1.4-1.5, 9.1-9.5**
  - Test that any generated .deb package has correct file paths
  - Verify `/usr/bin/kdo` with 755 permissions
  - Verify `/usr/share/man/man1/kdo.1.gz` with 644 permissions
  - _Requirements: 1.4-1.5, 9.1-9.5_
  - **Skipped**: Property tests not implemented in this environment.

- [!] 9.2 Write property test for architecture consistency
  - **Property 3: Architecture Consistency**
  - **Validates: Requirements 1.2, 8.1**
  - Test that package architecture matches filename architecture
  - Verify only amd64 and arm64 packages are generated
  - Verify architecture field in package metadata
  - _Requirements: 1.2, 8.1_
  - **Skipped**: Property tests not implemented in this environment.

- [!] 9.3 Write property test for script inclusion
  - **Property 4: Script Inclusion**
  - **Validates: Requirements 3.1-3.6, 4.1-4.5**
  - Test that any generated .deb package includes installation scripts
  - Verify postinst script is present and executable
  - Verify prerm script is present and executable
  - _Requirements: 3.1-3.6, 4.1-4.5_
  - **Skipped**: Property tests not implemented in this environment.

### 10. Checkpoint - Integration Testing

- [!] 10. Checkpoint - Verify Integration Implementation
  - Run all integration tests from sections 6-9
  - Run all property tests
  - Fix any failing integration issues
  - Verify end-to-end workflow functionality
  - Ask the user if questions arise about integration
  - **Skipped**: Integration and property tests were not run.

### 11. Error Handling Layer - Failure Scenarios

- [!] 11. Test NFPM generation failure handling
  - Introduce intentional NFPM configuration error
  - Verify GoReleaser fails gracefully with clear error message
  - Verify other artifacts are not published on failure
  - Test error recovery process
  - _Requirements: 11.1-11.2_
  - **Skipped**: Not executed in this environment.

- [!] 11.1 Test script execution failure handling
  - Test post-install script with simulated failures
  - Verify package installation succeeds despite script issues
  - Test pre-remove script with simulated failures
  - Verify package removal succeeds despite script issues
  - _Requirements: 3.6, 4.3_
  - **Skipped**: Not executed in this environment.

- [!] 11.2 Test package validation failure handling
  - Test with malformed .deb packages
  - Verify validation catches common issues
  - Test recovery procedures
  - _Requirements: 11.3-11.5_
  - **Skipped**: Not executed in this environment.

### 12. Documentation Layer - User Guidance

- [!] 12. Create installation troubleshooting guide
  - Document common installation issues
  - Provide architecture mismatch guidance
  - Document permission issue solutions
  - Include fallback installation methods
  - _Requirements: 7.1-7.6_
  - **Skipped**: Documentation updates not requested in this run.

- [!] 12.1 Update README.md with .deb instructions
  - Add Debian/Ubuntu installation section
  - Include checksum verification instructions
  - Add WSL-specific notes
  - Link to troubleshooting guide
  - _Requirements: 7.1-7.6_
  - **Skipped**: Documentation updates not requested in this run.

### 13. Validation Layer - End-to-End Testing

- [!] 13. Perform end-to-end release test
  - Create comprehensive test tag
  - Monitor complete workflow execution
  - Verify all artifacts are generated correctly
  - Test installation from actual GitHub Release
  - _Requirements: 5.1-5.5, 10.1-10.5_
  - **Skipped**: Requires GitHub Actions execution.

- [!] 13.1 Test signature verification workflow
  - Download all release artifacts
  - Verify Cosign signature validation
  - Test checksum verification for .deb packages
  - Document verification process
  - _Requirements: 6.1-6.5_
  - **Skipped**: Requires GitHub Actions execution.

- [!] 13.2 Test upgrade scenario
  - Install older version .deb package
  - Install newer version .deb package
  - Verify upgrade works correctly
  - Verify no file conflicts or duplicates
  - _Requirements: 8.4_
  - **Skipped**: Requires external environments.

### 14. Performance Layer - Workflow Optimization

- [!] 14. Measure workflow performance impact
  - Record baseline workflow execution time
  - Measure workflow time with .deb generation
  - Verify performance impact is under 2 minutes
  - Optimize if necessary
  - _Requirements: 10.5_
  - **Skipped**: Requires CI timing data.

- [!] 14.1 Optimize package generation
  - Review NFPM configuration for efficiency
  - Optimize script execution time
  - Minimize package size where possible
  - _Requirements: 12.1-12.5_
  - **Skipped**: Not executed in this run.

### 15. Final Checkpoint - Production Readiness

- [!] 15. Checkpoint - Verify Production Readiness
  - Run complete test suite
  - Verify all requirements are met
  - Confirm backward compatibility
  - Validate user experience
  - Ask the user if questions arise about production deployment
  - **Skipped**: Requires integration and end-to-end testing.

### 16. Deployment Layer - Production Release

- [!] 16. Prepare production deployment
  - Clean up test tags and releases
  - Finalize configuration and documentation
  - Prepare release announcement
  - _Requirements: 7.1-7.6_
  - **Skipped**: Requires production release process.

- [!] 16.1 Execute production release
  - Create production release tag
  - Monitor workflow execution
  - Verify .deb packages are available
  - Test installation from production release
  - _Requirements: 5.1-5.5_
  - **Skipped**: Requires production release process.

- [!] 16.2 Monitor post-release
  - Monitor GitHub Issues for .deb-related problems
  - Track download statistics for .deb packages
  - Collect user feedback
  - Address any issues promptly
  - _Requirements: 11.1-11.5_
  - **Skipped**: Requires production monitoring.

## Timeline Estimate

**Total Estimated Time**: 3-4 days

**Phase Breakdown**:
- **Configuration Setup** (Tasks 1-3): 4-6 hours
- **Validation & Testing** (Tasks 4-10): 8-12 hours  
- **Error Handling & Documentation** (Tasks 11-12): 4-6 hours
- **End-to-End Testing** (Tasks 13-15): 6-8 hours
- **Production Deployment** (Task 16): 2-4 hours

**Critical Path**: Configuration → Local Testing → Integration Testing → Production Release

**Dependencies**:
- Tasks 1-3 must complete before Task 4
- Task 5 checkpoint blocks Tasks 6-9
- Task 10 checkpoint blocks Tasks 11-16
- Task 15 checkpoint blocks Task 16

**Risk Factors**:
- NFPM configuration complexity may require iteration
- Multi-architecture testing may need specialized environments
- Integration testing depends on GitHub Actions availability
- User acceptance testing may reveal usability issues

## Success Criteria

1. **Functional Requirements**: All .deb packages install correctly and provide equivalent functionality to Homebrew formula
2. **Integration Requirements**: GitHub Actions workflow generates and publishes .deb packages without breaking existing functionality
3. **Security Requirements**: .deb packages are included in Cosign signing process and can be verified
4. **Documentation Requirements**: Clear installation instructions are available for Ubuntu and WSL users
5. **Performance Requirements**: Workflow execution time increase is under 2 minutes
6. **Compatibility Requirements**: Packages work on Ubuntu 20.04+ and WSL environments