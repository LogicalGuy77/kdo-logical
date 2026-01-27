# Multi-target Dockerfile for KodeOps
# Build with: docker build --target <production|development> -t kdo:<tag> .

# =============================================================================
# BASE STAGE - Shared tooling for both production and development
# =============================================================================
FROM ubuntu:24.04 AS base

# Prevent interactive prompts during package installation
ENV DEBIAN_FRONTEND=noninteractive

# Install curl and ca-certificates needed for repo setup
RUN apt-get update && apt-get install -y \
    ca-certificates \
    curl \
    gnupg \
    && rm -rf /var/lib/apt/lists/*

# Set up package repositories and install all system dependencies
RUN curl -fsSL https://cli.github.com/packages/githubcli-archive-keyring.gpg | dd of=/usr/share/keyrings/githubcli-archive-keyring.gpg \
    && chmod go+r /usr/share/keyrings/githubcli-archive-keyring.gpg \
    && echo "deb [arch=$(dpkg --print-architecture) signed-by=/usr/share/keyrings/githubcli-archive-keyring.gpg] https://cli.github.com/packages stable main" | tee /etc/apt/sources.list.d/github-cli.list > /dev/null \
    && curl -fsSL https://deb.nodesource.com/setup_22.x | bash - \
    && apt-get update && apt-get install -y \
    gcc \
    gh \
    git \
    git-lfs \
    gosu \
    jq \
    libc6-dev \
    nodejs \
    shellcheck \
    && rm -rf /var/lib/apt/lists/* \
    && git lfs install

# Install Go
ARG GO_VERSION=1.25.6
ARG TARGETARCH
RUN curl -fsSL "https://go.dev/dl/go${GO_VERSION}.linux-${TARGETARCH}.tar.gz" | tar -C /usr/local -xzf -
ENV PATH="/usr/local/go/bin:${PATH}"
ENV GOPATH="/root/go"
ENV PATH="${GOPATH}/bin:${PATH}"

# Install Mage build tool (using actualyze-ai fork for security patches)
ARG MAGE_VERSION=1.16.1
RUN MAGE_ARCH=$([ "${TARGETARCH}" = "arm64" ] && echo "arm64" || echo "amd64") && \
    curl -fsSL "https://github.com/actualyze-ai/mage/releases/download/v${MAGE_VERSION}/mage_${MAGE_VERSION}_linux-${MAGE_ARCH}.tar.gz" | tar -xzf - -C /tmp && \
    mv /tmp/mage /usr/local/bin/mage && \
    chmod +x /usr/local/bin/mage

# Create toolchain cache directory for Go version synchronization
RUN mkdir -p /root/.kdo/toolchains

# Pre-install required MCP servers globally
RUN npm install -g \
    @modelcontextprotocol/server-github \
    @modelcontextprotocol/server-memory \
    @upstash/context7-mcp \
    && npm cache clean --force

# Create workspace directory
RUN mkdir -p /workspace

# Set working directory
WORKDIR /workspace

# =============================================================================
# DEVELOPMENT TARGET
# =============================================================================
FROM base AS development

LABEL org.opencontainers.image.source="https://github.com/kodeops-ai/kdo"
LABEL org.opencontainers.image.description="KodeOps Development Environment"

ENV DOCKER_CONTAINER=1

# Install additional development tools
RUN apt-get update && apt-get install -y \
    vim \
    less \
    && rm -rf /var/lib/apt/lists/*

# Install OpenCode CLI via npm for development
RUN npm install -g opencode-ai \
    && npm cache clean --force

# Install golangci-lint for development
RUN curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/master/install.sh | sh -s -- -b /usr/local/bin v1.62.2

# Copy entrypoint script
COPY --chmod=755 docker/entrypoint.sh /entrypoint.sh

# Create directories for volume mounts
RUN mkdir -p /app /root/.ssh /root/.opencode

# Entrypoint handles user setup and runs opencode as the container user
ENTRYPOINT ["/entrypoint.sh"]

# =============================================================================
# PRODUCTION TARGET (default)
# =============================================================================
FROM base AS production

LABEL org.opencontainers.image.source="https://github.com/kodeops-ai/kdo"
LABEL org.opencontainers.image.description="KodeOps AI-Powered SDLC Automation"
LABEL org.opencontainers.image.licenses="Apache-2.0"

# Install uv (Python package manager) for Python-based MCP servers
RUN curl -LsSf https://astral.sh/uv/install.sh | sh
ENV PATH="/root/.local/bin:${PATH}"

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

# Copy compiled binary and entrypoint script
COPY --chmod=755 bin/kdo /usr/local/bin/kdo
COPY --chmod=755 docker/entrypoint.sh /entrypoint.sh

# Entrypoint handles user setup and runs opencode as the container user
ENTRYPOINT ["/entrypoint.sh"]
