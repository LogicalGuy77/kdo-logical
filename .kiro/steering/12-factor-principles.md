---
inclusion: always
---

# 12-Factor App Principles

All code and designs in this repository MUST follow the 12-factor app methodology for building modern, maintainable applications.

## The Twelve Factors

### I. Codebase
**One codebase tracked in revision control, many deploys**

- Single git repository for the application
- Same codebase deployed to multiple environments (dev, staging, prod)
- No multiple codebases for the same app

### II. Dependencies
**Explicitly declare and isolate dependencies**

- Use `go.mod` to declare all dependencies
- Never rely on system-wide packages
- Include version constraints for all dependencies
- Separate dev dependencies via build tags

```go
// go.mod
module github.com/actualyze-ai/kdo

go 1.24.0

require (
    github.com/spf13/cobra v1.8.0
    github.com/docker/docker v28.5.1+incompatible
)
```

### III. Config
**Store config in the environment**

- **NEVER** hardcode configuration values
- **ALWAYS** use environment variables for configuration
- Provide sensible defaults with `os.Getenv()`
- Document all environment variables
- Use `.env` files for local development (never commit them)
- Configuration includes:
  - API keys and credentials
  - Model selection
  - Timeouts and limits
  - Feature flags
  - Resource handles (database URLs, etc.)

**Example:**

```go
import "os"

// GOOD: Configuration from environment
apiKey := os.Getenv("OPENROUTER_API_KEY")
model := os.Getenv("OPENROUTER_MODEL")
if model == "" {
    model = "anthropic/claude-sonnet-4"  // sensible default
}

// BAD: Hardcoded configuration
apiKey := "sk-or-v1-xxxxx"  // Don't do this!
```

### IV. Backing Services
**Treat backing services as attached resources**

- Treat Docker daemon, APIs, databases as attached resources
- Access via URLs or connection strings from environment
- Should be swappable without code changes
- Examples: OpenRouter API, GitHub API, Docker daemon

```go
// Backing service accessed via environment config
client, err := docker.NewClientWithOpts(
    docker.FromEnv,  // Uses DOCKER_HOST from environment
    docker.WithAPIVersionNegotiation(),
)
```

### V. Build, Release, Run
**Strictly separate build and run stages**

- **Build**: `mage build:binary` - Convert code into executable
- **Release**: `mage release:local` - Combine build with config
- **Run**: `kdo start` - Execute in the environment
- Each release has a unique version tag
- Cannot modify code at runtime

### VI. Processes
**Execute the app as one or more stateless processes**

- Processes are stateless and share-nothing
- Never store session state in process memory
- Any needed state stored in backing services (containers, databases)
- Each command invocation is independent

```go
// GOOD: Stateless process - fresh client each time
func runCommand() error {
    client, err := docker.NewClientWithOpts(docker.FromEnv)
    if err != nil {
        return err
    }
    defer client.Close()
    
    return executeOperation(client)
}

// BAD: Stateful process with cached client
var cachedClient *docker.Client  // Don't do this!
func runCommand() error {
    if cachedClient == nil {
        cachedClient, _ = docker.NewClientWithOpts(docker.FromEnv)
    }
    return executeOperation(cachedClient)
}
```

### VII. Port Binding
**Export services via port binding**

- For MCP server: Self-contained, communicates via stdio
- For CLI tools: Self-contained executable
- No runtime injection of external servers

### VIII. Concurrency
**Scale out via the process model**

- Scale by running multiple containers
- Containers are first-class citizens
- Different container types for different work
- Never daemonize or write PID files

### IX. Disposability
**Maximize robustness with fast startup and graceful shutdown**

- Processes should start quickly (seconds, not minutes)
- Shut down gracefully when receiving SIGTERM
- Return proper exit codes (0 for success, non-zero for errors)
- Handle unexpected termination robustly

```go
// Proper exit codes
func main() {
    if err := rootCmd.Execute(); err != nil {
        fmt.Fprintln(os.Stderr, err)
        os.Exit(1)  // Error
    }
    // Success - implicit exit 0
}
```

### X. Dev/Prod Parity
**Keep development, staging, and production as similar as possible**

- Same dependencies in all environments
- Same backing services (Docker daemon)
- Same code runs everywhere
- `mage dev:start` uses same image as production
- Minimize time gap between dev and prod

### XI. Logs
**Treat logs as event streams**

- Never write to log files
- Write all output to stdout/stderr
- Let execution environment handle log routing
- Logs are time-ordered event streams
- Each log line is a single event

```go
// GOOD: Write to stdout/stderr
fmt.Println("Starting container...")
fmt.Fprintln(os.Stderr, "Error: container not found")

// BAD: Write to log files
f, _ := os.OpenFile("/var/log/kdo.log", os.O_APPEND, 0644)  // Don't do this!
f.WriteString("Starting container...")
```

### XII. Admin Processes
**Run admin/management tasks as one-off processes**

- Run admin tasks in identical environment as regular processes
- Use same codebase and config
- Ship admin code with application code
- Examples: `kdo clean`, `kdo config init`, `mage release:e2e`

## Implementation Checklist

When designing or implementing features, ensure:

- [ ] All configuration comes from environment variables (Factor III)
- [ ] Dependencies explicitly declared in go.mod (Factor II)
- [ ] Processes are stateless (Factor VI)
- [ ] Proper exit codes for all scenarios (Factor IX)
- [ ] All output to stdout/stderr, never to files (Factor XI)
- [ ] Backing services treated as attached resources (Factor IV)
- [ ] Fast startup and graceful shutdown (Factor IX)
- [ ] Same code runs in all environments (Factor X)

## Common Violations to Avoid

### ❌ Hardcoded Configuration
```go
// BAD
const apiKey = "sk-or-v1-xxxxx"
const model = "anthropic/claude-sonnet-4"
```

### ✅ Environment-Based Configuration
```go
// GOOD
apiKey := os.Getenv("OPENROUTER_API_KEY")
model := os.Getenv("OPENROUTER_MODEL")
if model == "" {
    model = "anthropic/claude-sonnet-4"
}
```

### ❌ File-Based Logging
```go
// BAD
f, _ := os.Create("app.log")
log.SetOutput(f)
```

### ✅ Stream-Based Logging
```go
// GOOD
log.SetOutput(os.Stdout)
// Or simply use fmt.Println() for CLI apps
```

### ❌ Stateful Processes
```go
// BAD
type App struct {
    sessionData map[string]interface{}  // Storing state in memory
}
```

### ✅ Stateless Processes
```go
// GOOD
func processRequest(ctx context.Context, req Request) (Response, error) {
    // Each request is independent
    // No shared state between requests
    return process(ctx, req)
}
```

## References

- [The Twelve-Factor App](https://12factor.net/)

## When to Apply

These principles apply to:
- ✅ All new features and designs
- ✅ CLI applications
- ✅ Container lifecycle management
- ✅ MCP server implementation
- ✅ API integrations

These principles may not fully apply to:
- ⚠️ OpenCode components inside container (managed by OpenCode)
- ⚠️ Build system (Mage targets)
