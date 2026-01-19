# Design Document

## Overview

This design establishes the foundational Go application structure for KodeOps CLI (kdo), implementing a three-pillar architecture for SDLC automation. The foundation provides a robust, maintainable, and extensible platform following CLEAN architecture principles, 12-factor methodology, and Uncle Bob's coding standards.

The design creates a CLI-native terminal interface using Go's modern ecosystem, with clear architectural boundaries that support the three core pillars: SDLC Automation, Development Workflow, and Business Intelligence.

## Architecture

### CLEAN Architecture Implementation

The system follows Robert C. Martin's CLEAN architecture with four distinct layers:

```
┌─────────────────────────────────────────────────────────────┐
│                    Frameworks & Drivers                     │
│  ┌─────────────────────────────────────────────────────┐   │
│  │              Interface Adapters                     │   │
│  │  ┌─────────────────────────────────────────────┐   │   │
│  │  │                Use Cases                    │   │   │
│  │  │  ┌─────────────────────────────────────┐   │   │   │
│  │  │  │            Entities                 │   │   │   │
│  │  │  │                                     │   │   │   │
│  │  │  │  • Domain Objects                   │   │   │   │
│  │  │  │  • Business Rules                   │   │   │   │
│  │  │  │  • Enterprise Logic                 │   │   │   │
│  │  │  └─────────────────────────────────────┘   │   │   │
│  │  │                                             │   │   │
│  │  │  • Application Business Rules               │   │   │
│  │  │  • Use Case Orchestration                   │   │   │
│  │  │  • Input/Output Ports                       │   │   │
│  │  └─────────────────────────────────────────────┘   │   │
│  │                                                     │   │
│  │  • Controllers, Presenters, Gateways               │   │
│  │  • Repository Implementations                       │   │
│  │  • External Service Clients                         │   │
│  └─────────────────────────────────────────────────────┘   │
│                                                             │
│  • CLI Framework (Cobra)                                   │
│  • Configuration (Viper)                                   │
│  • Database Drivers, HTTP Clients                          │
└─────────────────────────────────────────────────────────────┘
```

### Three-Pillar Organization

Each pillar is implemented as a separate domain within the use cases layer:

**Pillar 1: SDLC Automation**
- Transforms ideas into structured requirements (PRFAQ, MRD, PRD)
- Breaks down requirements into actionable tasks
- Populates and maintains GitHub backlogs

**Pillar 2: Development Workflow**
- Manages GitHub operations (branches, PRs, reviews)
- Coordinates CI/CD integration
- Handles release management

**Pillar 3: Business Intelligence**
- Generates business reports (WBR, MBR, QBR)
- Provides real-time dashboards
- Delivers predictive analytics

### Directory Structure

```
github.com/actualyze-ai/kdo/
├── cmd/
│   └── kdo/                    # Application entry point
│       ├── main.go             # Main function and dependency injection
│       └── root.go             # Root Cobra command setup
├── internal/                   # Private application code
│   ├── entities/               # Domain objects and business rules
│   │   ├── project.go          # Project domain entity
│   │   ├── issue.go            # Issue domain entity
│   │   └── user.go             # User domain entity
│   ├── usecases/               # Application business logic
│   │   ├── ports/              # Interface definitions
│   │   ├── sdlc/               # SDLC Automation use cases
│   │   ├── workflow/           # Development Workflow use cases
│   │   └── intelligence/       # Business Intelligence use cases
│   ├── adapters/               # Interface implementations
│   │   ├── handlers/           # CLI command handlers
│   │   ├── presenters/         # Output formatting
│   │   ├── repositories/       # Data persistence
│   │   └── clients/            # External service clients
│   └── common/                 # Shared utilities
│       ├── config/             # Configuration management
│       ├── logger/             # Logging utilities
│       └── errors/             # Error handling
├── pkg/                        # Public library code
│   ├── github/                 # GitHub client library
│   └── ai/                     # AI provider abstractions
├── config/                     # Configuration files
├── docs/                       # Documentation
├── test/                       # Integration tests
└── bin/                        # Compiled binaries (gitignored)
```

## Components and Interfaces

### CLI Framework (Cobra Integration)

The CLI uses Cobra for command structure with a hierarchical organization:

```go
// Root command structure
type RootCommand struct {
    cmd *cobra.Command
    config *config.Config
}

// Pillar subcommands
type SDLCCommand struct {
    cmd *cobra.Command
    useCases sdlc.UseCases
}

type WorkflowCommand struct {
    cmd *cobra.Command
    useCases workflow.UseCases
}

type IntelligenceCommand struct {
    cmd *cobra.Command
    useCases intelligence.UseCases
}
```

Command hierarchy:
```
kdo
├── sdlc
│   ├── generate-prfaq
│   ├── create-mrd
│   ├── breakdown-work
│   └── populate-backlog
├── workflow
│   ├── create-branch
│   ├── manage-pr
│   ├── coordinate-review
│   └── handle-release
└── intelligence
    ├── generate-wbr
    ├── create-dashboard
    └── analyze-velocity
```

### Configuration Management (Viper Integration)

Configuration follows 12-factor principles with environment variable support:

```go
type Config struct {
    // GitHub Integration
    GitHub GitHubConfig `mapstructure:"github"`

    // AI Provider Configuration
    AI AIConfig `mapstructure:"ai"`

    // Application Settings
    App AppConfig `mapstructure:"app"`

    // Logging Configuration
    Log LogConfig `mapstructure:"log"`
}

type GitHubConfig struct {
    Token   string `mapstructure:"token"`
    BaseURL string `mapstructure:"base_url"`
    Timeout int    `mapstructure:"timeout"`
}

type AIConfig struct {
    Provider    string `mapstructure:"provider"`
    Model       string `mapstructure:"model"`
    MaxTokens   int    `mapstructure:"max_tokens"`
    Temperature float64 `mapstructure:"temperature"`
}
```

Environment variables:
- `KDO_GITHUB_TOKEN` - GitHub personal access token
- `KDO_AI_PROVIDER` - AI provider selection (openai|anthropic|google|local)
- `KDO_AI_MODEL` - Specific model to use
- `KDO_LOG_LEVEL` - Logging level (debug|info|warn|error)

### Use Case Interfaces

Each pillar defines clear interfaces for external dependencies:

```go
// SDLC Automation ports
type PRFAQGenerator interface {
    Generate(ctx context.Context, idea string) (*entities.PRFAQ, error)
}

type RequirementsGenerator interface {
    CreateMRD(ctx context.Context, prfaq *entities.PRFAQ) (*entities.MRD, error)
    CreatePRD(ctx context.Context, mrd *entities.MRD) (*entities.PRD, error)
}

type BacklogManager interface {
    PopulateBacklog(ctx context.Context, breakdown *entities.WorkBreakdown) error
    MaintainBacklog(ctx context.Context, projectID string) error
}

// Development Workflow ports
type GitHubClient interface {
    CreateBranch(ctx context.Context, repo, branch, base string) error
    CreatePullRequest(ctx context.Context, req *entities.PRRequest) (*entities.PullRequest, error)
    ManageReview(ctx context.Context, prID int, action string) error
}

// Business Intelligence ports
type ReportGenerator interface {
    GenerateWBR(ctx context.Context, projectID string) (*entities.Report, error)
    GenerateMBR(ctx context.Context, projectID string) (*entities.Report, error)
    GenerateQBR(ctx context.Context, projectID string) (*entities.Report, error)
}
```

### Error Handling Strategy

Following Uncle Bob's error handling principles:

```go
// Domain errors
type DomainError struct {
    Code    string
    Message string
    Cause   error
}

func (e *DomainError) Error() string {
    if e.Cause != nil {
        return fmt.Sprintf("%s: %v", e.Message, e.Cause)
    }
    return e.Message
}

// Error wrapping with context
func (s *SDLCService) GeneratePRFAQ(ctx context.Context, idea string) (*entities.PRFAQ, error) {
    if idea == "" {
        return nil, &DomainError{
            Code:    "INVALID_INPUT",
            Message: "idea cannot be empty",
        }
    }

    prfaq, err := s.generator.Generate(ctx, idea)
    if err != nil {
        return nil, fmt.Errorf("generating PRFAQ for idea %q: %w", idea, err)
    }

    return prfaq, nil
}
```

## Data Models

### Core Domain Entities

```go
// Project represents a software project
type Project struct {
    ID          string
    Name        string
    Description string
    Repository  string
    CreatedAt   time.Time
    UpdatedAt   time.Time
}

// PRFAQ represents a Press Release FAQ document
type PRFAQ struct {
    ID           string
    ProjectID    string
    Title        string
    PressRelease string
    FAQ          []FAQItem
    CreatedAt    time.Time
}

// Issue represents a GitHub issue or task
type Issue struct {
    ID          int
    ProjectID   string
    Title       string
    Description string
    Labels      []string
    Assignees   []string
    State       IssueState
    CreatedAt   time.Time
}

// PullRequest represents a GitHub pull request
type PullRequest struct {
    ID          int
    ProjectID   string
    Title       string
    Description string
    SourceBranch string
    TargetBranch string
    State       PRState
    CreatedAt   time.Time
}
```

### Configuration Data Transfer Objects

```go
// CLI command input/output structures
type GeneratePRFAQRequest struct {
    Idea      string
    ProjectID string
}

type GeneratePRFAQResponse struct {
    PRFAQ     *entities.PRFAQ
    Success   bool
    Message   string
}

type CreateBranchRequest struct {
    Repository string
    BranchName string
    BaseBranch string
}

type CreateBranchResponse struct {
    BranchURL string
    Success   bool
    Message   string
}
```

## Correctness Properties

*A property is a characteristic or behavior that should hold true across all valid executions of a system-essentially, a formal statement about what the system should do. Properties serve as the bridge between human-readable specifications and machine-verifiable correctness guarantees.*

Based on the prework analysis, the following correctness properties validate the foundational Go application structure:

### Property 1: Architectural Layer Organization
*For any* source file in the codebase, it should be placed in the correct architectural layer according to CLEAN architecture principles (entities, use cases, adapters, frameworks)
**Validates: Requirements 1.3**

### Property 2: Build System Functionality
*For any* valid project state, running `make build` should produce a working executable binary in the `bin/` directory
**Validates: Requirements 2.3**

### Property 3: Test Execution with Coverage
*For any* valid project state, running `make test` should execute all tests successfully and generate coverage reports
**Validates: Requirements 2.4**

### Property 4: Quality Checks Pass
*For any* valid codebase state, running `make lint` should pass all configured quality checks with zero exit code
**Validates: Requirements 2.5**

### Property 5: Cross-Platform Build Support
*For any* supported platform (macOS, Linux, Windows), the build system should be able to produce a working binary for that platform
**Validates: Requirements 2.6**

### Property 6: Function and File Size Limits
*For any* function in the codebase, it should contain no more than 20 lines, and any file should contain no more than 500 lines
**Validates: Requirements 2.8**

### Property 7: Documentation Coverage
*For any* exported function or type, it should have proper documentation comments following Go conventions
**Validates: Requirements 2.9**

### Property 8: CLI Exit Code Behavior
*For any* CLI command execution, it should return exit code 0 for success and non-zero for error conditions
**Validates: Requirements 3.7**

### Property 9: Output Stream Compliance
*For any* CLI command output, it should write to stdout for normal output and stderr for error messages, never to files
**Validates: Requirements 3.8**

### Property 10: Environment Variable Configuration Loading
*For any* configuration option, it should be loadable from environment variables and support .env files for local development
**Validates: Requirements 4.2**

### Property 11: Configuration Default Values
*For any* configuration option, it should have a sensible default value that allows the application to function without explicit configuration
**Validates: Requirements 4.3**

### Property 12: No Hardcoded Configuration
*For any* configuration value in the source code, it should be loaded from environment variables or configuration files, never hardcoded
**Validates: Requirements 4.4**

### Property 13: Environment Variable Documentation
*For any* environment variable used by the application, it should be documented in configuration files or documentation
**Validates: Requirements 4.5**

### Property 14: Dependency Version Constraints
*For any* dependency in go.mod, it should have explicit version constraints to ensure reproducible builds
**Validates: Requirements 5.1**

### Property 15: Development vs Production Dependencies
*For any* dependency, it should be properly categorized as either production or development-only dependency
**Validates: Requirements 5.7**

### Property 16: Modern Go Standard Library Usage
*For any* functionality that can be implemented using Go 1.21+ standard library features, it should use those features appropriately
**Validates: Requirements 5.8**

### Property 17: Test Structure Mirrors Source
*For any* source package, there should be corresponding test files that mirror the source code organization
**Validates: Requirements 6.1**

### Property 18: Coverage Report Generation
*For any* test execution, it should be able to generate coverage reports in multiple formats (HTML, text, JSON)
**Validates: Requirements 6.4**

### Property 19: Coverage Threshold Enforcement
*For any* critical package, it should meet or exceed the configured minimum coverage threshold
**Validates: Requirements 6.5**

### Property 20: Parallel Test Execution
*For any* test that is safe for parallel execution, it should be configured to run in parallel to improve test performance
**Validates: Requirements 6.8**

### Property 21: Package Documentation Coverage
*For any* public package, it should have comprehensive documentation comments explaining its purpose and usage
**Validates: Requirements 7.2**

### Property 22: API Documentation Completeness
*For any* public interface or API, it should have complete documentation including parameters, return values, and usage examples
**Validates: Requirements 7.6**

### Property 23: Environment Variable Documentation Completeness
*For any* environment variable used by the application, it should be documented with its purpose, format, and default value
**Validates: Requirements 7.8**

### Property 24: CLEAN Architecture Layer Separation
*For any* dependency between packages, it should follow CLEAN architecture principles with dependencies pointing inward toward higher-level policies
**Validates: Requirements 8.1**

### Property 25: Dependency Inversion Compliance
*For any* interface definition, it should be defined in inner layers with implementations in outer layers
**Validates: Requirements 8.2**

### Property 26: 12-Factor Configuration and Logging
*For any* configuration or logging operation, it should follow 12-factor principles (environment-based config, stdout/stderr logging)
**Validates: Requirements 8.3**

### Property 27: Stateless Process Design
*For any* process execution, it should maintain no shared mutable state between requests or operations
**Validates: Requirements 8.4**

### Property 28: Error Context Propagation
*For any* error that occurs, it should be properly wrapped with context information without losing the original error
**Validates: Requirements 8.5**

### Property 29: Dependency Injection Pattern
*For any* external service dependency, it should be injected through interfaces rather than created internally
**Validates: Requirements 8.6**

### Property 30: Domain-Infrastructure Separation
*For any* domain logic, it should be independent of infrastructure concerns and accessible through abstractions
**Validates: Requirements 8.7**

### Property 31: External Dependency Abstraction
*For any* external dependency, it should be accessed through well-defined abstraction layers
**Validates: Requirements 8.8**

### Property 32: Secure Credential Handling
*For any* credential or sensitive configuration, it should be loaded only from environment variables, never hardcoded or stored in files
**Validates: Requirements 9.1**

### Property 33: Input Validation at Boundaries
*For any* user input received at application boundaries, it should be validated before processing
**Validates: Requirements 9.3**

### Property 34: Error Information Security
*For any* error message or log output, it should not leak sensitive information such as credentials or internal system details
**Validates: Requirements 9.4**

### Property 35: Cryptographic Random Number Generation
*For any* cryptographic operation requiring randomness, it should use crypto/rand instead of math/rand
**Validates: Requirements 9.5**

### Property 36: External Request Timeout and Rate Limiting
*For any* external HTTP request or API call, it should have appropriate timeout and rate limiting configured
**Validates: Requirements 9.6**

### Property 37: File System Least Privilege
*For any* file system operation, it should use the minimum required permissions following the principle of least privilege
**Validates: Requirements 9.7**

### Property 38: Local Development Minimal Dependencies
*For any* local development setup, it should require minimal external dependencies and be able to run with basic Go toolchain
**Validates: Requirements 10.8**

## Error Handling

The system implements comprehensive error handling following Uncle Bob's principles:

### Error Types and Hierarchy

```go
// Base error interface
type KDOError interface {
    error
    Code() string
    Type() ErrorType
}

// Error types
type ErrorType int

const (
    ValidationError ErrorType = iota
    ConfigurationError
    NetworkError
    FileSystemError
    AuthenticationError
    InternalError
)

// Domain-specific errors
type ValidationError struct {
    Field   string
    Value   interface{}
    Message string
}

type ConfigurationError struct {
    Key     string
    Message string
    Cause   error
}

type NetworkError struct {
    Operation string
    URL       string
    Cause     error
}
```

### Error Handling Patterns

1. **Fail Fast**: Validate inputs at function boundaries and return errors immediately
2. **Context Preservation**: Wrap errors with additional context without losing original information
3. **Structured Logging**: Log errors with structured data for better debugging
4. **User-Friendly Messages**: Provide clear, actionable error messages for CLI users

### Error Recovery Strategies

- **Retry Logic**: Implement exponential backoff for transient network errors
- **Graceful Degradation**: Continue operation with reduced functionality when possible
- **Circuit Breaker**: Prevent cascading failures in external service calls
- **Timeout Handling**: Set appropriate timeouts for all external operations

## Testing Strategy

The testing strategy follows a dual approach combining unit tests and property-based tests:

### Unit Testing Approach

- **Table-Driven Tests**: Use Go's table-driven test pattern for multiple test cases
- **Mock External Dependencies**: Use testify/mock for external service dependencies
- **Test Coverage**: Aim for 80%+ coverage on critical packages
- **Integration Tests**: Test cross-layer interactions with real dependencies where practical

### Property-Based Testing Approach

- **Library**: Use `github.com/leanovate/gopter` for property-based testing in Go
- **Test Configuration**: Run minimum 100 iterations per property test
- **Property Test Tags**: Tag each test with format: **Feature: cli-foundation, Property {number}: {property_text}**
- **Generator Strategy**: Create smart generators that constrain input space intelligently

### Testing Framework Configuration

```go
// Example property-based test structure
func TestBuildSystemFunctionality(t *testing.T) {
    // Feature: cli-foundation, Property 2: Build System Functionality
    properties := gopter.NewProperties(gopter.DefaultTestParameters())
    properties.Property("make build produces working binary", prop.ForAll(
        func(projectState ProjectState) bool {
            // Test that make build produces working binary
            return buildProducesWorkingBinary(projectState)
        },
        genValidProjectState(),
    ))
    properties.TestingRun(t)
}

// Example unit test structure
func TestCLIExitCodes(t *testing.T) {
    tests := []struct {
        name     string
        command  []string
        wantCode int
    }{
        {"successful command", []string{"version"}, 0},
        {"invalid command", []string{"invalid"}, 1},
        {"missing required flag", []string{"generate-prfaq"}, 1},
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            code := runCLICommand(tt.command)
            assert.Equal(t, tt.wantCode, code)
        })
    }
}
```

### Test Organization

- **Unit Tests**: Located alongside source files with `_test.go` suffix
- **Integration Tests**: Located in `test/integration/` directory
- **Property Tests**: Mixed with unit tests but clearly tagged
- **Test Utilities**: Common test helpers in `test/utils/` package
- **Test Data**: Fixtures and mock data in `test/fixtures/` directory

### Coverage and Quality Metrics

- **Minimum Coverage**: 80% for critical packages (entities, use cases)
- **Coverage Reporting**: Generate HTML, text, and JSON coverage reports
- **Quality Gates**: All tests must pass before merge
- **Performance Tests**: Benchmark critical paths and CLI startup time
- **Security Tests**: Include security-focused tests for credential handling and input validation
