# Basic Usage Examples

This document provides practical examples of using KodeOps CLI for common development workflows.

## Getting Started

### Installation and Setup

KodeOps requires only Docker as a prerequisite. The installation is a two-step process:

1. **Download the `kdo` binary** for your platform
2. **Run `kdo install`** to download the Docker container (~2GB) containing OpenCode and all MCP servers

#### macOS (Homebrew - Recommended)

```bash
# Add the KodeOps tap and install
brew tap actualyze-ai/tap
brew install kdo

# Install the Docker container
kdo install

# Verify installation
kdo version
kdo status
```

#### Manual Installation

```bash
# Example for macOS (Apple Silicon):
curl -LO https://github.com/actualyze-ai/kdo/releases/latest/download/kdo_darwin_arm64.tar.gz
tar xzf kdo_darwin_arm64.tar.gz
sudo mv kdo /usr/local/bin/

# Install the Docker container
kdo install

# Verify installation
kdo version
kdo status
```

### Upgrading

**Homebrew:**
```bash
brew upgrade kdo
kdo install --force
```

**Manual:**
```bash
# 1. Download the latest binary (same steps as installation)
curl -LO https://github.com/actualyze-ai/kdo/releases/latest/download/kdo_darwin_arm64.tar.gz
tar xzf kdo_darwin_arm64.tar.gz
sudo mv kdo /usr/local/bin/

# 2. Pull the latest container image
kdo install --force

# Upgrade to a specific version
kdo install --version v1.2.3 --force
```

### Environment Setup

```bash
# Set up environment variables (required)
export OPENROUTER_API_KEY="sk-or-v1-xxxxx"

# Optional: GitHub integration
export GITHUB_TOKEN="ghp_xxxxx"

# Optional: Web search capabilities  
export TAVILY_API_KEY="tvly-xxxxx"

# Optional: Model selection
export OPENROUTER_MODEL="anthropic/claude-sonnet-4"
```

### Basic Configuration

```bash
# Create .env file for local development
cat > .env << EOF
OPENROUTER_API_KEY=sk-or-v1-xxxxx
GITHUB_TOKEN=ghp_your_token_here
TAVILY_API_KEY=tvly-xxxxx
EOF

# Start KodeOps
kdo start
```

## SDLC Automation Examples

### Generate PRFAQ from Idea

```bash
# Generate a PRFAQ document from a simple idea
kdo sdlc generate-prfaq "We need user authentication for better security"

# Generate with specific output file
kdo sdlc generate-prfaq "API rate limiting" --output api-rate-limiting-prfaq.md

# Generate with custom model
kdo sdlc generate-prfaq "Mobile app support" --model gpt-4 --temperature 0.5
```

### Create Requirements Documents

```bash
# Generate MRD from PRFAQ
kdo sdlc create-mrd --from-prfaq auth-prfaq.md --output auth-mrd.md

# Generate PRD from MRD
kdo sdlc create-prd --from-mrd auth-mrd.md --output auth-prd.md

# Generate both MRD and PRD in one command
kdo sdlc generate-requirements "User authentication system" --output-dir ./requirements/
```

### Work Breakdown and Backlog Management

```bash
# Break down requirements into tasks
kdo sdlc breakdown-work --from-prd auth-prd.md --output auth-breakdown.md

# Populate GitHub backlog from breakdown
kdo sdlc populate-backlog --from-breakdown auth-breakdown.md --repo owner/repo

# Update existing backlog
kdo sdlc update-backlog --repo owner/repo --project "User Authentication"
```

## Development Workflow Examples

### Branch and Issue Management

```bash
# Create branch from issue
kdo workflow create-branch --issue 123 --repo owner/repo

# Create branch with custom name
kdo workflow create-branch --name feature/user-auth --base main --repo owner/repo

# Link branch to multiple issues
kdo workflow create-branch --issues 123,124,125 --repo owner/repo
```

### Pull Request Management

```bash
# Create pull request from current branch
kdo workflow create-pr --title "Add user authentication" --repo owner/repo

# Create PR with template
kdo workflow create-pr --template feature --repo owner/repo

# Create draft PR
kdo workflow create-pr --draft --title "WIP: User auth" --repo owner/repo
```

### Code Review Coordination

```bash
# Request review from team members
kdo workflow request-review --pr 456 --reviewers alice,bob --repo owner/repo

# Auto-assign reviewers based on code changes
kdo workflow auto-assign-reviewers --pr 456 --repo owner/repo

# Coordinate review process
kdo workflow coordinate-review --pr 456 --repo owner/repo
```

### Release Management

```bash
# Prepare release
kdo workflow prepare-release --version v1.2.0 --repo owner/repo

# Create release from tag
kdo workflow create-release --tag v1.2.0 --repo owner/repo

# Deploy release
kdo workflow deploy-release --version v1.2.0 --environment staging --repo owner/repo
```

## Business Intelligence Examples

### Weekly Business Reviews (WBR)

```bash
# Generate WBR for current week
kdo intelligence generate-wbr --team backend --repo owner/repo

# Generate WBR for specific date range
kdo intelligence generate-wbr --start 2024-01-01 --end 2024-01-07 --team frontend

# Generate WBR with custom template
kdo intelligence generate-wbr --template executive --output wbr-2024-01.md
```

### Monthly Business Reviews (MBR)

```bash
# Generate MBR for current month
kdo intelligence generate-mbr --team platform --repo owner/repo

# Generate MBR with metrics
kdo intelligence generate-mbr --include-metrics --team backend --output mbr-january.md

# Generate MBR for multiple teams
kdo intelligence generate-mbr --teams backend,frontend,platform --output mbr-combined.md
```

### Real-time Dashboards

```bash
# Create velocity dashboard
kdo intelligence create-dashboard --type velocity --team backend --repo owner/repo

# Create burndown dashboard
kdo intelligence create-dashboard --type burndown --project "User Auth" --repo owner/repo

# Create team productivity dashboard
kdo intelligence create-dashboard --type productivity --team frontend --period 30d
```

### Analytics and Insights

```bash
# Analyze team velocity
kdo intelligence analyze-velocity --team backend --period 90d --repo owner/repo

# Analyze code quality trends
kdo intelligence analyze-quality --repo owner/repo --since 2024-01-01

# Generate predictive insights
kdo intelligence predict-delivery --project "User Auth" --confidence 0.8 --repo owner/repo
```

## Advanced Usage Patterns

### Chaining Commands

```bash
# Complete SDLC automation pipeline
kdo sdlc generate-prfaq "API versioning support" --output api-versioning-prfaq.md && \
kdo sdlc create-mrd --from-prfaq api-versioning-prfaq.md --output api-versioning-mrd.md && \
kdo sdlc create-prd --from-mrd api-versioning-mrd.md --output api-versioning-prd.md && \
kdo sdlc breakdown-work --from-prd api-versioning-prd.md --output api-versioning-breakdown.md && \
kdo sdlc populate-backlog --from-breakdown api-versioning-breakdown.md --repo owner/repo
```

### Using with CI/CD

```yaml
# GitHub Actions example
name: KodeOps Automation
on:
  issues:
    types: [opened, labeled]

jobs:
  automate-sdlc:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - name: Setup KodeOps
        run: |
          go install github.com/actualyze-ai/kdo/cmd/kdo@latest
          echo "GITHUB_TOKEN=${{ secrets.GITHUB_TOKEN }}" >> $GITHUB_ENV
          echo "OPENAI_API_KEY=${{ secrets.OPENAI_API_KEY }}" >> $GITHUB_ENV

      - name: Generate Requirements
        if: contains(github.event.issue.labels.*.name, 'needs-requirements')
        run: |
          kdo sdlc generate-requirements "${{ github.event.issue.title }}" \
            --issue ${{ github.event.issue.number }} \
            --repo ${{ github.repository }}

      - name: Create Development Branch
        if: contains(github.event.issue.labels.*.name, 'ready-for-development')
        run: |
          kdo workflow create-branch \
            --issue ${{ github.event.issue.number }} \
            --repo ${{ github.repository }}
```

### Scripting with KodeOps

```bash
#!/bin/bash
# weekly-automation.sh - Weekly development automation script

set -e

REPO="owner/repo"
TEAM="backend"
DATE=$(date +%Y-%m-%d)

echo "Starting weekly automation for $TEAM team..."

# Generate weekly business review
echo "Generating WBR..."
kdo intelligence generate-wbr \
  --team $TEAM \
  --repo $REPO \
  --output "reports/wbr-$DATE.md"

# Update project dashboards
echo "Updating dashboards..."
kdo intelligence update-dashboard \
  --type velocity \
  --team $TEAM \
  --repo $REPO

# Analyze team performance
echo "Analyzing team performance..."
kdo intelligence analyze-velocity \
  --team $TEAM \
  --period 7d \
  --repo $REPO \
  --output "analytics/velocity-$DATE.json"

# Check for stale PRs and issues
echo "Checking for stale items..."
kdo workflow check-stale \
  --repo $REPO \
  --days 7 \
  --notify-slack

echo "Weekly automation completed!"
```

### Configuration Management

```bash
# Environment-specific configurations
# Development
export KDO_AI_PROVIDER=openai
export KDO_AI_MODEL=gpt-3.5-turbo
export KDO_LOG_LEVEL=debug
export KDO_DEBUG=true

# Production
export KDO_AI_PROVIDER=anthropic
export KDO_AI_MODEL=claude-3-sonnet
export KDO_LOG_LEVEL=info
export KDO_DEBUG=false
export KDO_RATE_LIMIT_RPM=30

# Using configuration files
cat > ~/.kdo/config.yaml << EOF
ai:
  provider: openai
  model: gpt-4
  max_tokens: 4096
  temperature: 0.7

github:
  timeout: 30

app:
  log_level: info
  debug: false
EOF
```

## Error Handling and Troubleshooting

### Common Error Scenarios

```bash
# Handle authentication errors
if ! kdo github test-auth; then
  echo "GitHub authentication failed. Please check your token."
  exit 1
fi

# Handle AI provider errors
if ! kdo ai test-connection; then
  echo "AI provider connection failed. Falling back to mock provider."
  export KDO_AI_PROVIDER=mock
fi

# Validate configuration before running
kdo config validate || {
  echo "Configuration validation failed. Please check your environment variables."
  exit 1
}
```

### Debug Mode

```bash
# Enable debug logging
export KDO_LOG_LEVEL=debug
export KDO_DEBUG=true

# Run command with verbose output
kdo --debug sdlc generate-prfaq "Test idea"

# Trace API calls
KDO_TRACE_API=true kdo workflow create-pr --title "Test PR" --repo owner/repo
```

### Performance Optimization

```bash
# Optimize for speed
export KDO_CONCURRENT_REQUESTS=10
export KDO_CACHE_TTL=120
export KDO_REQUEST_TIMEOUT=60

# Optimize for API rate limits
export KDO_RATE_LIMIT_RPM=30
export KDO_CONCURRENT_REQUESTS=2
export KDO_REQUEST_TIMEOUT=120
```

## Integration Examples

### Slack Integration

```bash
# Send WBR to Slack
kdo intelligence generate-wbr --team backend --repo owner/repo | \
  curl -X POST -H 'Content-type: application/json' \
    --data '{"text":"Weekly Business Review:\n```'"$(cat)"'```"}' \
    $SLACK_WEBHOOK_URL
```

### Jira Integration

```bash
# Create Jira tickets from GitHub issues
kdo workflow sync-to-jira --repo owner/repo --project PROJ --since 7d
```

### Email Reports

```bash
# Email weekly reports
kdo intelligence generate-wbr --team backend --repo owner/repo --format html | \
  mail -s "Weekly Business Review - Backend Team" -a "Content-Type: text/html" \
    team-leads@company.com
```

## Best Practices

### Security

```bash
# Use environment variables for secrets
export GITHUB_TOKEN=$(security find-generic-password -s github-token -w)
export OPENAI_API_KEY=$(aws ssm get-parameter --name /kdo/openai-key --with-decryption --query Parameter.Value --output text)

# Rotate tokens regularly
kdo config rotate-tokens --dry-run
```

### Performance

```bash
# Use caching for repeated operations
export KDO_ENABLE_CACHE=true
export KDO_CACHE_TTL=3600

# Batch operations when possible
kdo workflow batch-create-prs --from-issues 123,124,125 --repo owner/repo
```

### Monitoring

```bash
# Enable metrics collection
export KDO_ENABLE_METRICS=true
export KDO_METRICS_ENDPOINT=http://prometheus:9090

# Monitor API usage
kdo metrics show --provider openai --period 24h
```

For more examples and advanced usage patterns, see our [advanced examples](./advanced-usage.md) and [integration guides](../integrations/).
