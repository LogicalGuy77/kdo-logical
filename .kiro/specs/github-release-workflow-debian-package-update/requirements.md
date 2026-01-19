# Requirements Document

## Introduction

This specification defines the requirements for updating the existing GitHub release workflow to automatically generate Debian packages (.deb) for the KDO (KodeOps) application. Currently, the release workflow in `.github/workflows/release.yml` uses GoReleaser to build binaries, create archives, and publish a Homebrew formula. The enhancement will extend this workflow to also generate .deb packages that provide equivalent functionality to the Homebrew package, specifically targeting Ubuntu and Windows Subsystem for Linux (WSL) users.

The Debian packages must provide the same installation experience as the current Homebrew formula, including binary installation to system PATH, man page installation, post-installation messaging about Docker requirements and setup steps, and proper cleanup during package removal. This will enable Ubuntu and WSL users to install KDO using native package management tools like `apt` and `dpkg`, rather than relying on manual binary downloads or Homebrew.

The implementation must integrate seamlessly with the existing GoReleaser configuration in `.goreleaser.yml` and the GitHub Actions workflow, ensuring that .deb packages are automatically built, signed, and published alongside other release artifacts. The workflow should maintain backward compatibility with existing release processes while adding this new distribution method.

The scope includes updating the GoReleaser configuration to include NFPM (Native Package Manager) settings for .deb generation, modifying the GitHub Actions workflow to handle the additional artifacts, updating release documentation to include .deb installation instructions, and ensuring proper integration with the existing Cosign signing process for security verification.

## Glossary

- **GitHub_Actions_Workflow**: Automated CI/CD pipeline defined in `.github/workflows/release.yml` that builds and publishes releases
- **GoReleaser**: Build automation tool configured in `.goreleaser.yml` that creates cross-platform releases, archives, and packages
- **NFPM**: Native Package Manager feature in GoReleaser that generates OS-specific packages like .deb, .rpm, and .apk
- **Deb_Package**: Debian package format (.deb) used by Ubuntu, Debian, and WSL for software installation via apt/dpkg
- **Homebrew_Formula**: Ruby-based package definition in the `brews` section of `.goreleaser.yml` that automates Homebrew installation
- **Release_Artifact**: Files produced during the release process including binaries, archives, packages, checksums, and signatures
- **Cosign_Signing**: Keyless signing process using Sigstore Cosign to cryptographically sign release artifacts for verification
- **WSL**: Windows Subsystem for Linux, allowing Ubuntu/Debian environments on Windows that can use .deb packages
- **Package_Metadata**: Control file information in .deb packages including version, description, dependencies, and maintainer details
- **Post_Install_Script**: Script executed after .deb package installation to display setup instructions and perform configuration
- **Pre_Remove_Script**: Script executed before .deb package removal to clean up containers, images, and data using `kdo uninstall --force`
- **System_Integration**: Proper installation of binary to `/usr/bin/kdo` and man page to `/usr/share/man/man1/kdo.1.gz` following Debian standards
- **Workflow_Compatibility**: Ensuring new .deb generation doesn't break existing binary, archive, Homebrew, or Docker image publishing
- **Release_Documentation**: GitHub release notes and README installation instructions that include .deb package installation steps

## Requirements

### Requirement 1: GoReleaser NFPM Configuration

**User Story:** As a maintainer, I want GoReleaser to generate .deb packages automatically during releases, so that Ubuntu and WSL users have a native installation method.

#### Acceptance Criteria

1. WHEN `.goreleaser.yml` is updated, THEN it SHALL include an `nfpms` section for .deb package generation
2. WHEN the `nfpms` section is configured, THEN it SHALL generate packages for `linux/amd64` and `linux/arm64` architectures only
3. WHEN .deb packages are generated, THEN they SHALL be named using the pattern `kdo_{{ .Version }}_{{ .Arch }}.deb`
4. WHEN .deb packages are created, THEN they SHALL include the kdo binary installed to `/usr/bin/kdo` with 755 permissions
5. WHEN .deb packages are created, THEN they SHALL include the man page installed to `/usr/share/man/man1/kdo.1.gz` with 644 permissions
6. WHEN .deb packages are created, THEN they SHALL use package format `deb` and exclude other formats like `rpm` or `apk`

### Requirement 2: Package Metadata Configuration

**User Story:** As a system administrator, I want .deb packages to contain proper metadata, so that package managers can handle installation and dependency resolution correctly.

#### Acceptance Criteria

1. WHEN .deb packages are generated, THEN the package name SHALL be `kdo`
2. WHEN .deb packages are generated, THEN the version SHALL match the Git tag (e.g., `1.2.3` from `v1.2.3`)
3. WHEN .deb packages are generated, THEN the maintainer SHALL be `Actualyze AI <support@actualyze.ai>`
4. WHEN .deb packages are generated, THEN the description SHALL be `AI-powered SDLC automation platform`
5. WHEN .deb packages are generated, THEN the homepage SHALL be `https://github.com/actualyze-ai/kdo`
6. WHEN .deb packages are generated, THEN the section SHALL be `utils` and priority SHALL be `optional`
7. WHEN .deb packages are generated, THEN the license SHALL be `Apache-2.0`

### Requirement 3: Post-Installation Script Integration

**User Story:** As a user, I want to receive setup instructions after installing the .deb package, so that I know how to configure and start using KDO.

#### Acceptance Criteria

1. WHEN a .deb package is installed, THEN a post-install script SHALL display a message about Docker being required
2. WHEN the post-install message is shown, THEN it SHALL include instructions to set `OPENROUTER_API_KEY` environment variable
3. WHEN the post-install message is shown, THEN it SHALL include instructions to run `kdo install` to pull the Docker container
4. WHEN the post-install message is shown, THEN it SHALL include instructions to run `kdo start` to begin using KDO
5. WHEN the post-install message is shown, THEN it SHALL mention that the man page is available via `man kdo`
6. WHEN the post-install script executes, THEN it SHALL not fail the installation if any informational commands fail

### Requirement 4: Pre-Removal Script Integration

**User Story:** As a user, I want the .deb package to clean up KDO resources when uninstalled, so that no orphaned containers or data remain on my system.

#### Acceptance Criteria

1. WHEN a .deb package is being removed, THEN a pre-remove script SHALL execute `kdo uninstall --force` if the kdo binary exists and is executable
2. WHEN the pre-remove script runs, THEN it SHALL handle cases where the kdo binary is not found gracefully
3. WHEN the pre-remove script runs, THEN it SHALL not fail the package removal if `kdo uninstall --force` returns an error
4. WHEN the pre-remove script runs, THEN it SHALL log cleanup actions to the system package manager log
5. WHEN package removal completes, THEN all installed files SHALL be removed from the system

### Requirement 5: GitHub Actions Workflow Integration

**User Story:** As a maintainer, I want the GitHub Actions release workflow to build and publish .deb packages automatically, so that they are available alongside other release artifacts.

#### Acceptance Criteria

1. WHEN the release workflow runs, THEN GoReleaser SHALL generate .deb packages in addition to existing artifacts
2. WHEN .deb packages are generated, THEN they SHALL be uploaded to the GitHub release alongside binaries and archives
3. WHEN .deb packages are generated, THEN their SHA256 checksums SHALL be included in `checksums.txt`
4. WHEN the workflow completes, THEN .deb packages SHALL be available for download from the GitHub releases page
5. WHEN the workflow runs, THEN existing functionality for binaries, archives, Homebrew, and Docker images SHALL remain unchanged

### Requirement 6: Cosign Signature Integration

**User Story:** As a security-conscious user, I want .deb packages to be included in the cryptographic signing process, so that I can verify their integrity and authenticity.

#### Acceptance Criteria

1. WHEN Cosign signs the checksums file, THEN .deb package checksums SHALL be included in the signed `checksums.txt`
2. WHEN users download .deb packages, THEN they SHALL be able to verify checksums using the signed `checksums.txt.sig` and `checksums.txt.pem` files
3. WHEN the signing process runs, THEN it SHALL not require changes to the existing Cosign workflow steps
4. WHEN signature verification is performed, THEN .deb packages SHALL be verifiable using the same process as other artifacts
5. WHEN the signing process completes, THEN signature files SHALL be uploaded to the GitHub release

### Requirement 7: Release Documentation Updates

**User Story:** As a user, I want clear installation instructions for .deb packages in the release notes, so that I know how to install KDO on Ubuntu and WSL systems.

#### Acceptance Criteria

1. WHEN a GitHub release is created, THEN the release footer SHALL include a new "Debian/Ubuntu" installation section
2. WHEN .deb installation instructions are provided, THEN they SHALL include commands for downloading the appropriate architecture package
3. WHEN .deb installation instructions are provided, THEN they SHALL include `sudo dpkg -i` command for installation
4. WHEN .deb installation instructions are provided, THEN they SHALL include checksum verification steps using `sha256sum`
5. WHEN .deb installation instructions are provided, THEN they SHALL mention post-installation steps (`kdo install`, setting API key)
6. WHEN .deb installation instructions are provided, THEN they SHALL include WSL compatibility notes

### Requirement 8: Architecture Support and Compatibility

**User Story:** As a user on different architectures, I want .deb packages available for my system architecture, so that I can install KDO regardless of whether I'm on Intel or ARM hardware.

#### Acceptance Criteria

1. WHEN .deb packages are generated, THEN they SHALL be built for `amd64` and `arm64` architectures only
2. WHEN .deb packages are created, THEN they SHALL be compatible with Ubuntu 20.04 LTS and later versions
3. WHEN .deb packages are created, THEN they SHALL be compatible with WSL Ubuntu distributions
4. WHEN .deb packages are installed, THEN they SHALL not conflict with packages in official Ubuntu repositories
5. WHEN .deb packages are created, THEN they SHALL specify appropriate libc version requirements for the target architecture

### Requirement 9: File Installation and Permissions

**User Story:** As a user, I want .deb packages to install files with correct permissions and locations, so that KDO integrates properly with the system.

#### Acceptance Criteria

1. WHEN a .deb package is installed, THEN the kdo binary SHALL be placed at `/usr/bin/kdo` with executable permissions (755)
2. WHEN a .deb package is installed, THEN the man page SHALL be placed at `/usr/share/man/man1/kdo.1.gz` with read permissions (644)
3. WHEN a .deb package is installed, THEN the `kdo` command SHALL be accessible from any directory via PATH
4. WHEN a .deb package is installed, THEN `man kdo` SHALL display the manual page correctly
5. WHEN a .deb package is installed, THEN no additional files SHALL be created outside the specified system locations

### Requirement 10: Workflow Backward Compatibility

**User Story:** As a maintainer, I want the updated workflow to maintain all existing functionality, so that current users and distribution methods are not affected.

#### Acceptance Criteria

1. WHEN the workflow is updated for .deb generation, THEN binary archives SHALL continue to be generated for all existing platforms
2. WHEN the workflow is updated for .deb generation, THEN Homebrew formula publishing SHALL continue to work unchanged
3. WHEN the workflow is updated for .deb generation, THEN Docker image building and publishing SHALL continue to work unchanged
4. WHEN the workflow is updated for .deb generation, THEN Cosign signing of existing artifacts SHALL continue to work unchanged
5. WHEN the workflow is updated for .deb generation, THEN the overall workflow execution time SHALL not increase by more than 2 minutes

### Requirement 11: Error Handling and Validation

**User Story:** As a maintainer, I want the workflow to handle .deb generation errors gracefully, so that release failures are debuggable and don't block other artifacts.

#### Acceptance Criteria

1. WHEN .deb package generation fails, THEN the workflow SHALL log detailed error information for debugging
2. WHEN .deb package generation fails, THEN other release artifacts SHALL still be published successfully
3. WHEN .deb packages are generated, THEN they SHALL be validated using `dpkg --info` to verify metadata
4. WHEN .deb packages are generated, THEN they SHALL be validated using `dpkg --contents` to verify file listing
5. WHEN the workflow completes, THEN all generated .deb packages SHALL be tested for basic installability in the CI environment

### Requirement 12: Configuration Maintainability

**User Story:** As a maintainer, I want the .deb package configuration to be maintainable and consistent with existing patterns, so that future updates are straightforward.

#### Acceptance Criteria

1. WHEN NFPM configuration is added to `.goreleaser.yml`, THEN it SHALL follow the same templating patterns as existing sections
2. WHEN NFPM configuration is added, THEN it SHALL reuse existing variables like `{{ .ProjectName }}`, `{{ .Version }}`, and `{{ .Arch }}`
3. WHEN NFPM configuration is added, THEN it SHALL be documented with comments explaining Ubuntu/WSL-specific settings
4. WHEN NFPM configuration is added, THEN it SHALL be positioned logically within the `.goreleaser.yml` structure
5. WHEN the configuration is updated, THEN it SHALL be validated using `goreleaser check` before committing

## Assumptions

1. **GoReleaser NFPM Support**: GoReleaser's NFPM feature supports all required .deb package customization options including scripts and file permissions
2. **GitHub Actions Environment**: The Ubuntu-based GitHub Actions runner has all necessary tools for .deb package generation without additional setup
3. **Package Signing**: Initial implementation will include .deb packages in checksum signing but not individual package signing, which can be added later
4. **Distribution Method**: .deb packages will be distributed through GitHub Releases rather than official Ubuntu/Debian repositories initially
5. **Docker Dependency**: Docker will not be specified as a hard package dependency, allowing users flexibility in container runtime choice
6. **Architecture Scope**: Only amd64 and arm64 architectures are required, matching current binary distribution support
7. **Ubuntu Version Support**: Ubuntu 20.04 LTS and later versions provide sufficient user coverage for initial release
8. **WSL Compatibility**: Standard .deb packages built for Ubuntu will work in WSL environments without special modifications
9. **File Ownership**: Standard package installation ownership (root:root) is appropriate for system-wide KDO installation
10. **Upgrade Handling**: Future package updates will use standard Debian package replacement mechanisms without requiring special upgrade scripts
11. **Build Performance**: Adding .deb generation will not significantly impact overall release workflow performance
12. **Template Compatibility**: Existing GoReleaser template variables and functions will work correctly in NFPM configuration sections