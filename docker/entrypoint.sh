#!/bin/bash
set -e

# KodeOps Container Entrypoint
# This script validates environment variables, sets up the user environment,
# and starts OpenCode as the specified user.

# Color codes for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
CYAN='\033[0;36m'
NC='\033[0m' # No Color

# =============================================================================
# User Setup Functions
# =============================================================================
# These functions handle creating the container user based on KDO_UID/KDO_GID
# environment variables passed from the host.

# Global variable to track if we're running as a non-root user
KDO_RUN_AS_USER=""

# setup_user
# Creates a user and group matching the host user's UID/GID.
# This ensures files created in the workspace are owned by the host user.
#
# Environment variables:
#   KDO_USER - Username to create (default: kdouser)
#   KDO_UID  - User ID (default: 1001, cannot be 0)
#   KDO_GID  - Group ID (default: 1001)
#
# Returns:
#   Sets KDO_RUN_AS_USER to the username if non-root user is configured
setup_user() {
    # Default UID/GID to 1001 if not set
    KDO_UID="${KDO_UID:-1001}"
    KDO_GID="${KDO_GID:-1001}"

    # UID must be non-zero for security
    if [ "$KDO_UID" = "0" ]; then
        print_error "Running as root (UID 0) is not allowed for security reasons"
        exit 1
    fi

    local username="${KDO_USER:-kdouser}"

    # Reject root username explicitly to prevent privilege escalation
    if [ "$username" = "root" ]; then
        print_error "Running as root user is not allowed for security reasons"
        exit 1
    fi
    local uid="$KDO_UID"
    local gid="$KDO_GID"
    local home_dir="/home/${username}"

    # Remove default ubuntu user/group to free up UID/GID 1000
    userdel ubuntu 2>/dev/null || true
    groupdel ubuntu 2>/dev/null || true

    # Create group if it doesn't exist
    if ! getent group "$gid" > /dev/null 2>&1; then
        if ! groupadd -g "$gid" "${username}group" 2>&1; then
            print_error "Failed to create group '${username}group' with GID=${gid}"
            print_error "groupadd command failed - check if GID is valid"
            exit 1
        fi
    fi

    # Create user if it doesn't exist
    if ! id "$username" > /dev/null 2>&1; then
        if ! useradd -m -u "$uid" -g "$gid" -d "$home_dir" -s /bin/bash "$username" 2>&1; then
            print_error "Failed to create user '${username}' with UID=${uid}, GID=${gid}"
            print_error "useradd command failed - check if UID/GID are valid"
            exit 1
        fi
    fi

    # Ensure home directory exists and has correct ownership
    mkdir -p "$home_dir"
    chown "$uid:$gid" "$home_dir"

    # Create .kdo directory in user's home
    mkdir -p "${home_dir}/.kdo"
    chown "$uid:$gid" "${home_dir}/.kdo"

    # Link root's installed tools to user's home (OpenCode, uv, etc.)
    if [ -d "/root/.opencode" ]; then
        if [ ! -d "${home_dir}/.opencode" ]; then
            cp -r /root/.opencode "${home_dir}/.opencode"
            chown -R "$uid:$gid" "${home_dir}/.opencode"
        fi
    fi

    # Ensure user can access Go toolchains
    if [ -d "/root/.kdo/toolchains" ]; then
        ln -sf /root/.kdo/toolchains "${home_dir}/.kdo/toolchains" 2>/dev/null || true
    fi

    # Set up uv for the user if installed
    if [ -d "/root/.local/bin" ]; then
        mkdir -p "${home_dir}/.local"
        chown "$uid:$gid" "${home_dir}/.local"
        ln -sf /root/.local/bin "${home_dir}/.local/bin" 2>/dev/null || true
    fi

    # Copy gitconfig if mounted at /root
    if [ -f "/root/.gitconfig" ]; then
        cp /root/.gitconfig "${home_dir}/.gitconfig" 2>/dev/null || true
        chown "$uid:$gid" "${home_dir}/.gitconfig" 2>/dev/null || true
    fi

    # Set up SSH access - symlink from root's .ssh if mounted
    if [ -d "/root/.ssh" ]; then
        mkdir -p "${home_dir}/.ssh"
        # Copy SSH config and known_hosts (symlinks don't work well with SSH permissions)
        for f in /root/.ssh/*; do
            if [ -f "$f" ]; then
                cp "$f" "${home_dir}/.ssh/" 2>/dev/null || true
            fi
        done
        chown -R "$uid:$gid" "${home_dir}/.ssh" 2>/dev/null || true
        chmod 700 "${home_dir}/.ssh" 2>/dev/null || true
        chmod 600 "${home_dir}/.ssh/"* 2>/dev/null || true
    fi

    # Give user access to workspace
    # Note: On bind mounts, chown may fail silently. The workspace should be
    # writable because the container user's UID/GID matches the host user's.
    # If the workspace is still not writable, it's likely a Docker Desktop
    # file sharing issue on macOS/Windows.
    if [ -d "/workspace" ]; then
        # Try to change ownership (works on Docker volumes, may fail on bind mounts)
        chown "$uid:$gid" /workspace 2>/dev/null || true
        
        # Verify workspace is writable by the user
        if ! su -s /bin/sh -c "test -w /workspace" "$username" 2>/dev/null; then
            print_warning "Workspace /workspace is not writable by user ${username}"
            print_warning "This may cause permission errors when creating files"
            print_progress "On macOS/Windows, ensure the directory is shared in Docker Desktop settings"
        fi
    fi

    KDO_RUN_AS_USER="$username"
}

# run_as_user <command> [args...]
# Executes a command as the configured user using gosu.
# Fails if no user is configured (KDO_RUN_AS_USER is empty).
run_as_user() {
    if [ -z "$KDO_RUN_AS_USER" ]; then
        print_error "Cannot run command: KDO_UID/KDO_GID environment variables were not set"
        print_error "Running as root is not allowed for security reasons"
        exit 1
    fi

    local home_dir="/home/${KDO_RUN_AS_USER}"
    # Set up environment for the user
    export HOME="$home_dir"
    export USER="$KDO_RUN_AS_USER"
    # Ensure PATH includes user's local bin and standard locations
    export PATH="${home_dir}/.local/bin:${home_dir}/.opencode/bin:/usr/local/go/bin:/usr/local/bin:/usr/bin:/bin:${PATH}"
    exec gosu "$KDO_RUN_AS_USER" "$@"
}

# =============================================================================
# Progress Reporting Functions
# =============================================================================
# These functions provide consistent formatting for status messages during
# container startup phases. They use color codes for visual distinction.

# Print a phase header with decorative borders
# Usage: print_phase "Phase Name"
print_phase() {
    local phase="$1"
    echo -e "${CYAN}━━━ ${phase} ━━━${NC}"
}

# Print a step indicator for actions being performed
# Usage: print_step "Step description"
print_step() {
    local step="$1"
    echo -e "${BLUE}→ ${step}${NC}"
}

# Print progress information (indented, no color)
# Usage: print_progress "Progress message"
print_progress() {
    local message="$1"
    echo -e "  ${message}"
}

# Print a success message with green checkmark
# Usage: print_success "Success message"
print_success() {
    local message="$1"
    echo -e "${GREEN}✓ ${message}${NC}"
}

# Print a warning message with yellow warning symbol
# Usage: print_warning "Warning message"
print_warning() {
    local message="$1"
    echo -e "${YELLOW}⚠ ${message}${NC}"
}

# Print an error message with red X symbol
# Usage: print_error "Error message"
print_error() {
    local message="$1"
    echo -e "${RED}✗ ${message}${NC}"
}

# =============================================================================
# Go Version Detection Functions
# =============================================================================
# These functions detect the required Go version from go.mod files.

# detect_go_version <go_mod_path>
# Parses a go.mod file and extracts the required Go version.
# Prefers the 'toolchain' directive over the 'go' directive.
#
# Arguments:
#   go_mod_path - Path to the go.mod file
#
# Returns:
#   Prints the Go version string (e.g., "1.24.12") to stdout
#   Returns empty string if file doesn't exist or can't be parsed
#
# Exit codes:
#   0 - Success (version found or file doesn't exist)
#   1 - Parse error (file exists but has invalid format)
#
# Example:
#   version=$(detect_go_version "/workspace/go.mod")
#   if [ -n "$version" ]; then
#       echo "Found Go version: $version"
#   fi
detect_go_version() {
    local go_mod_path="$1"
    
    # Check if file exists
    if [ ! -f "$go_mod_path" ]; then
        echo ""
        return 0
    fi
    
    # Try to extract toolchain directive first (preferred)
    # Pattern: toolchain go<version> where version is X.Y or X.Y.Z
    local toolchain_version
    toolchain_version=$(grep -E '^toolchain[[:space:]]+go[0-9]+\.[0-9]+\.?[0-9]*' "$go_mod_path" 2>/dev/null | \
        sed -E 's/^toolchain[[:space:]]+go([0-9]+\.[0-9]+\.?[0-9]*).*/\1/' | \
        head -n 1)
    
    if [ -n "$toolchain_version" ]; then
        echo "$toolchain_version"
        return 0
    fi
    
    # Fall back to go directive
    # Pattern: go <version> where version is X.Y or X.Y.Z
    local go_version
    go_version=$(grep -E '^go[[:space:]]+[0-9]+\.[0-9]+\.?[0-9]*' "$go_mod_path" 2>/dev/null | \
        sed -E 's/^go[[:space:]]+([0-9]+\.[0-9]+\.?[0-9]*).*/\1/' | \
        head -n 1)
    
    if [ -n "$go_version" ]; then
        echo "$go_version"
        return 0
    fi
    
    # No version found - return empty string
    echo ""
    return 0
}

# =============================================================================
# Toolchain Cache Management Functions
# =============================================================================
# These functions manage the local cache of downloaded Go toolchains.
# The cache persists across container restarts when ~/.kdo is mounted.

# Cache directory for downloaded Go toolchains
# This directory is created at container startup and persists via volume mount
TOOLCHAIN_CACHE="/root/.kdo/toolchains"

# is_toolchain_cached <version>
# Checks if a Go toolchain version is already cached and functional.
#
# Arguments:
#   version - Go version string (e.g., "1.24.12")
#
# Returns:
#   0 - Toolchain is cached and the go binary exists
#   1 - Toolchain is not cached or incomplete
#
# Example:
#   if is_toolchain_cached "1.24.12"; then
#       echo "Using cached toolchain"
#   fi
is_toolchain_cached() {
    local version="$1"
    local toolchain_path="${TOOLCHAIN_CACHE}/go${version}"
    local go_binary="${toolchain_path}/bin/go"
    
    # Check if the go binary exists and is executable
    if [ -x "$go_binary" ]; then
        return 0
    fi
    
    return 1
}

# get_cached_toolchain_path <version>
# Returns the path to a cached toolchain's root directory.
#
# Arguments:
#   version - Go version string (e.g., "1.24.12")
#
# Returns:
#   Prints the path to the toolchain root directory
#   Format: /root/.kdo/toolchains/go<version>
#
# Example:
#   path=$(get_cached_toolchain_path "1.24.12")
#   # Returns: /root/.kdo/toolchains/go1.24.12
get_cached_toolchain_path() {
    local version="$1"
    echo "${TOOLCHAIN_CACHE}/go${version}"
}

# =============================================================================
# Architecture Detection Functions
# =============================================================================
# These functions detect the container's CPU architecture for downloading
# the correct Go toolchain variant.

# detect_architecture
# Detects the container's CPU architecture and maps it to Go's architecture names.
#
# Arguments:
#   None
#
# Returns:
#   Prints the Go architecture name to stdout:
#   - "amd64" for x86_64 systems
#   - "arm64" for aarch64/arm64 systems
#   - "amd64" as default fallback for unknown architectures
#
# Exit codes:
#   0 - Always succeeds
#
# Example:
#   arch=$(detect_architecture)
#   echo "Downloading Go for linux/${arch}"
#
# Requirements: 6.1, 6.3
detect_architecture() {
    case $(uname -m) in
        x86_64) echo "amd64" ;;
        aarch64|arm64) echo "arm64" ;;
        *) echo "amd64" ;;  # Default fallback for unknown architectures
    esac
}

# get_download_url <version>
# Generates the download URL for a Go toolchain from the official Go download server.
#
# Arguments:
#   version - Go version string (e.g., "1.24.12")
#
# Returns:
#   Prints the complete download URL to stdout
#   Format: https://go.dev/dl/go<version>.linux-<arch>.tar.gz
#
# Exit codes:
#   0 - Always succeeds
#
# Example:
#   url=$(get_download_url "1.24.12")
#   # On amd64: https://go.dev/dl/go1.24.12.linux-amd64.tar.gz
#   # On arm64: https://go.dev/dl/go1.24.12.linux-arm64.tar.gz
#
# Requirements: 6.2
get_download_url() {
    local version="$1"
    local arch
    arch=$(detect_architecture)
    echo "https://go.dev/dl/go${version}.linux-${arch}.tar.gz"
}

# =============================================================================
# Toolchain Download Functions
# =============================================================================
# These functions handle downloading and extracting Go toolchains from the
# official Go download server (go.dev).

# download_with_progress <url> <output>
# Downloads a file from a URL with a custom progress bar display.
#
# This function uses curl to download a file while displaying a custom
# progress bar with filled (█) and empty (░) characters. It parses curl's
# progress output and renders a visual progress indicator.
#
# Arguments:
#   url    - The URL to download from
#   output - The output file path to save the download
#
# Returns:
#   The exit code from curl:
#   0 - Success (download completed)
#   Non-zero - Failure (network error, HTTP error, etc.)
#
# Side effects:
#   - Creates/overwrites the output file
#   - Displays progress bar to stdout during download
#
# Example:
#   if download_with_progress "https://go.dev/dl/go1.24.12.linux-amd64.tar.gz" "/tmp/go.tar.gz"; then
#       echo "Download complete"
#   else
#       echo "Download failed"
#   fi
#
# Requirements: 5.2
download_with_progress() {
    local url="$1"
    local output="$2"
    local curl_exit_code
    
    # Use curl with progress bar (-#) and parse the output to display custom format
    # -f: Fail silently on HTTP errors (returns exit code)
    # -S: Show errors even with -s
    # -L: Follow redirects
    # -#: Display progress bar
    # stdbuf -oL: Line-buffer the output for real-time parsing
    # tr '\r' '\n': Convert carriage returns to newlines for line-by-line processing
    curl -# -fSL "$url" -o "$output" 2>&1 | \
        stdbuf -oL tr '\r' '\n' | \
        while IFS= read -r line; do
            # Parse curl progress output and display custom format
            # Curl's progress bar outputs lines like "###  10.5%" or "100.0%"
            if [[ "$line" =~ ([0-9]+)(\.[0-9]+)?% ]]; then
                local pct="${BASH_REMATCH[1]}"
                # Calculate filled and empty portions of the progress bar
                # Using 33 characters total (100/3 ≈ 33)
                local filled=$((pct / 3))
                local empty=$((33 - filled))
                # Ensure we don't have negative values
                if [ "$filled" -lt 0 ]; then filled=0; fi
                if [ "$empty" -lt 0 ]; then empty=0; fi
                if [ "$filled" -gt 33 ]; then filled=33; fi
                if [ "$empty" -gt 33 ]; then empty=33; fi
                # Build the progress bar string
                local bar_filled=""
                local bar_empty=""
                for ((i=0; i<filled; i++)); do bar_filled+="█"; done
                for ((i=0; i<empty; i++)); do bar_empty+="░"; done
                # Print the progress bar with carriage return to overwrite
                printf "\r     [%s%s] %3d%%" "$bar_filled" "$bar_empty" "$pct"
            fi
        done
    curl_exit_code=${PIPESTATUS[0]}
    echo  # Newline after progress bar
    return "$curl_exit_code"
}

# download_toolchain <version>
# Downloads and extracts a Go toolchain to the cache directory.
#
# This function downloads the Go toolchain archive from go.dev, displays
# a progress bar during download, extracts it to the cache directory,
# and cleans up temporary files.
#
# Arguments:
#   version - Go version string (e.g., "1.24.12")
#
# Returns:
#   0 - Success (toolchain downloaded and extracted)
#   1 - Failure (download failed, extraction failed, or other error)
#
# Side effects:
#   - Creates directory: $TOOLCHAIN_CACHE/go<version>/
#   - Downloads and extracts Go toolchain to that directory
#   - Displays progress messages during download
#
# Example:
#   if download_toolchain "1.24.12"; then
#       echo "Toolchain downloaded successfully"
#   else
#       echo "Download failed"
#   fi
#
# Requirements: 2.1, 2.2, 5.2
download_toolchain() {
    local version="$1"
    local url
    local arch
    local temp_file
    local target_dir
    
    # Get download URL and architecture
    url=$(get_download_url "$version")
    arch=$(detect_architecture)
    target_dir="${TOOLCHAIN_CACHE}/go${version}"
    
    # Create a temporary file for the download
    temp_file=$(mktemp -t "go${version}.XXXXXX.tar.gz") || {
        print_error "Failed to create temporary file"
        return 1
    }
    
    # Ensure cleanup on exit (success or failure)
    # shellcheck disable=SC2064
    trap "rm -f '$temp_file'" RETURN
    
    # Display download information
    print_step "Downloading Go ${version} for linux/${arch}..."
    print_progress "URL: ${url}"
    
    # Download with curl, showing progress bar
    # -f: Fail silently on HTTP errors (returns exit code)
    # -S: Show errors even with -s
    # -L: Follow redirects
    # -#: Display progress bar
    # --connect-timeout: Timeout for connection phase
    # --max-time: Maximum time for entire operation (10 minutes for large downloads)
    if ! curl -fSL -# \
        --connect-timeout 30 \
        --max-time 600 \
        -o "$temp_file" \
        "$url" 2>&1; then
        print_error "Failed to download Go ${version} from ${url}"
        return 1
    fi
    
    # Verify the download is a valid gzip file
    if ! gzip -t "$temp_file" 2>/dev/null; then
        print_error "Downloaded file is not a valid gzip archive"
        return 1
    fi
    
    # Create the cache directory if it doesn't exist
    if ! mkdir -p "$TOOLCHAIN_CACHE"; then
        print_error "Failed to create cache directory: ${TOOLCHAIN_CACHE}"
        return 1
    fi
    
    # Remove any existing partial installation
    if [ -d "$target_dir" ]; then
        print_progress "Removing existing installation..."
        rm -rf "$target_dir"
    fi
    
    # Extract the archive
    # The Go archive contains a 'go/' directory at the root, so we extract
    # to a temp location and then rename to include the version
    print_step "Extracting to ${target_dir}..."
    
    # Create a temporary extraction directory
    local extract_dir
    extract_dir=$(mktemp -d -t "go-extract.XXXXXX") || {
        print_error "Failed to create extraction directory"
        return 1
    }
    
    # Extract the archive
    if ! tar -xzf "$temp_file" -C "$extract_dir" 2>/dev/null; then
        print_error "Failed to extract Go toolchain archive"
        rm -rf "$extract_dir"
        return 1
    fi
    
    # Move the extracted 'go' directory to the target location
    if [ -d "${extract_dir}/go" ]; then
        if ! mv "${extract_dir}/go" "$target_dir"; then
            print_error "Failed to move extracted toolchain to cache"
            rm -rf "$extract_dir"
            return 1
        fi
    else
        print_error "Extracted archive does not contain expected 'go' directory"
        rm -rf "$extract_dir"
        return 1
    fi
    
    # Clean up extraction directory
    rm -rf "$extract_dir"
    
    # Verify the toolchain is functional
    if [ ! -x "${target_dir}/bin/go" ]; then
        print_error "Extracted toolchain is missing go binary"
        rm -rf "$target_dir"
        return 1
    fi
    
    print_success "Go ${version} downloaded and cached"
    return 0
}

# =============================================================================
# Toolchain Activation Functions
# =============================================================================
# These functions handle activating a Go toolchain by updating the PATH
# environment variable to use the specified toolchain.

# activate_toolchain <toolchain_path>
# Activates a Go toolchain by prepending its bin directory to PATH.
#
# This function updates the PATH environment variable to use the specified
# Go toolchain. It verifies that the toolchain exists and is functional
# before and after activation.
#
# Arguments:
#   toolchain_path - Path to the toolchain root directory
#                    (e.g., "/root/.kdo/toolchains/go1.24.12")
#
# Returns:
#   0 - Success (toolchain activated and verified)
#   1 - Failure (toolchain invalid, missing, or verification failed)
#
# Side effects:
#   - Modifies PATH environment variable (prepends toolchain bin directory)
#   - Exports the updated PATH
#
# Example:
#   if activate_toolchain "/root/.kdo/toolchains/go1.24.12"; then
#       echo "Toolchain activated"
#       go version  # Uses the activated toolchain
#   else
#       echo "Activation failed"
#   fi
#
# Requirements: 2.4, 2.6
activate_toolchain() {
    local toolchain_path="$1"
    local bin_dir="${toolchain_path}/bin"
    local go_binary="${bin_dir}/go"
    
    # Verify the toolchain path is provided
    if [ -z "$toolchain_path" ]; then
        print_error "No toolchain path provided"
        return 1
    fi
    
    # Verify the toolchain directory exists
    if [ ! -d "$toolchain_path" ]; then
        print_error "Toolchain directory does not exist: ${toolchain_path}"
        return 1
    fi
    
    # Verify the bin directory exists
    if [ ! -d "$bin_dir" ]; then
        print_error "Toolchain bin directory does not exist: ${bin_dir}"
        return 1
    fi
    
    # Verify the go binary exists and is executable
    if [ ! -x "$go_binary" ]; then
        print_error "Go binary not found or not executable: ${go_binary}"
        return 1
    fi
    
    # Prepend the toolchain bin directory to PATH
    # This ensures the activated toolchain takes precedence over any other Go installation
    export PATH="${bin_dir}:${PATH}"
    
    # Verify activation by running go version
    # This confirms the correct toolchain is now active
    local version_output
    if ! version_output=$(go version 2>&1); then
        print_error "Failed to verify toolchain activation: ${version_output}"
        return 1
    fi
    
    # Verify that 'which go' resolves to our activated toolchain
    local which_go
    which_go=$(which go 2>/dev/null)
    if [ "$which_go" != "$go_binary" ]; then
        print_error "Toolchain activation failed: 'which go' returned ${which_go}, expected ${go_binary}"
        return 1
    fi
    
    print_success "Go toolchain activated: ${version_output}"
    return 0
}

# =============================================================================
# Version Resolution Functions
# =============================================================================
# These functions resolve the Go version to use, supporting environment
# variable overrides and automatic detection from go.mod.

# is_valid_go_version <version>
# Validates that a string is a valid Go version format.
#
# Valid formats:
#   - X.Y (e.g., "1.24", "2.0")
#   - X.Y.Z (e.g., "1.24.12", "2.0.0")
#
# Invalid formats:
#   - go1.24 (has "go" prefix)
#   - v1.24.12 (has "v" prefix)
#   - 1.24.12.4 (too many parts)
#   - abc (non-numeric)
#   - empty string
#
# Arguments:
#   version - Version string to validate
#
# Returns:
#   0 - Valid version format
#   1 - Invalid version format
#
# Example:
#   if is_valid_go_version "1.24.12"; then
#       echo "Valid version"
#   fi
#
# Requirements: 7.3
is_valid_go_version() {
    local version="$1"
    
    # Empty string is invalid
    if [ -z "$version" ]; then
        return 1
    fi
    
    # Version must match pattern: X.Y or X.Y.Z where X, Y, Z are numbers
    # Pattern breakdown:
    #   ^[0-9]+     - Start with one or more digits (major version)
    #   \.          - Followed by a literal dot
    #   [0-9]+      - Followed by one or more digits (minor version)
    #   (\.         - Optionally followed by a literal dot
    #   [0-9]+)?    - And one or more digits (patch version)
    #   $           - End of string (no trailing characters)
    if [[ "$version" =~ ^[0-9]+\.[0-9]+(\.[0-9]+)?$ ]]; then
        return 0
    fi
    
    return 1
}

# resolve_go_version [go_mod_path]
# Resolves the Go version to use based on environment variable or go.mod detection.
#
# Resolution order:
#   1. If KDO_GO_VERSION is set to "base", return empty string (use base Go version)
#   2. If KDO_GO_VERSION is set to a valid version format, return that version
#   3. If KDO_GO_VERSION is set to an invalid format, log warning and fall back to go.mod
#   4. If KDO_GO_VERSION is not set, detect version from go.mod
#
# Arguments:
#   go_mod_path - Optional path to go.mod file (default: /workspace/go.mod)
#
# Returns:
#   Prints the resolved Go version string to stdout (e.g., "1.24.12")
#   Returns empty string if:
#     - KDO_GO_VERSION is "base"
#     - No version could be detected from go.mod
#     - go.mod doesn't exist
#
# Exit codes:
#   0 - Always succeeds (fallback behavior ensures success)
#
# Environment variables:
#   KDO_GO_VERSION - Override automatic version detection
#                    Set to "base" to use the container's base Go version
#                    Set to a version like "1.24.12" to use that specific version
#
# Example:
#   # Use environment variable override
#   export KDO_GO_VERSION="1.24.12"
#   version=$(resolve_go_version)  # Returns "1.24.12"
#
#   # Use base Go version
#   export KDO_GO_VERSION="base"
#   version=$(resolve_go_version)  # Returns ""
#
#   # Automatic detection from go.mod
#   unset KDO_GO_VERSION
#   version=$(resolve_go_version "/workspace/go.mod")  # Returns version from go.mod
#
# Requirements: 7.1, 7.2, 7.3
resolve_go_version() {
    local go_mod_path="${1:-/workspace/go.mod}"
    
    # Check if KDO_GO_VERSION environment variable is set
    if [ -n "$KDO_GO_VERSION" ]; then
        # Handle "base" special value - use base Go version (return empty)
        if [ "$KDO_GO_VERSION" = "base" ]; then
            print_progress "KDO_GO_VERSION=base - using base Go version"
            echo ""
            return 0
        fi
        
        # Validate the version format
        if is_valid_go_version "$KDO_GO_VERSION"; then
            print_progress "KDO_GO_VERSION=${KDO_GO_VERSION} - using specified version"
            echo "$KDO_GO_VERSION"
            return 0
        fi
        
        # Invalid format - log warning and fall back to go.mod detection
        print_warning "KDO_GO_VERSION='${KDO_GO_VERSION}' is not a valid version format"
        print_progress "Valid formats: X.Y (e.g., 1.24) or X.Y.Z (e.g., 1.24.12)"
        print_progress "Falling back to go.mod detection..."
    fi
    
    # Fall back to go.mod detection
    local detected_version
    detected_version=$(detect_go_version "$go_mod_path")
    
    if [ -n "$detected_version" ]; then
        echo "$detected_version"
    else
        echo ""
    fi
    
    return 0
}

# =============================================================================
# Development Setup Functions
# =============================================================================
# These functions handle running development setup commands after the Go
# toolchain is ready. They detect the appropriate setup mechanism and
# execute it, continuing on failure (non-fatal).

# run_dev_setup [workspace_path]
# Detects and runs the appropriate development setup command.
#
# This function checks for common development setup mechanisms in the workspace
# and runs the appropriate command. It supports:
#   1. Mage-based setup (magefiles/ directory → mage setup)
#   2. Make-based setup (Makefile with setup target → make setup)
#
# The function is non-fatal: if setup fails, it logs a warning and continues.
# This ensures container startup is not blocked by setup failures.
#
# Arguments:
#   workspace_path - Optional path to workspace directory (default: /workspace)
#
# Returns:
#   0 - Success (setup ran successfully or no setup needed)
#   0 - Also returns 0 on failure (non-fatal, logs warning)
#
# Environment variables:
#   KDO_GO_SKIP_SETUP - If set to any non-empty value, skip setup entirely
#
# Side effects:
#   - May install development dependencies (golangci-lint, etc.)
#   - May download Go modules
#   - Displays progress messages during setup
#
# Example:
#   # Run setup in default workspace
#   run_dev_setup
#
#   # Run setup in custom workspace
#   run_dev_setup "/path/to/workspace"
#
#   # Skip setup entirely
#   export KDO_GO_SKIP_SETUP=1
#   run_dev_setup  # Does nothing
#
# Requirements: 4.1, 4.2, 4.3, 4.4
run_dev_setup() {
    local workspace_path="${1:-/workspace}"
    
    # Check if setup should be skipped via environment variable
    if [ -n "$KDO_GO_SKIP_SETUP" ]; then
        print_progress "KDO_GO_SKIP_SETUP is set - skipping development setup"
        return 0
    fi
    
    # Check for magefiles/ directory (preferred setup mechanism)
    if [ -d "${workspace_path}/magefiles" ]; then
        print_step "Detected magefiles/ - running mage setup..."
        
        # Run mage setup from the workspace directory
        # Use pushd/popd to change directory temporarily
        if pushd "$workspace_path" > /dev/null 2>&1; then
            if mage setup 2>&1; then
                print_success "Development setup complete (mage setup)"
            else
                print_warning "mage setup failed, continuing..."
            fi
            popd > /dev/null 2>&1 || true
        else
            print_warning "Could not change to workspace directory, skipping setup"
        fi
        
        return 0
    fi
    
    # Check for Makefile with setup target
    if [ -f "${workspace_path}/Makefile" ]; then
        # Check if Makefile has a 'setup' target
        # Use grep to look for a line starting with 'setup:' or 'setup :' (with optional spaces)
        if grep -qE '^setup[[:space:]]*:' "${workspace_path}/Makefile" 2>/dev/null; then
            print_step "Detected Makefile with setup target - running make setup..."
            
            # Run make setup from the workspace directory
            if pushd "$workspace_path" > /dev/null 2>&1; then
                if make setup 2>&1; then
                    print_success "Development setup complete (make setup)"
                else
                    print_warning "make setup failed, continuing..."
                fi
                popd > /dev/null 2>&1 || true
            else
                print_warning "Could not change to workspace directory, skipping setup"
            fi
            
            return 0
        fi
    fi
    
    # No setup mechanism detected - skip silently
    print_progress "No setup mechanism detected (magefiles/ or Makefile with setup target)"
    return 0
}

# =============================================================================
# Go Toolchain Sync Orchestration
# =============================================================================
# This function orchestrates the complete Go toolchain synchronization process,
# coordinating version resolution, caching, downloading, and activation.

# sync_go_toolchain [go_mod_path]
# Main orchestration function for Go toolchain synchronization.
#
# This function coordinates the complete toolchain sync process:
#   1. Resolve the required Go version (from env var or go.mod)
#   2. Check if the toolchain is already cached
#   3. Download the toolchain if not cached
#   4. Activate the toolchain by updating PATH
#
# Arguments:
#   go_mod_path - Optional path to go.mod file (default: /workspace/go.mod)
#
# Returns:
#   0 - Success (toolchain synced and activated, or using base version)
#   1 - Failure (download failed, activation failed, etc.)
#
# Environment variables:
#   KDO_GO_VERSION - Override automatic version detection
#                    Set to "base" to use the container's base Go version
#                    Set to a version like "1.24.12" to use that specific version
#
# Side effects:
#   - May download Go toolchain to cache directory
#   - Modifies PATH environment variable
#   - Displays progress messages during sync
#
# Example:
#   # Sync toolchain from go.mod
#   if sync_go_toolchain; then
#       echo "Toolchain ready"
#       go version
#   fi
#
#   # Sync with custom go.mod path
#   sync_go_toolchain "/path/to/go.mod"
#
# Requirements: 1.1, 2.1, 2.3, 3.2, 5.1, 5.3, 5.5
sync_go_toolchain() {
    local go_mod_path="${1:-/workspace/go.mod}"
    local version
    local toolchain_path
    
    print_step "Resolving Go version..."
    
    # Resolve the required Go version
    version=$(resolve_go_version "$go_mod_path")
    
    # If no version specified, use base Go version
    if [ -z "$version" ]; then
        print_progress "No specific Go version required"
        print_success "Using base Go version: $(go version 2>/dev/null | sed 's/go version //')"
        return 0
    fi
    
    print_progress "Required Go version: ${version}"
    
    # Get the toolchain path
    toolchain_path=$(get_cached_toolchain_path "$version")
    
    # Check if toolchain is already cached
    if is_toolchain_cached "$version"; then
        print_progress "Toolchain found in cache: ${toolchain_path}"
    else
        print_progress "Toolchain not cached, downloading..."
        
        # Ensure cache directory exists
        if ! mkdir -p "$TOOLCHAIN_CACHE"; then
            print_error "Failed to create cache directory: ${TOOLCHAIN_CACHE}"
            return 1
        fi
        
        # Download the toolchain
        if ! download_toolchain "$version"; then
            print_error "Failed to download Go ${version}"
            print_warning "Falling back to base Go version"
            print_success "Using base Go version: $(go version 2>/dev/null | sed 's/go version //')"
            return 0
        fi
    fi
    
    # Activate the toolchain
    print_step "Activating Go ${version}..."
    if ! activate_toolchain "$toolchain_path"; then
        print_error "Failed to activate Go ${version}"
        print_warning "Falling back to base Go version"
        print_success "Using base Go version: $(go version 2>/dev/null | sed 's/go version //')"
        return 0
    fi
    
    return 0
}

# =============================================================================
# Main Entrypoint Execution
# =============================================================================

print_phase "Phase 1: User Setup"

# Set up user based on KDO_UID/KDO_GID environment variables
# Running as root is not allowed for security reasons
print_step "Setting up container user..."
setup_user
if [ -n "$KDO_RUN_AS_USER" ]; then
    print_success "Container will run as user: ${KDO_RUN_AS_USER} (UID=${KDO_UID}, GID=${KDO_GID:-$KDO_UID})"
fi
echo ""

print_phase "Phase 2: Environment Validation"
print_step "Checking required environment variables..."

# Validate required environment variables
if [ -z "$OPENROUTER_API_KEY" ]; then
    print_error "OPENROUTER_API_KEY environment variable is required"
    echo ""
    echo "Please set your OpenRouter API key:"
    echo "  export OPENROUTER_API_KEY='sk-or-v1-xxxxx'"
    echo ""
    echo "Get your API key at: https://openrouter.ai/keys"
    exit 1
fi

print_success "OPENROUTER_API_KEY is set"

# Check optional environment variables
if [ -n "$GITHUB_TOKEN" ]; then
    print_success "GITHUB_TOKEN is set"
else
    print_warning "GITHUB_TOKEN not set - GitHub integration will be limited"
fi

if [ -n "$TAVILY_API_KEY" ]; then
    print_success "TAVILY_API_KEY is set"
else
    print_warning "TAVILY_API_KEY not set - Web search will be disabled"
fi

# Show OpenCode config location based on user
if [ -n "$KDO_RUN_AS_USER" ]; then
    print_success "KodeOps defaults configured at /home/${KDO_RUN_AS_USER}/.opencode"
else
    print_success "KodeOps defaults configured at /root/.opencode"
fi
echo ""

# =============================================================================
# Phase 3: Go Toolchain Sync
# =============================================================================
print_phase "Phase 3: Go Toolchain Sync"

# Sync Go toolchain if workspace has go.mod
if [ -f "/workspace/go.mod" ]; then
    if ! sync_go_toolchain "/workspace/go.mod"; then
        print_warning "Go toolchain sync encountered issues, continuing with base version"
    fi
else
    print_progress "No go.mod found in workspace"
    print_success "Using base Go version: $(go version 2>/dev/null | sed 's/go version //')"
fi
echo ""

# =============================================================================
# Phase 4: Development Setup
# =============================================================================
print_phase "Phase 4: Development Setup"

# Run development setup if available
run_dev_setup "/workspace"
echo ""

# =============================================================================
# Phase 5: Ready
# =============================================================================
print_phase "Phase 5: Ready"
print_success "KodeOps container is ready"
echo ""

# Execute opencode as the configured user
run_as_user opencode "$@"
