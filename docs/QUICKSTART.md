# Quick Start

Get KodeOps running in 5 minutes.

## Prerequisites

- **OpenCode** installed from https://github.com/sst/opencode
- **OpenRouter API Key** ([get one](https://openrouter.ai/keys))

## Step 1: Install OpenCode

Follow the installation instructions at https://github.com/sst/opencode

## Step 2: Install kdo

### macOS (Homebrew)

```bash
brew tap actualyze-ai/tap
brew install kdo
```

### Linux/macOS (Manual)

```bash
# Download for your platform
curl -LO https://github.com/actualyze-ai/kdo/releases/latest/download/kdo_$(uname -s | tr '[:upper:]' '[:lower:]')_$(uname -m).tar.gz

# Extract and install
tar -xzf kdo_*.tar.gz
sudo mv kdo /usr/local/bin/
```

### Windows (PowerShell)

```powershell
Invoke-WebRequest -Uri "https://github.com/actualyze-ai/kdo/releases/latest/download/kdo_windows_amd64.zip" -OutFile "kdo.zip"
Expand-Archive kdo.zip
Move-Item kdo\kdo.exe C:\Windows\System32\
```

## First Run

```bash
# Set API key
export OPENROUTER_API_KEY="sk-or-v1-xxxxx"

# Start KodeOps
kdo start

# Inside the TUI, try a command
/sdlc/prfaq "Build a task management app"
```

## Common Commands

| Command | Purpose |
|---------|---------|
| `kdo start` | Start interactive session |
| `kdo status` | Check installation status |
| `kdo doctor` | Diagnose configuration issues |
| `kdo version` | Show version information |
| `kdo --help` | Show all commands |

## Optional Setup

```bash
# GitHub integration
export GITHUB_TOKEN="ghp_xxxxx"

# Web search (recommended: EXA)
export EXA_API_KEY="exa-xxxxx"

# Legacy TAVILY support (optional)
export KDO_ENABLE_TAVILY="true"
export TAVILY_API_KEY="tvly-xxxxx"

# Choose model (default: claude-sonnet-4)
export OPENROUTER_MODEL="anthropic/claude-sonnet-4"
```

## Troubleshooting

**API key not working?**
```bash
echo $OPENROUTER_API_KEY  # Verify it's set
kdo doctor               # Check all configuration
```

**OpenCode not installed?**
```bash
# Install OpenCode from https://github.com/sst/opencode
kdo status               # Check installation status
```

**Configuration issues?**
```bash
kdo status               # Check installation status
kdo doctor               # Diagnose issues
```

## Next Steps

- [User Guide](./USERGUIDE.md) - Complete usage documentation
- [Configuration](./CONFIGURATION.md) - Environment variables and settings
- [Examples](./examples/BASIC-USAGE.md) - Real-world usage patterns

## Getting Help

- [GitHub Issues](https://github.com/actualyze-ai/kdo/issues)
- [Discord Community](https://discord.gg/kodeops)
- Email: davidlapsleyio@gmail.com
