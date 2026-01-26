# Quick Start

Get KodeOps running in 5 minutes.

## Prerequisites

- **Docker** 20.10+ ([install](https://docs.docker.com/get-docker/))
- **OpenRouter API Key** ([get one](https://openrouter.ai/keys))

## Installation

### macOS (Homebrew)

```bash
brew tap actualyze-ai/tap
brew install kdo
kdo install
```

### Linux/macOS (Manual)

```bash
# Download for your platform
curl -LO https://github.com/actualyze-ai/kdo/releases/latest/download/kdo_$(uname -s | tr '[:upper:]' '[:lower:]')_$(uname -m).tar.gz

# Extract and install
tar -xzf kdo_*.tar.gz
sudo mv kdo /usr/local/bin/

# Install container
kdo install
```

### Windows (PowerShell)

```powershell
Invoke-WebRequest -Uri "https://github.com/actualyze-ai/kdo/releases/latest/download/kdo_windows_amd64.zip" -OutFile "kdo.zip"
Expand-Archive kdo.zip
Move-Item kdo\kdo.exe C:\Windows\System32\
kdo install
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
| `kdo status` | Check container status |
| `kdo logs -f` | View logs |
| `kdo stop` | Stop container |
| `kdo --help` | Show all commands |

## Optional Setup

```bash
# GitHub integration
export GITHUB_TOKEN="ghp_xxxxx"

# Web search
export TAVILY_API_KEY="tvly-xxxxx"

# Choose model (default: claude-sonnet-4)
export OPENROUTER_MODEL="anthropic/claude-sonnet-4"
```

## Troubleshooting

**API key not working?**
```bash
echo $OPENROUTER_API_KEY  # Verify it's set
```

**Docker not running?**
```bash
docker info  # Check Docker daemon
```

**Container won't start?**
```bash
kdo clean    # Remove old containers
kdo install  # Reinstall
```

## Next Steps

- [User Guide](./USERGUIDE.md) - Complete usage documentation
- [Configuration](./CONFIGURATION.md) - Environment variables and settings
- [Examples](./examples/basic-usage.md) - Real-world usage patterns

## Getting Help

- [GitHub Issues](https://github.com/actualyze-ai/kdo/issues)
- [Discord Community](https://discord.gg/kodeops)
- Email: davidlapsleyio@gmail.com
