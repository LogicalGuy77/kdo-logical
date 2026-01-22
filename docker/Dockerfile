# Production Dockerfile for KodeOps
# This image contains all dependencies for running KodeOps in production.

FROM ubuntu:24.04

LABEL org.opencontainers.image.source="https://github.com/kodeops-ai/kdo"
LABEL org.opencontainers.image.description="KodeOps AI-Powered SDLC Automation"
LABEL org.opencontainers.image.licenses="Apache-2.0"

# Prevent interactive prompts during package installation
ENV DEBIAN_FRONTEND=noninteractive

# Install system dependencies
RUN apt-get update && apt-get install -y \
    curl \
    git \
    git-lfs \
    ca-certificates \
    gnupg \
    shellcheck \
    gcc \
    libc6-dev \
    && rm -rf /var/lib/apt/lists/* \
    && git lfs install

# Install GitHub CLI
RUN curl -fsSL https://cli.github.com/packages/githubcli-archive-keyring.gpg | dd of=/usr/share/keyrings/githubcli-archive-keyring.gpg \
    && chmod go+r /usr/share/keyrings/githubcli-archive-keyring.gpg \
    && echo "deb [arch=$(dpkg --print-architecture) signed-by=/usr/share/keyrings/githubcli-archive-keyring.gpg] https://cli.github.com/packages stable main" | tee /etc/apt/sources.list.d/github-cli.list > /dev/null \
    && apt-get update \
    && apt-get install -y gh \
    && rm -rf /var/lib/apt/lists/*

# Install Node.js 22.x for MCP server support
RUN curl -fsSL https://deb.nodesource.com/setup_22.x | bash - \
    && apt-get install -y nodejs \
    && rm -rf /var/lib/apt/lists/*

# Install uv (Python package manager) for Python-based MCP servers
RUN curl -LsSf https://astral.sh/uv/install.sh | sh
ENV PATH="/root/.local/bin:${PATH}"

# Install Go 1.24
# Note: Update the URL when Go 1.24 is released. Using 1.23 as placeholder.
# This is the base Go version used when no specific version is required.
ARG GO_VERSION=1.23.4
ARG TARGETARCH
RUN GOARCH=$(echo ${TARGETARCH} | sed 's/arm64/arm64/;s/amd64/amd64/') && \
    curl -fsSL "https://go.dev/dl/go${GO_VERSION}.linux-${GOARCH}.tar.gz" | tar -C /usr/local -xzf -
ENV PATH="/usr/local/go/bin:${PATH}"
ENV GOPATH="/root/go"
ENV PATH="${GOPATH}/bin:${PATH}"

# Install Mage build tool
# Download pre-built binary to avoid QEMU emulation issues with go install
ARG MAGE_VERSION=1.15.0
RUN MAGE_ARCH=$([ "${TARGETARCH}" = "arm64" ] && echo "ARM64" || echo "64bit") && \
    curl -fsSL "https://github.com/magefile/mage/releases/download/v${MAGE_VERSION}/mage_${MAGE_VERSION}_Linux-${MAGE_ARCH}.tar.gz" | tar -xzf - -C /tmp && \
    mv /tmp/mage /usr/local/bin/mage && \
    chmod +x /usr/local/bin/mage

# Create toolchain cache directory for Go version synchronization
# This directory stores downloaded Go toolchains and persists via volume mount
RUN mkdir -p /root/.kdo/toolchains

# Pre-install required MCP servers globally
RUN npm install -g \
    @modelcontextprotocol/server-github \
    @modelcontextprotocol/server-memory \
    @upstash/context7-mcp \
    && npm cache clean --force

# Install OpenCode CLI
RUN curl -fsSL https://opencode.ai/install | bash -s -- --no-modify-path \
    && ln -sf /root/.opencode/bin/opencode /usr/local/bin/opencode

# Copy all OpenCode components to /root/.opencode (single location)
COPY defaults/opencode.json /root/.opencode/opencode.json
COPY defaults/command/ /root/.opencode/commands/
COPY defaults/agent/ /root/.opencode/agents/
COPY defaults/skill/ /root/.opencode/skills/
COPY defaults/docs/ /root/.opencode/docs/
COPY defaults/templates/ /root/.opencode/templates/

# Copy compiled binary
COPY bin/kdo /usr/local/bin/kdo
RUN chmod +x /usr/local/bin/kdo

# Copy entrypoint script
COPY docker/entrypoint.sh /entrypoint.sh
RUN chmod +x /entrypoint.sh

# Create workspace directory
RUN mkdir -p /workspace

# Set working directory
WORKDIR /workspace

# Use entrypoint for runtime configuration
ENTRYPOINT ["/entrypoint.sh"]

# Default command: OpenCode TUI
CMD ["opencode"]
