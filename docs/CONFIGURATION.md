# Configuration

KodeOps CLI follows 12-factor app principles and loads all configuration from environment variables. This document describes all available configuration options.

## 12-Factor App Compliance

KodeOps strictly follows [12-Factor App](https://12factor.net/) principles for configuration:

1. **Factor III: Store config in the environment** - All configuration comes from environment variables
2. **Sensible defaults** - All optional configuration has documented default values
3. **Fail-fast validation** - Invalid configuration is detected at startup with clear error messages
4. **No hardcoded values** - Configuration values are never hardcoded in source code

## Environment Variable Naming Convention

KodeOps uses a **hybrid naming convention** for environment variables:

1. **External service credentials** use their standard names (e.g., `OPENROUTER_API_KEY`, `GITHUB_TOKEN`) - this ensures compatibility with other tools and follows user expectations.

2. **KDO-specific settings** use the `KDO_` prefix (e.g., `KDO_IMAGE_TAG`, `KDO_DEFAULT_MODE`) - this provides clear namespace separation for internal configuration.

3. **Build/release variables** use context-specific names (e.g., `TAG` for Docker image tags).

## Required Environment Variables

### AI Provider Configuration

| Variable | Description | Required |
|----------|-------------|----------|
| `OPENROUTER_API_KEY` | OpenRouter API key for LLM access | **Yes** |

**Getting an OpenRouter API Key:**
1. Visit [OpenRouter](https://openrouter.ai/keys)
2. Create an account or sign in
3. Generate a new API key
4. Set it as an environment variable:
   ```bash
   export OPENROUTER_API_KEY=sk-or-v1-xxxxx
   ```

## Optional Environment Variables

### AI Model Selection

| Variable | Description | Default |
|----------|-------------|---------|
| `OPENROUTER_MODEL` | Model to use via OpenRouter | `anthropic/claude-sonnet-4` |

### GitHub Integration

| Variable | Description | Default |
|----------|-------------|---------|
| `GITHUB_TOKEN` | GitHub personal access token for API access | (none) |

**Required GitHub Token Scopes:**
- `repo` - Full control of private repositories
- `read:org` - Read organization membership (for org repos)

### Web Search

| Variable | Description | Default |
|----------|-------------|---------|
| `TAVILY_API_KEY` | Tavily API key for web search capabilities | (none) |

### Docker Configuration

| Variable | Description | Default |
|----------|-------------|---------|
| `DOCKER_HOST` | Docker daemon address | (system default) |

### KDO Internal Settings

These variables use the `KDO_` prefix for namespace separation:

| Variable | Description | Default |
|----------|-------------|---------|
| `KDO_DEFAULT_MODE` | Default start mode (`dev` or `prod`) | `prod` |
| `KDO_IMAGE` | Container image to use | `ghcr.io/actualyze-ai/kdo` |
| `KDO_IMAGE_TAG` | Container image tag to use | `latest` |
| `KDO_CONTAINER_NAME` | Default container name | `kdo` |
| `KDO_STOP_TIMEOUT` | Timeout in seconds for stopping containers | `10` |
| `KDO_WORKDIR` | Default workspace directory | (current directory) |
| `KDO_VERBOSE` | Enable verbose output (`true` or `false`) | `false` |
| `KDO_QUIET` | Suppress non-essential output (`true` or `false`) | `false` |
| `KDO_NO_COLOR` | Disable colored output (`true` or `false`) | `false` |

### Testing and Development

| Variable | Description | Default |
|----------|-------------|---------|
| `KDO_INTEGRATION` | Enable integration tests (`1` to enable) | (none) |
| `KDO_GO_VERSION` | Override Go version detection (e.g., `1.24.12` or `base` to skip sync) | (auto-detected) |
| `KDO_GO_SKIP_SETUP` | Skip development setup on container start (`1` to skip) | (none) |

### Container User Configuration

| Variable | Description | Default |
|----------|-------------|---------|
| `KDO_USER` | Username for container user (display purposes) | (auto-detected) |
| `KDO_UID` | User ID to run container processes as | (auto-detected) |
| `KDO_GID` | Group ID to run container processes as | (auto-detected) |

### Build System Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `TAG` | Docker image tag override (build system) | `latest` |

## Configuration Precedence

Configuration values are resolved in the following order (later sources override earlier ones):

1. **Default values** - Built-in sensible defaults
2. **Config file** - `~/.kdo/config.yaml`
3. **Environment variables** - System environment
4. **Command-line flags** - Explicit flag values

## Configuration File

KodeOps supports an optional YAML configuration file at `~/.kdo/config.yaml`:

```yaml
# Container settings
default-mode: prod
image: ghcr.io/actualyze-ai/kdo
image-tag: latest
container-name: kdo
stop-timeout: 10

# Output settings
verbose: false
quiet: false
no-color: false

# Credentials (prefer environment variables for security)
# api-key: sk-or-v1-xxxxx  # NOT RECOMMENDED - use OPENROUTER_API_KEY env var
# github-token: ghp_xxxxx  # NOT RECOMMENDED - use GITHUB_TOKEN env var
```

**Security Note:** Never store credentials in the config file. Always use environment variables for sensitive values.

## Configuration Validation

KodeOps validates configuration at startup and fails fast with clear error messages:

```bash
# Invalid mode
$ KDO_DEFAULT_MODE=invalid kdo start
Error: Config validation error: invalid default-mode: must be 'prod' or 'dev', got 'invalid'

# Missing required API key
$ kdo start
Error: OPENROUTER_API_KEY is required but not set
```

## Container User Configuration

By default, KodeOps runs container processes as your host user (auto-detected UID/GID). This ensures files created in the workspace are owned by you, not root.

### Command-Line Flags

```bash
# Default: auto-detect current user
kdo start

# Override with specific UID/GID
kdo start --uid 1000 --gid 1000

# Specify username (for display purposes)
kdo start --user myuser --uid 1000 --gid 1000
```

### Security

Running as root (UID 0) is **not allowed** for security reasons. KodeOps will reject:
- `--uid 0` flag
- `--gid 0` flag
- Running `kdo` as the root user

This follows the principle of least privilege and prevents accidental file permission issues.

## Testing Pre-Release Containers

To test a pre-release Docker container before it becomes the default:

```bash
# Option 1: Environment variable
export KDO_IMAGE_TAG=v0.1.0-alpha.3
kdo start

# Option 2: Command-line flag
kdo start --image-tag v0.1.0-alpha.3

# Option 3: Configuration file
kdo config set image-tag v0.1.0-alpha.3
kdo start
```

To revert to the latest stable release:
```bash
# Remove config override
kdo config set image-tag latest

# Or unset environment variable
unset KDO_IMAGE_TAG
```

## Local Development with .env Files

For local development, you can create a `.env` file in your project root. KodeOps will automatically load environment variables from this file when using `kdo start`.

Example `.env` file:

```bash
# AI Provider (Required)
OPENROUTER_API_KEY=sk-or-v1-xxxxx

# Optional: Model selection (defaults to claude-sonnet-4)
OPENROUTER_MODEL=anthropic/claude-sonnet-4

# GitHub Integration (Recommended)
GITHUB_TOKEN=ghp_xxxxx

# Web Search (Optional)
TAVILY_API_KEY=tvly-xxxxx
```

**Important**: Never commit `.env` files to version control. Add `.env` to your `.gitignore` file.

## Security Considerations

- **Never hardcode API keys** in configuration files or code
- **Always use environment variables** for secrets and credentials
- **Use secure methods** to inject environment variables in production (e.g., Kubernetes secrets, AWS Parameter Store)
- **Rotate credentials regularly** and update environment variables accordingly
- **Credentials are never baked into container images** - they are injected at runtime

## Troubleshooting

### Configuration Not Loading

1. Check that environment variables are set correctly:
   ```bash
   env | grep -E "(OPENROUTER|GITHUB|TAVILY|KDO_)"
   ```

2. Verify `.env` file location and syntax

3. Ensure the `.env` file is in the directory where you run `kdo start`

4. Check configuration source:
   ```bash
   kdo config list
   ```

### OpenRouter API Key Issues

If you're having LLM access issues:

1. Verify your API key is valid at [OpenRouter Dashboard](https://openrouter.ai/keys)
2. Check that the key has sufficient credits
3. Ensure the key is correctly set: `echo $OPENROUTER_API_KEY`
4. Try a different model if the default is unavailable

### GitHub Token Issues

If you're having GitHub authentication issues:

1. Verify your token has the required scopes (`repo`, `read:org`)
2. Check that the token hasn't expired
3. Ensure the token is correctly set: `echo $GITHUB_TOKEN`
4. For GitHub Enterprise, additional configuration may be needed

### Configuration Validation Errors

If you see validation errors at startup:

1. Check the error message for the specific configuration key
2. Verify the value is valid (e.g., `default-mode` must be `prod` or `dev`)
3. Check for typos in environment variable names
4. Use `kdo config list` to see current configuration values and sources

## Model Selection

KodeOps uses OpenRouter as a gateway to 200+ AI models. You can select any supported model:

```bash
# Use Claude Sonnet (default)
export OPENROUTER_MODEL=anthropic/claude-sonnet-4

# Use GPT-4o
export OPENROUTER_MODEL=openai/gpt-4o

# Use Claude Opus
export OPENROUTER_MODEL=anthropic/claude-opus-4

# Use Gemini
export OPENROUTER_MODEL=google/gemini-2.0-flash-001
```

See [OpenRouter Models](https://openrouter.ai/models) for the full list of available models.

## Exit Codes

KodeOps uses standard exit codes to indicate command outcomes, enabling proper integration with scripts and CI/CD pipelines:

| Exit Code | Meaning | Examples |
|-----------|---------|----------|
| 0 | Success | Command completed successfully |
| 1 | System error | Docker not running, API failure, I/O error, image not found |
| 2 | User error | Invalid arguments, unknown command, missing required flags |

### Exit Code Examples

```bash
# Success (exit code 0)
$ kdo status
Container: kdo (running)
$ echo $?
0

# User error (exit code 2)
$ kdo --invalid-flag
Error: unknown flag: --invalid-flag
$ echo $?
2

$ kdo unknown-command
Error: unknown command "unknown-command"
$ echo $?
2

# System error (exit code 1)
$ kdo start  # Docker not running
Error: Docker is not running. Please start Docker and try again.
$ echo $?
1

$ kdo start  # Image not found
Error: Image not found. Run 'kdo install' to pull the image.
$ echo $?
1
```

### Scripting with Exit Codes

```bash
#!/bin/bash

# Check if container is running
if kdo status --quiet; then
    echo "Container is running"
else
    exit_code=$?
    if [ $exit_code -eq 2 ]; then
        echo "Usage error - check command syntax"
    else
        echo "System error - check Docker status"
    fi
fi

# Start container with error handling
if ! kdo start; then
    echo "Failed to start container"
    exit 1
fi
```

## Complete Environment Variable Reference

### Required Variables

| Variable | Description |
|----------|-------------|
| `OPENROUTER_API_KEY` | OpenRouter API key for LLM access |

### Optional Variables with Defaults

| Variable | Default | Description |
|----------|---------|-------------|
| `OPENROUTER_MODEL` | `anthropic/claude-sonnet-4` | AI model to use |
| `KDO_DEFAULT_MODE` | `prod` | Default container mode |
| `KDO_IMAGE` | `ghcr.io/actualyze-ai/kdo` | Container image |
| `KDO_IMAGE_TAG` | `latest` | Container image tag |
| `KDO_CONTAINER_NAME` | `kdo` | Default container name |
| `KDO_STOP_TIMEOUT` | `10` | Stop timeout in seconds |
| `KDO_VERBOSE` | `false` | Enable verbose output |
| `KDO_QUIET` | `false` | Suppress output |
| `KDO_NO_COLOR` | `false` | Disable colors |

### Optional Variables without Defaults

| Variable | Description |
|----------|-------------|
| `GITHUB_TOKEN` | GitHub API access token |
| `TAVILY_API_KEY` | Tavily web search API key |
| `DOCKER_HOST` | Docker daemon address |
| `KDO_WORKDIR` | Default workspace directory |
| `KDO_USER` | Container username |
| `KDO_UID` | Container user ID |
| `KDO_GID` | Container group ID |
| `KDO_INTEGRATION` | Enable integration tests |
| `KDO_GO_VERSION` | Override Go version |
| `KDO_GO_SKIP_SETUP` | Skip container setup |
