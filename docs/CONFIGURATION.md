# Configuration

KodeOps CLI follows 12-factor app principles and loads all configuration from environment variables. This document describes all available configuration options.

## 12-Factor App Compliance

KodeOps strictly follows [12-Factor App](https://12factor.net/) principles for configuration:

1. **Factor III: Store config in the environment** - All configuration comes from environment variables
2. **Sensible defaults** - All optional configuration has documented default values
3. **Fail-fast validation** - Invalid configuration is detected at startup with clear error messages
4. **No hardcoded values** - Configuration values are never hardcoded in source code

## Configuration Directories

KodeOps uses two configuration directories:

### Global Configuration (~/.kdo/)

The global configuration directory contains:
- `agent/` - Default AI agent definitions
- `command/` - Default slash commands
- `skill/` - Default skill modules
- `templates/` - Document templates
- `opencode.json` - Base OpenCode configuration

Created automatically on first run of `kdo start`. Default agents, commands, and skills are deployed automatically.

### OpenCode Installation (~/.opencode/)

OpenCode is installed separately from kdo. The OpenCode binary is located at:
- `~/.opencode/bin/opencode` (Unix)
- `%APPDATA%\opencode\bin\opencode.exe` (Windows)

Install OpenCode from: https://github.com/sst/opencode

### Workspace Configuration (.kdo/)

Optional per-project configuration in your workspace root:
- Custom agents, commands, skills for the project
- Project-specific OpenCode settings

OpenCode automatically merges workspace config with global config.

## Environment Variable Naming Convention

KodeOps uses a **hybrid naming convention** for environment variables:

1. **External service credentials** use their standard names (e.g., `OPENROUTER_API_KEY`, `GITHUB_TOKEN`)
2. **KDO-specific settings** use the `KDO_` prefix (e.g., `KDO_VERBOSE`, `KDO_SESSION_ID`)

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
| `EXA_API_KEY` | EXA API key for AI-native web search capabilities (recommended) | (none) |
| `TAVILY_API_KEY` | Tavily API key for web search (legacy, requires KDO_ENABLE_TAVILY=true) | (none) |
| `KDO_ENABLE_TAVILY` | Enable legacy TAVILY MCP server (not recommended for new projects) | `false` |

### KDO Internal Settings

| Variable | Description | Default |
|----------|-------------|---------|
| `KDO_SESSION_ID` | Session ID for memory persistence | (auto-generated) |
| `KDO_VERBOSE` | Enable verbose output (`true` or `false`) | `false` |
| `KDO_QUIET` | Suppress non-essential output (`true` or `false`) | `false` |
| `KDO_NO_COLOR` | Disable colored output (`true` or `false`) | `false` |

### Testing and Development

| Variable | Description | Default |
|----------|-------------|---------|
| `KDO_INTEGRATION` | Enable integration tests (`1` to enable) | (none) |

## Configuration Precedence

Configuration values are resolved in the following order (later sources override earlier ones):

1. **Default values** - Built-in sensible defaults
2. **Environment variables** - System environment
3. **Workspace .env file** - Project-specific environment
4. **Command-line flags** - Explicit flag values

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
EXA_API_KEY=exa-xxxxx
```

**Important**: Never commit `.env` files to version control. Add `.env` to your `.gitignore` file.

## MCP Server Configuration

KodeOps automatically configures MCP servers based on available environment variables:

| MCP Server | Required Environment Variable |
|------------|------------------------------|
| GitHub | `GITHUB_TOKEN` |
| Memory | (always enabled) |
| Context7 | (always enabled) |
| EXA | `EXA_API_KEY` |
| AWS Docs | (always enabled) |

Servers are only enabled when their required credentials are available.

## Security Considerations

- **Never hardcode API keys** in configuration files or code
- **Always use environment variables** for secrets and credentials
- **Use secure methods** to inject environment variables in production
- **Rotate credentials regularly** and update environment variables accordingly

## Troubleshooting

### Configuration Not Loading

1. Check that environment variables are set correctly:
   ```bash
   env | grep -E "(OPENROUTER|GITHUB|EXA|KDO_)"
   ```

2. Verify `.env` file location and syntax

3. Run diagnostics:
   ```bash
   kdo doctor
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

KodeOps uses standard exit codes to indicate command outcomes:

| Exit Code | Meaning | Examples |
|-----------|---------|----------|
| 0 | Success | Command completed successfully |
| 1 | System error | API failure, I/O error, binary not found |
| 2 | User error | Invalid arguments, unknown command, missing required flags |

## Complete Environment Variable Reference

### Required Variables

| Variable | Description |
|----------|-------------|
| `OPENROUTER_API_KEY` | OpenRouter API key for LLM access |

### Optional Variables with Defaults

| Variable | Default | Description |
|----------|---------|-------------|
| `OPENROUTER_MODEL` | `anthropic/claude-sonnet-4` | AI model to use |
| `KDO_VERBOSE` | `false` | Enable verbose output |
| `KDO_QUIET` | `false` | Suppress output |
| `KDO_NO_COLOR` | `false` | Disable colors |

### Optional Variables without Defaults

| Variable | Description |
|----------|-------------|
| `GITHUB_TOKEN` | GitHub API access token |
| `EXA_API_KEY` | EXA AI-native search API key |
| `KDO_SESSION_ID` | Session ID for memory persistence |
| `KDO_INTEGRATION` | Enable integration tests |
