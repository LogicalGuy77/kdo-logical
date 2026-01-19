# Requirements Document

## Introduction

This document defines the requirements for automating Git commit hooks (pre-commit and pre-push) for the kdo project. The feature provides a Mage-based installation mechanism that sets up hooks to run linting, formatting, building, and testing automatically during the Git workflow. The implementation follows the project's build system isolation principle, keeping all hook-related code within the magefiles/ directory.

## Glossary

- **Hook_Manager**: The component responsible for installing, uninstalling, and managing Git hooks
- **Pre_Commit_Hook**: A Git hook that executes before a commit is finalized
- **Pre_Push_Hook**: A Git hook that executes before changes are pushed to a remote repository
- **Hook_Script**: The executable script placed in .git/hooks/ that invokes Mage targets
- **Git_Hooks_Directory**: The .git/hooks/ directory where Git looks for hook scripts
- **Mage_Target**: A build target defined in magefiles/magefile.go

## Requirements

### Requirement 1: Hook Installation

**User Story:** As a developer, I want to install Git hooks via a single Mage command, so that I can quickly set up automated quality checks without manual configuration.

#### Acceptance Criteria

1. WHEN a developer runs `mage hooks:install`, THE Hook_Manager SHALL create executable pre-commit and pre-push scripts in the Git_Hooks_Directory
2. WHEN the Git_Hooks_Directory does not exist, THE Hook_Manager SHALL return an error indicating the directory is not a Git repository
3. WHEN hooks already exist in the Git_Hooks_Directory, THE Hook_Manager SHALL preserve existing hook content by appending to the file rather than overwriting
4. WHEN installation completes successfully, THE Hook_Manager SHALL display a confirmation message listing the installed hooks
5. THE Hook_Script SHALL be created with executable permissions (0755)

### Requirement 2: Hook Uninstallation

**User Story:** As a developer, I want to uninstall Git hooks via a Mage command, so that I can remove automated checks when needed.

#### Acceptance Criteria

1. WHEN a developer runs `mage hooks:uninstall`, THE Hook_Manager SHALL remove the kdo-managed sections from pre-commit and pre-push scripts
2. WHEN removing kdo-managed sections, THE Hook_Manager SHALL preserve any non-kdo hook content (such as Git LFS hooks)
3. WHEN no kdo-managed hooks exist, THE Hook_Manager SHALL display a message indicating no hooks were found to remove
4. WHEN uninstallation completes successfully, THE Hook_Manager SHALL display a confirmation message

### Requirement 3: Pre-Commit Hook Behavior

**User Story:** As a developer, I want the pre-commit hook to run linting and formatting checks, so that I can catch code quality issues before committing.

#### Acceptance Criteria

1. WHEN a commit is initiated, THE Pre_Commit_Hook SHALL execute `mage lint:fmt` to format staged Go files
2. WHEN a commit is initiated, THE Pre_Commit_Hook SHALL execute `mage lint:check` to run golangci-lint
3. IF `mage lint:check` fails, THEN THE Pre_Commit_Hook SHALL abort the commit and display the linting errors
4. IF `mage lint:fmt` modifies files, THEN THE Pre_Commit_Hook SHALL display a message instructing the developer to re-stage the formatted files
5. WHEN all checks pass, THE Pre_Commit_Hook SHALL allow the commit to proceed

### Requirement 4: Pre-Push Hook Behavior

**User Story:** As a developer, I want the pre-push hook to run builds and tests, so that I can ensure code quality before pushing to the remote repository.

#### Acceptance Criteria

1. WHEN a push is initiated, THE Pre_Push_Hook SHALL execute `mage build:binary` to verify the code compiles
2. WHEN a push is initiated, THE Pre_Push_Hook SHALL execute `mage test:unit` to run unit tests
3. IF `mage build:binary` fails, THEN THE Pre_Push_Hook SHALL abort the push and display the build errors
4. IF `mage test:unit` fails, THEN THE Pre_Push_Hook SHALL abort the push and display the test failures
5. WHEN all checks pass, THE Pre_Push_Hook SHALL allow the push to proceed
6. THE Pre_Push_Hook SHALL preserve existing Git LFS pre-push functionality when present

### Requirement 5: Hook Status Checking

**User Story:** As a developer, I want to check the status of installed hooks, so that I can verify my development environment is properly configured.

#### Acceptance Criteria

1. WHEN a developer runs `mage hooks:status`, THE Hook_Manager SHALL display whether pre-commit hook is installed
2. WHEN a developer runs `mage hooks:status`, THE Hook_Manager SHALL display whether pre-push hook is installed
3. WHEN hooks are installed, THE Hook_Manager SHALL indicate which Mage targets each hook executes
4. WHEN hooks are not installed, THE Hook_Manager SHALL suggest running `mage hooks:install`

### Requirement 6: Hook Script Generation

**User Story:** As a developer, I want hook scripts to be generated in Go rather than shell scripts, so that the implementation follows the project's minimal shell script philosophy.

#### Acceptance Criteria

1. THE Hook_Manager SHALL generate hook scripts that invoke Mage targets via subprocess execution
2. THE Hook_Script SHALL include a marker comment to identify kdo-managed sections (e.g., `# KDO-HOOKS-START` and `# KDO-HOOKS-END`)
3. THE Hook_Script SHALL use minimal shell scripting limited to invoking the Mage binary
4. THE Hook_Script SHALL check for Mage availability and display a helpful error if not found
5. THE Hook_Script SHALL support both Unix-like systems (Linux, macOS) and provide clear documentation for Windows users

### Requirement 7: Build System Isolation

**User Story:** As a maintainer, I want hook management code to be isolated in magefiles/, so that the build system remains functional even when the main codebase has compilation errors.

#### Acceptance Criteria

1. THE Hook_Manager implementation SHALL reside entirely within the magefiles/ directory
2. THE Hook_Manager SHALL NOT import any packages from internal/, cmd/, or other main codebase directories
3. THE Hook_Manager SHALL use only standard library, Mage framework, and build-tag isolated code
4. THE Hook_Manager SHALL execute Mage targets via CLI subprocess calls rather than direct Go function imports

### Requirement 8: Skip Hook Mechanism

**User Story:** As a developer, I want to bypass hooks when necessary, so that I can make emergency commits or pushes without running all checks.

#### Acceptance Criteria

1. WHEN the `--no-verify` flag is passed to `git commit`, THE Pre_Commit_Hook SHALL be skipped (standard Git behavior)
2. WHEN the `--no-verify` flag is passed to `git push`, THE Pre_Push_Hook SHALL be skipped (standard Git behavior)
3. THE Hook_Manager documentation SHALL explain how to bypass hooks using `--no-verify`
