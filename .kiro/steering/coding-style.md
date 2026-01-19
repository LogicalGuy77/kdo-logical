---
inclusion: always
---
# Coding Style Standards

This steering document defines mandatory coding style requirements for all Go code in this project. These standards ensure consistency, maintainability, and quality across the codebase.

## Enforcement

All style requirements are automatically enforced through:
- `golangci-lint` configuration (`.golangci.yml`)
- `make lint` command in CI/CD pipeline
- Pre-commit hooks for immediate feedback

**MANDATORY**: All code MUST pass `make lint` before merge.

## Code Organization Principles

### File and Package Structure

- File names MUST follow pattern: `^[_a-z][_a-z0-9]*.go$`
- Package names MUST be lowercase, single word
- Every package MUST have documentation comments
- NO dot imports allowed (except in tests where justified)

### Import Organization

Imports MUST be organized in exactly three groups with blank lines between:

```go
import (
    // 1. Standard library
    "context"
    "fmt"
    "net/http"

    // 2. External dependencies
    "github.com/go-chi/chi/v5"
    "github.com/stretchr/testify/assert"

    // 3. Local packages (project-specific)
    "github.com/actualyze-ai/starter/internal/domain"
    "github.com/actualyze-ai/starter/pkg/utils"
)
```

## Formatting Requirements

### Line Length and Whitespace

- Maximum line length: **120 characters**
- NO trailing whitespace
- Proper spacing around operators: `a + b`, not `a+b`
- Empty line before and after code blocks
- Consistent indentation (tabs, not spaces)

### Automatic Formatting

All formatting is handled automatically by:
- `gofmt` for standard Go formatting
- `goimports` for import organization
- `golines` for line length management

Run `make lint` to apply all formatting rules.

## Error Handling Standards (Uncle Bob's Principles)

### Error Message Format

**MANDATORY**: Follow Uncle Bob's error handling principles:
- **Errors are part of the interface** - design error handling from the start
- **Use exceptions for exceptional cases** - in Go, return errors for expected failures
- **Don't return null** - in Go, use zero values or explicit error returns
- **Fail fast** - validate inputs early and return errors immediately

```go
// ✅ GOOD: Lowercase, no punctuation, descriptive context
return fmt.Errorf("failed to connect to database")

// ❌ BAD: Capitalized, with punctuation
return fmt.Errorf("Failed to connect to database.")
```

### Error Wrapping (Uncle Bob's Context Principle)

**MANDATORY**: Provide context at each layer without losing original error:

```go
// ✅ GOOD: Proper error wrapping with context
func (s *UserService) CreateUser(email string) (*User, error) {
    if err := s.validateEmail(email); err != nil {
        return nil, fmt.Errorf("validating email %q: %w", email, err)
    }
    
    user, err := s.buildAndSaveUser(email)
    if err != nil {
        return nil, fmt.Errorf("creating user with email %q: %w", email, err)
    }
    
    return user, nil
}

func (s *UserService) buildAndSaveUser(email string) (*User, error) {
    user := s.buildUser(email)
    
    if err := s.repository.Save(user); err != nil {
        return nil, fmt.Errorf("saving user to repository: %w", err)
    }
    
    return user, nil
}

// ❌ BAD: Error information lost, no context
func (s *UserService) CreateUser(email string) (*User, error) {
    if err := s.validateEmail(email); err != nil {
        return nil, fmt.Errorf("something went wrong")
    }
    
    user, err := s.buildAndSaveUser(email)
    if err != nil {
        return nil, err  // Lost context about what operation failed
    }
    
    return user, nil
}
```

### Error Checking (Uncle Bob's Fail Fast Principle)

**MANDATORY**: Check errors immediately and fail fast:
- **MUST check ALL error return values**
- **Use early returns for error handling**
- **NO ignored errors** (except explicitly documented exceptions)
- **Validate inputs at function boundaries**

```go
// ✅ GOOD: Early return pattern, input validation
func (s *UserService) ProcessUser(id string) (*User, error) {
    // Validate inputs immediately
    if id == "" {
        return nil, fmt.Errorf("user ID cannot be empty")
    }
    
    // Fail fast on each operation
    user, err := s.repository.FindByID(id)
    if err != nil {
        return nil, fmt.Errorf("fetching user %s: %w", id, err)
    }
    
    if user == nil {
        return nil, fmt.Errorf("user %s not found", id)
    }
    
    if err := s.validateUser(user); err != nil {
        return nil, fmt.Errorf("validating user %s: %w", id, err)
    }
    
    if err := s.processUserData(user); err != nil {
        return nil, fmt.Errorf("processing data for user %s: %w", id, err)
    }
    
    return user, nil
}

// ❌ BAD: No input validation, nested error handling
func (s *UserService) ProcessUser(id string) (*User, error) {
    user, err := s.repository.FindByID(id)
    if err == nil {
        if user != nil {
            if s.validateUser(user) == nil {
                if s.processUserData(user) == nil {
                    return user, nil
                } else {
                    return nil, fmt.Errorf("processing failed")
                }
            } else {
                return nil, fmt.Errorf("validation failed")
            }
        } else {
            return nil, fmt.Errorf("user not found")
        }
    } else {
        return nil, fmt.Errorf("fetch failed")
    }
}
```

## Variable and Function Naming

### Receiver Naming

```go
// ✅ GOOD: Short, consistent receiver names
func (u *User) Validate() error { ... }
func (u *User) Save() error { ... }

// ❌ BAD: Inconsistent or verbose receiver names
func (user *User) Validate() error { ... }
func (usr *User) Save() error { ... }
```

### Variable Naming

- Use descriptive names for variables with larger scope
- Short names acceptable for small scope (loop counters, etc.)
- NO redefinition of built-in identifiers

```go
// ✅ GOOD: Descriptive names
userRepository := NewUserRepository()
for i, user := range users { ... }

// ❌ BAD: Built-in redefinition
len := calculateLength()  // Don't shadow built-in 'len'
```

## Performance Requirements

### String Operations

```go
// ✅ GOOD: Use strconv for integer conversion
id := strconv.Itoa(userID)

// ❌ BAD: fmt.Sprint is slower
id := fmt.Sprint(userID)
```

### String Concatenation

```go
// ✅ GOOD: Use strings.Builder for multiple concatenations
var builder strings.Builder
for _, part := range parts {
    builder.WriteString(part)
}
result := builder.String()

// ❌ BAD: Multiple string concatenations
result := ""
for _, part := range parts {
    result += part  // Creates new string each time
}
```

## Security Standards

### Cryptographic Requirements

- NO weak cryptographic primitives (MD5, SHA1 for hashing)
- Use crypto/rand for random number generation
- Proper error handling for security-sensitive operations

### File Operations

- Validate file paths to prevent directory traversal
- Use proper file permissions
- Close files in defer statements

```go
// ✅ GOOD: Secure file handling
func readConfig(filename string) ([]byte, error) {
    // Validate filename to prevent directory traversal
    if strings.Contains(filename, "..") {
        return nil, fmt.Errorf("invalid filename: %s", filename)
    }
    
    file, err := os.Open(filename)
    if err != nil {
        return nil, fmt.Errorf("opening config file: %w", err)
    }
    defer file.Close()
    
    return io.ReadAll(file)
}
```

## Testing Standards

### Test Organization

- Test files MUST end with `_test.go`
- One test file per source file
- Use table-driven tests for multiple test cases
- Run tests in parallel where possible

```go
// ✅ GOOD: Table-driven test
func TestUserValidation(t *testing.T) {
    t.Parallel()
    
    tests := []struct {
        name    string
        email   string
        wantErr bool
    }{
        {"valid email", "user@example.com", false},
        {"invalid email", "invalid", true},
        {"empty email", "", true},
    }
    
    for _, tt := range tests {
        tt := tt // Capture range variable
        t.Run(tt.name, func(t *testing.T) {
            t.Parallel()
            
            user := &User{Email: tt.email}
            err := user.Validate()
            
            if (err != nil) != tt.wantErr {
                t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
            }
        })
    }
}
```

### Test Coverage

- Unit tests for ALL new code
- Test both success and error paths
- Mock external dependencies
- Integration tests with appropriate build tags

## Clean Code Principles (Uncle Bob)

### File Size Limits

**MANDATORY**: Files MUST adhere to these size limits:
- **Maximum 500 lines** per file (excluding tests)
- **Target 200-300 lines** for optimal readability
- **Split large files** by responsibility, not arbitrarily

```go
// ✅ GOOD: Focused, single-responsibility file
// user_service.go (250 lines)
package user

type Service struct { ... }
func (s *Service) Create(...) { ... }
func (s *Service) Update(...) { ... }
func (s *Service) Delete(...) { ... }

// ❌ BAD: Monolithic file
// user.go (800 lines) - contains service, repository, handlers, validators
```

### Function Size Limits

**MANDATORY**: Functions MUST follow these size constraints:
- **Maximum 20 lines** per function (Uncle Bob's rule)
- **Target 5-10 lines** for optimal readability
- **Single responsibility** - one thing well
- **Extract methods** when functions grow beyond limits

```go
// ✅ GOOD: Small, focused function (8 lines)
func (s *Service) CreateUser(req CreateUserRequest) (*User, error) {
    if err := s.validateRequest(req); err != nil {
        return nil, fmt.Errorf("validation failed: %w", err)
    }
    
    user := s.buildUser(req)
    if err := s.repository.Save(user); err != nil {
        return nil, fmt.Errorf("saving user: %w", err)
    }
    
    return user, nil
}

// ❌ BAD: Large function (40+ lines)
func (s *Service) CreateUser(req CreateUserRequest) (*User, error) {
    // 40+ lines of validation, building, saving, logging, etc.
    // Multiple responsibilities in one function
}
```

### Function Complexity Rules

- **Maximum 3-4 parameters** per function
- **Use structs** for functions with many parameters
- **No boolean parameters** - use separate methods instead
- **Maximum 2 levels of indentation** (Uncle Bob's rule)

```go
// ✅ GOOD: Simple parameters, clear intent
func (s *Service) CreateUser(email, name string) (*User, error) { ... }
func (s *Service) CreateUserWithOptions(opts CreateUserOptions) (*User, error) { ... }

// ✅ GOOD: Separate methods instead of boolean flags
func (s *Service) CreateActiveUser(email string) (*User, error) { ... }
func (s *Service) CreateInactiveUser(email string) (*User, error) { ... }

// ❌ BAD: Too many parameters
func (s *Service) CreateUser(email, name, phone, address, city, state, zip string, active bool) (*User, error) { ... }

// ❌ BAD: Boolean flag creates two functions in one
func (s *Service) CreateUser(email string, active bool) (*User, error) {
    if active {
        // Do one thing
    } else {
        // Do different thing
    }
}
```

### Indentation and Nesting

**MANDATORY**: Follow Uncle Bob's indentation rules:
- **Maximum 2 levels** of indentation per function
- **Extract methods** when nesting gets deeper
- **Use early returns** to reduce nesting

```go
// ✅ GOOD: Maximum 2 levels of indentation
func (s *Service) ProcessUsers(users []User) error {
    for _, user := range users {
        if user.IsActive() {
            if err := s.processActiveUser(user); err != nil {
                return fmt.Errorf("processing active user: %w", err)
            }
        }
    }
    return nil
}

// ❌ BAD: Too much nesting (3+ levels)
func (s *Service) ProcessUsers(users []User) error {
    for _, user := range users {
        if user.IsActive() {
            if user.HasPermission() {
                if user.IsVerified() {
                    // 4 levels deep - extract method!
                }
            }
        }
    }
    return nil
}
```

## Code Quality Rules

### Prohibited Patterns

- NO naked returns in functions longer than 5 lines
- NO commented-out code (use version control)
- NO duplicate code blocks
- NO superfluous else statements
- NO functions longer than 20 lines
- NO files longer than 500 lines
- NO more than 2 levels of indentation

```go
// ✅ GOOD: Early return, no else needed
func processUser(user *User) error {
    if user == nil {
        return fmt.Errorf("user cannot be nil")
    }
    
    // Process user...
    return nil
}

// ❌ BAD: Unnecessary else
func processUser(user *User) error {
    if user == nil {
        return fmt.Errorf("user cannot be nil")
    } else {
        // Process user...
        return nil
    }
}
```

### Comment Standards (Uncle Bob's Rules)

**MANDATORY**: Follow Uncle Bob's documentation principles:
- **Comments explain WHY, not WHAT** - code should be self-documenting
- **Package comments MUST start with package name**
- **Exported functions MUST have comments**
- **Comments MUST be complete sentences**
- **NO redundant comments** - don't repeat what code already says
- **Update comments when code changes** - stale comments are worse than no comments

```go
// ✅ GOOD: Explains WHY, not what
// Package user provides user management functionality for the application.
package user

// CreateUser creates a new user with the given email and returns the user ID.
// We generate UUIDs for user IDs to ensure global uniqueness across distributed systems.
func CreateUser(email string) (string, error) {
    // Use UUID v4 for cryptographically secure randomness
    id := uuid.New().String()
    
    user := &User{
        ID:    id,
        Email: email,
    }
    
    return id, s.repository.Save(user)
}

// ❌ BAD: Comments repeat what code already says
func CreateUser(email string) (string, error) {
    // Create a new UUID
    id := uuid.New().String()
    
    // Create a new user struct
    user := &User{
        ID:    id,        // Set the ID field
        Email: email,     // Set the email field
    }
    
    // Return the ID and save the user
    return id, s.repository.Save(user)
}
```

### Naming Conventions (Uncle Bob's Rules)

**MANDATORY**: Follow Uncle Bob's naming principles:
- **Use intention-revealing names** - names should answer why it exists
- **Avoid mental mapping** - don't use single letters except for loop counters
- **Use searchable names** - avoid magic numbers and single-letter variables
- **Class names should be nouns** - User, Account, Service
- **Method names should be verbs** - CreateUser, ValidateEmail, ProcessOrder
- **Use consistent vocabulary** - don't mix fetch/get/retrieve for same concept

```go
// ✅ GOOD: Intention-revealing names
const MaxRetryAttempts = 3
const DatabaseTimeoutSeconds = 30

func ProcessPendingOrders(orders []Order) error {
    for _, order := range orders {
        if order.RequiresApproval() {
            if err := sendApprovalRequest(order); err != nil {
                return fmt.Errorf("sending approval request: %w", err)
            }
        }
    }
    return nil
}

// ❌ BAD: Non-descriptive names, magic numbers
func Process(o []Order) error {
    for _, x := range o {
        if x.Status == 2 {  // What does 2 mean?
            if err := send(x); err != nil {
                return err
            }
        }
    }
    return nil
}
```

### Method Organization (Uncle Bob's Rules)

**MANDATORY**: Organize methods following Uncle Bob's principles:
- **Public methods first** - most important at the top
- **Private methods below** - supporting details at bottom
- **Related methods together** - group by functionality
- **Step-down rule** - read like a newspaper (general to specific)

```go
// ✅ GOOD: Public methods first, step-down organization
type UserService struct {
    repository UserRepository
    validator  EmailValidator
}

// Public interface - most important methods first
func (s *UserService) CreateUser(email string) (*User, error) {
    if err := s.validateEmail(email); err != nil {
        return nil, err
    }
    
    user := s.buildUser(email)
    return user, s.saveUser(user)
}

func (s *UserService) UpdateUser(id string, updates UserUpdates) error {
    user, err := s.findUser(id)
    if err != nil {
        return err
    }
    
    s.applyUpdates(user, updates)
    return s.saveUser(user)
}

// Private supporting methods - implementation details
func (s *UserService) validateEmail(email string) error {
    return s.validator.Validate(email)
}

func (s *UserService) buildUser(email string) *User {
    return &User{
        ID:        uuid.New().String(),
        Email:     email,
        CreatedAt: time.Now(),
    }
}

func (s *UserService) saveUser(user *User) error {
    return s.repository.Save(user)
}

func (s *UserService) findUser(id string) (*User, error) {
    return s.repository.FindByID(id)
}

func (s *UserService) applyUpdates(user *User, updates UserUpdates) {
    if updates.Email != "" {
        user.Email = updates.Email
    }
    user.UpdatedAt = time.Now()
}
```

## Uncle Bob's Metrics and Targets

### Quantitative Targets

**MANDATORY**: All code MUST meet these specific metrics:

#### File Size Metrics
- **Maximum 500 lines** per file (hard limit)
- **Target 200-300 lines** per file (optimal)
- **Average 150 lines** per file across codebase

#### Function Size Metrics  
- **Maximum 20 lines** per function (Uncle Bob's rule)
- **Target 5-10 lines** per function (optimal)
- **Average 8 lines** per function across codebase
- **Maximum 4 parameters** per function

#### Complexity Metrics
- **Maximum 2 levels** of indentation per function
- **Maximum 3-4 parameters** per function (use structs for more)
- **Cyclomatic complexity ≤ 10** per function
- **No boolean parameters** (use separate methods)

#### Documentation Metrics
- **100% documentation** for exported functions
- **Package documentation** for every package
- **Comments explain WHY, not WHAT**
- **Comment-to-code ratio: 10-20%** (quality over quantity)

### SOLID Principles in Go

**MANDATORY**: All code MUST follow SOLID principles:

#### Single Responsibility Principle (SRP)
- **One reason to change** - each type/function has single responsibility
- **Cohesive functionality** - related behavior grouped together
- **Clear boundaries** - separate concerns into different packages

```go
// ✅ GOOD: Single responsibility - only handles user validation
type UserValidator struct {
    emailValidator EmailValidator
    phoneValidator PhoneValidator
}

func (v *UserValidator) Validate(user *User) error {
    if err := v.emailValidator.Validate(user.Email); err != nil {
        return fmt.Errorf("email validation: %w", err)
    }
    
    if err := v.phoneValidator.Validate(user.Phone); err != nil {
        return fmt.Errorf("phone validation: %w", err)
    }
    
    return nil
}

// ❌ BAD: Multiple responsibilities - validation, saving, logging
type UserManager struct {
    db     Database
    logger Logger
}

func (m *UserManager) ProcessUser(user *User) error {
    // Validation logic
    if user.Email == "" { ... }
    
    // Saving logic  
    if err := m.db.Save(user); err != nil { ... }
    
    // Logging logic
    m.logger.Info("User processed", user.ID)
    
    return nil
}
```

#### Open/Closed Principle (OCP)
- **Open for extension** - use interfaces for extensibility
- **Closed for modification** - don't modify existing code
- **Strategy pattern** - inject behavior via interfaces

```go
// ✅ GOOD: Open for extension via interface
type NotificationSender interface {
    Send(message string, recipient string) error
}

type UserService struct {
    notifier NotificationSender  // Can be email, SMS, push, etc.
}

func (s *UserService) CreateUser(email string) error {
    user := &User{Email: email}
    
    // Core logic never changes
    if err := s.repository.Save(user); err != nil {
        return err
    }
    
    // Notification method can be extended without modifying this code
    return s.notifier.Send("Welcome!", user.Email)
}

// Different implementations can be injected
type EmailNotifier struct { ... }
type SMSNotifier struct { ... }
type PushNotifier struct { ... }
```

#### Liskov Substitution Principle (LSP)
- **Interface compliance** - implementations must honor interface contracts
- **Behavioral compatibility** - substitutable without breaking functionality
- **Preconditions and postconditions** - maintain interface guarantees

```go
// ✅ GOOD: All implementations honor the interface contract
type UserRepository interface {
    // FindByID returns user or nil if not found, never returns invalid user
    FindByID(id string) (*User, error)
}

type DatabaseUserRepository struct { ... }
func (r *DatabaseUserRepository) FindByID(id string) (*User, error) {
    // Returns valid user or nil, honors contract
}

type CacheUserRepository struct { ... }  
func (r *CacheUserRepository) FindByID(id string) (*User, error) {
    // Returns valid user or nil, honors contract
}
```

#### Interface Segregation Principle (ISP)
- **Small, focused interfaces** - clients depend only on methods they use
- **Role-based interfaces** - define interfaces by client needs
- **Avoid fat interfaces** - split large interfaces into smaller ones

```go
// ✅ GOOD: Small, focused interfaces
type UserReader interface {
    FindByID(id string) (*User, error)
    FindByEmail(email string) (*User, error)
}

type UserWriter interface {
    Save(user *User) error
    Delete(id string) error
}

type UserValidator interface {
    Validate(user *User) error
}

// Clients depend only on what they need
type UserDisplayService struct {
    reader UserReader  // Only needs read operations
}

type UserCreationService struct {
    reader    UserReader
    writer    UserWriter
    validator UserValidator
}

// ❌ BAD: Fat interface forces unnecessary dependencies
type UserRepository interface {
    FindByID(id string) (*User, error)
    FindByEmail(email string) (*User, error)
    Save(user *User) error
    Delete(id string) error
    Validate(user *User) error
    SendEmail(user *User) error      // Not repository responsibility
    LogActivity(user *User) error    // Not repository responsibility
}
```

#### Dependency Inversion Principle (DIP)
- **Depend on abstractions** - use interfaces, not concrete types
- **Inject dependencies** - don't create dependencies internally
- **Inversion of control** - high-level modules don't depend on low-level modules

```go
// ✅ GOOD: Depends on abstractions, dependencies injected
type UserService struct {
    repository UserRepository    // Interface, not concrete type
    validator  UserValidator     // Interface, not concrete type
    notifier   NotificationSender // Interface, not concrete type
}

func NewUserService(repo UserRepository, validator UserValidator, notifier NotificationSender) *UserService {
    return &UserService{
        repository: repo,
        validator:  validator,
        notifier:   notifier,
    }
}

// ❌ BAD: Depends on concrete types, creates dependencies internally
type UserService struct {
    // Concrete types - hard to test and extend
}

func NewUserService() *UserService {
    return &UserService{
        // Creates dependencies internally - violates DIP
        repository: &PostgreSQLUserRepository{},
        validator:  &EmailValidator{},
        notifier:   &SMTPNotifier{},
    }
}
```

## Linter Configuration

The following linters are enabled and MUST pass:

### Core Linters
- `gofmt` - Standard Go formatting
- `goimports` - Import organization
- `govet` - Go's built-in static analysis
- `errcheck` - Unchecked error detection

### Style Linters
- `revive` - Configurable style checking
- `stylecheck` - Additional style checks
- `canonicalheader` - HTTP header format
- `godot` - Comment punctuation

### Performance Linters
- `perfsprint` - Performance optimizations
- `unconvert` - Unnecessary type conversions
- `unparam` - Unused parameters

### Security Linters
- `gosec` - Security vulnerability detection

### Quality Linters
- `dupl` - Duplicate code detection
- `gocritic` - Various code quality checks
- `misspell` - Spelling errors

## Running Style Checks

### Local Development

```bash
# Run all style checks
make lint

# Auto-fix formatting issues
make fmt

# Check specific files
golangci-lint run ./internal/...
```

### CI/CD Integration

All pull requests MUST pass:
1. `make lint` - Style and quality checks
2. `make test` - Unit tests
3. `make build` - Compilation check

## Exceptions and Overrides

### Linter Overrides

Use `//nolint` comments sparingly and ONLY with justification:

```go
// ✅ ACCEPTABLE: With clear justification
func legacyFunction() {
    //nolint:gosec // G104: Legacy code, error handling added in v2.0
    os.Setenv("LEGACY_VAR", "value")
}

// ❌ BAD: No justification
func badFunction() {
    //nolint:errcheck
    doSomething()
}
```

### Security Exceptions

Current security exceptions (use carefully):
- G104: Duplicate of errcheck (disabled to avoid double reporting)
- G115: Stdin file descriptor use (allowed for CLI tools)
- SHA1: Allowed ONLY for signature validation, not password hashing

## Migration Strategy

### Existing Code

- Apply style rules to ALL new code immediately
- Refactor existing code incrementally during feature work
- NO style-only commits unless part of larger refactoring

### New Features

- MUST follow all style rules from day one
- Code review MUST include style verification
- Automated checks prevent merge of non-compliant code

## References

These standards are based on:
- [Clean Code](https://www.amazon.com/Clean-Code-Handbook-Software-Craftsmanship/dp/0132350882) - Uncle Bob's foundational book
- [Clean Architecture](https://www.amazon.com/Clean-Architecture-Craftsmans-Software-Structure/dp/0134494164) - Uncle Bob's architecture principles
- [Effective Go](https://golang.org/doc/effective_go) - Official Go style guide
- [Google Go Style Guide](https://google.github.io/styleguide/go/) - Industry standard
- [Uber Go Style Guide](https://github.com/uber-go/guide/blob/master/style.md) - Comprehensive practices
- [Go Code Review Comments](https://github.com/golang/go/wiki/CodeReviewComments) - Common feedback patterns
- [Go Proverbs](https://go-proverbs.github.io/) - Design principles
- [SOLID Principles in Go](https://dave.cheney.net/2016/08/20/solid-go-design) - SOLID applied to Go

## Summary

**Uncle Bob's Core Principles**:
1. **Clean Code** - Code should be readable by humans
2. **Single Responsibility** - One reason to change
3. **Small Functions** - Maximum 20 lines, target 5-10
4. **Small Files** - Maximum 500 lines, target 200-300
5. **Meaningful Names** - Intention-revealing, searchable
6. **Comments Explain Why** - Not what the code does
7. **Error Handling** - Fail fast, provide context
8. **SOLID Design** - Maintainable, extensible architecture

**Quantitative Targets**:
- **≤20 lines** per function
- **≤500 lines** per file  
- **≤4 parameters** per function
- **≤2 levels** of indentation
- **100%** documentation for exported functions
- **10-20%** comment-to-code ratio

**Enforcement**:
- Automated via `make lint`
- Required for all PRs
- No exceptions without justification
- Style violations block merge
- Metrics tracked in code review