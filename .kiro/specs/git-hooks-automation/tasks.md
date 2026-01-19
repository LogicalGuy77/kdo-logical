# Implementation Plan: Git Hooks Automation

## Overview

This implementation plan breaks down the git-hooks-automation feature into discrete coding tasks. All code will be implemented in the `magefiles/` directory following the build system isolation principle. The implementation uses Go with the Mage build framework.

## Tasks

- [x] 1. Create hooks.go with core data structures and constants
  - Create `magefiles/hooks.go` with build tag `//go:build mage`
  - Define constants: `kdoHooksStartMarker`, `kdoHooksEndMarker`, `hookFilePermissions`
  - Define `hookType` type and constants (`hookPreCommit`, `hookPrePush`)
  - Define `hookStatus` struct
  - _Requirements: 6.2_

- [x] 2. Implement Git repository detection
  - [x] 2.1 Implement `findGitHooksDir()` function
    - Walk up directory tree looking for `.git/hooks`
    - Return error if not in a Git repository
    - _Requirements: 1.2_
  
  - [x] 2.2 Write unit tests for `findGitHooksDir()`
    - Test in valid Git repository
    - Test in non-Git directory (error case)
    - _Requirements: 1.2_

- [x] 3. Implement hook file operations
  - [x] 3.1 Implement `readHookFile()` function
    - Read existing hook content from `.git/hooks/`
    - Return empty string if file doesn't exist
    - _Requirements: 1.3_
  
  - [x] 3.2 Implement `writeHookFile()` function
    - Write content to hook file with 0755 permissions
    - Create file if it doesn't exist
    - _Requirements: 1.5_
  
  - [x] 3.3 Write unit tests for file operations
    - Test read existing file
    - Test read non-existent file
    - Test write with correct permissions
    - _Requirements: 1.3, 1.5_

- [x] 4. Implement marker section handling
  - [x] 4.1 Implement `hasKdoSection()` function
    - Check if content contains both start and end markers
    - _Requirements: 6.2_
  
  - [x] 4.2 Implement `extractKdoSection()` function
    - Extract content between markers (inclusive)
    - Return empty string if markers not found
    - _Requirements: 2.1_
  
  - [x] 4.3 Implement `removeKdoSection()` function
    - Remove content between markers (inclusive)
    - Preserve all other content
    - _Requirements: 2.1, 2.2_
  
  - [x] 4.4 Write unit tests for marker handling
    - Test detection with markers present
    - Test detection without markers
    - Test extraction of kdo section
    - Test removal preserving other content
    - _Requirements: 2.1, 2.2, 6.2_
  
  - [x] 4.5 Write property test for marker section extraction
    - **Property 6: Marker Section Extraction Correctness**
    - **Validates: Requirements 2.1, 6.2**

- [x] 5. Checkpoint - Ensure all tests pass
  - Ensure all tests pass, ask the user if questions arise.

- [x] 6. Implement hook script generation
  - [x] 6.1 Implement `generatePreCommitScript()` function
    - Generate shell script with markers
    - Include mage availability check
    - Include `mage hooks:preCommit` invocation
    - _Requirements: 3.1, 3.2, 6.1, 6.2, 6.4_
  
  - [x] 6.2 Implement `generatePrePushScript()` function
    - Generate shell script with markers
    - Include mage availability check
    - Include `mage hooks:prePush` invocation
    - _Requirements: 4.1, 4.2, 6.1, 6.2, 6.4_
  
  - [x] 6.3 Write unit tests for script generation
    - Verify pre-commit script contains correct elements
    - Verify pre-push script contains correct elements
    - _Requirements: 6.1, 6.2, 6.4_
  
  - [x] 6.4 Write property test for generated scripts
    - **Property 5: Generated Scripts Contain Required Elements**
    - **Validates: Requirements 6.1, 6.2**

- [x] 7. Implement Hooks namespace targets
  - [x] 7.1 Implement `Hooks.Install()` target
    - Find Git hooks directory
    - Read existing hook files
    - Append kdo section if not present
    - Write hook files with executable permissions
    - Display confirmation message
    - _Requirements: 1.1, 1.3, 1.4, 1.5_
  
  - [x] 7.2 Implement `Hooks.Uninstall()` target
    - Find Git hooks directory
    - Read existing hook files
    - Remove kdo sections
    - Write updated files or remove if empty
    - Display confirmation message
    - _Requirements: 2.1, 2.2, 2.3, 2.4_
  
  - [x] 7.3 Implement `Hooks.Status()` target
    - Find Git hooks directory
    - Check for kdo sections in each hook
    - Display installation status
    - Suggest install command if not installed
    - _Requirements: 5.1, 5.2, 5.3, 5.4_
  
  - [x] 7.4 Write unit tests for Hooks namespace targets
    - Test install in clean repository
    - Test install with existing hooks
    - Test uninstall with kdo hooks
    - Test uninstall with mixed content
    - Test status reporting
    - _Requirements: 1.1, 1.3, 2.1, 2.2, 5.1, 5.2_

- [x] 8. Implement hook execution targets
  - [x] 8.1 Implement `Hooks.PreCommit()` target
    - Execute `Lint.Fmt()` via mg.Deps
    - Execute `Lint.Check()` via mg.Deps
    - Return error if any check fails
    - _Requirements: 3.1, 3.2, 3.3, 3.5_
  
  - [x] 8.2 Implement `Hooks.PrePush()` target
    - Execute `Build.Binary()` via mg.Deps
    - Execute `Test.Unit()` via mg.Deps
    - Return error if any check fails
    - _Requirements: 4.1, 4.2, 4.3, 4.4, 4.5_
  
  - [x] 8.3 Write unit tests for hook execution targets
    - Test preCommit calls correct targets
    - Test prePush calls correct targets
    - _Requirements: 3.1, 3.2, 4.1, 4.2_

- [x] 9. Checkpoint - Ensure all tests pass
  - Ensure all tests pass, ask the user if questions arise.

- [x] 10. Write property-based tests for installation
  - [x] 10.1 Write property test for installation creates executable files
    - **Property 1: Installation Creates Executable Hook Files**
    - **Validates: Requirements 1.1, 1.5**
  
  - [x] 10.2 Write property test for content preservation on install
    - **Property 2: Content Preservation on Installation**
    - **Validates: Requirements 1.3, 4.6**
  
  - [x] 10.3 Write property test for content preservation on uninstall
    - **Property 3: Content Preservation on Uninstallation**
    - **Validates: Requirements 2.1, 2.2**
  
  - [x] 10.4 Write property test for install-uninstall round trip
    - **Property 4: Install-Uninstall Round Trip**
    - **Validates: Requirements 1.3, 2.1, 2.2**

- [x] 11. Add documentation
  - [x] 11.1 Add hook usage documentation to README or docs/
    - Document `mage hooks:install` command
    - Document `mage hooks:uninstall` command
    - Document `mage hooks:status` command
    - Document `--no-verify` bypass option
    - _Requirements: 8.3_
  
  - [x] 11.2 Add inline documentation to hooks.go
    - Add package-level documentation
    - Add function documentation for all exported functions
    - _Requirements: 7.1_

- [x] 12. Final checkpoint - Ensure all tests pass
  - Ensure all tests pass, ask the user if questions arise.

## Notes

- All tasks are required for comprehensive implementation
- All code must be in `magefiles/` directory with `//go:build mage` tag
- Property tests require `-tags=mage,property` build tag
- Unit tests require `-tags=mage` build tag
- Each task references specific requirements for traceability
