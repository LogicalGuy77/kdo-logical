# Configuration

KodeOps CLI follows 12-factor app principles and loads all configuration from environment variables. This document describes all available configuration options.

## Environment Variable Naming Convention

KodeOps uses a **hybrid naming convention** for environment variables:

1. **External service credentials** use their standard names (e.g., `OPENROUTER_API_KEY`, `GITHUB_TOKEN`) - this ensures compatibility with other tools and follows user expectations.

2. **KDO-specific settings** use the `KDO_` prefix (e.g., `KDO_INTEGRATION`, `KDO_SESSION_ID`) - this provides clear namespace separation for internal configuration.

3. **Build/release variables** use context-specific names (e.g., `TAG` for Docker image tags).

## Environment Variables

### AI Provider Configuration (Required)

| Variable | Description | Default | Required |
|----------|-------------|---------|----------|
| `OPENROUTER_API_KEY` | OpenRouter API key for LLM access | - | **Yes** |
| `OPENROUTER_MODEL` | Model to use via OpenRouter | `anthropic/claude-sonnet-4` | No |

**Getting an OpenRouter API Key:**
1. Visit [OpenRouter](https://openrouter.ai/keys)
2. Create an account or sign in
3. Generate a new API key
4. Set it as an environment variable

### GitHub Integration (Recommended)

| Variable | Description | Default | Required |
|----------|-------------|---------|----------|
| `GITHUB_TOKEN` | GitHub personal access token for API access | - | Recommended |

**Required GitHub Token Scopes:**
- `repo` - Full control of private repositories
- `read:org` - Read organization membership (for org repos)

### Web Search (Optional)

| Variable | Description | Default | Required |
|----------|-------------|---------|----------|
| `TAVILY_API_KEY` | Tavily API key for web search capabilities | - | No |

### Container Configuration

| Variable | Description | Default | Required |
|----------|-------------|---------|----------|
| `TAG` | Docker image tag override (build system) | `latest` | No |

### KDO Internal Settings

These variables use the `KDO_` prefix for namespace separation:

| Variable | Description | Default | Required |
|----------|-------------|---------|----------|
| `KDO_IMAGE_TAG` | Container image tag to use | `latest` | No |
| `KDO_DEFAULT_MODE` | Default start mode (`dev` or `prod`) | `prod` | No |
| `KDO_INTEGRATION` | Enable integration tests (`1` to enable) | - | No |
| `KDO_SESSION_ID` | Session ID for memory persistence | auto-generated | No |
| `KDO_VERBOSE` | Enable verbose output (`true` or `false`) | `false` | No |
| `KDO_QUIET` | Suppress non-essential output (`true` or `false`) | `false` | No |
| `KDO_NO_COLOR` | Disable colored output (`true` or `false`) | `false` | No |
| `KDO_GO_VERSION` | Override Go version detection (e.g., `1.24.12` or `base` to skip sync) | auto-detected | No |
| `KDO_GO_SKIP_SETUP` | Skip development setup (mage/make) on container start (`1` to skip) | - | No |
| `KDO_USER` | Username for container user (display purposes) | auto-detected | No |
| `KDO_UID` | User ID to run container processes as | auto-detected | No |
| `KDO_GID` | Group ID to run container processes as | auto-detected | No |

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

## Configuration Precedence

Environment variables are loaded in the following order (later sources override earlier ones):

1. System environment variables
2. `.env` file in current directory
3. Command-line flags (where applicable)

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
   env | grep -E "(OPENROUTER|GITHUB|TAVILY)"
   ```

2. Verify `.env` file location and syntax

3. Ensure the `.env` file is in the directory where you run `kdo start`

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
