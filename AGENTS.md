# AGENTS.md - Microservice Chassis

Guidelines for AI agents working in this Go microservice chassis repository.

## Build Commands

```bash
# Build the project
go build ./...

# Run all tests
go test ./...

# Run tests with verbose output
go test -v ./...

# Run tests with coverage
go test -cover ./...

# Run tests for a specific package
go test ./path/to/package

# Run a single test function
go test -v -run TestFunctionName ./path/to/package

# Run benchmarks
go test -bench=. ./...

# Format code, tidy dependencies, vet
go fmt ./... && go mod tidy && go vet ./...
```

## Code Style Guidelines

### General Principles
- Write clear, readable, maintainable code
- Keep functions small and focused (single responsibility)
- Avoid premature optimization; prefer clean code first

### Go Conventions

#### Naming Conventions
| Element | Convention | Example |
|---------|------------|---------|
| Packages | lowercase, no underscores | `handler`, `metrics` |
| Variables | camelCase | `userService`, `maxRetries` |
| Constants | camelCase or CamelCase | `maxConnections`, `DefaultPort` |
| Functions | PascalCase exported, camelCase unexported | `ProcessRequest`, `calculateSum` |
| Interfaces | PascalCase, often with `-er` suffix | `Reader`, `Handler` |
| Errors | variables named `err`, types prefixed with `Err` | `err`, `ErrNotFound` |
| Files | lowercase with underscores | `user_service.go`, `user_service_test.go` |

#### Error Handling
```go
// Prefer explicit error handling
if err != nil {
    return fmt.Errorf("operation failed: %w", err)
}

// Use sentinel errors for known conditions
var ErrNotFound = errors.New("resource not found")

// Return early on errors
if err != nil {
    return err
}
doSomethingElse()
```

#### Imports
- Group imports: stdlib, external, internal
- Use `goimports` to manage automatically
- Avoid wildcard imports
```go
import (
    // Standard library
    "context"
    "fmt"
    // External packages
    "github.com/pkg/errors"
    // Internal packages
    "github.com/org/microservice-chassis/internal/handler"
)
```

#### Context
- Pass `context.Context` as first parameter to functions that may timeout or be cancelled
- Use `context.Background()` only at the top level
- Never store context in structs

#### Dependency Injection
- Prefer constructor injection for dependencies
- Use interfaces for dependencies to enable testing
```go
type UserRepository interface {
    GetByID(ctx context.Context, id string) (*User, error)
}

type Service struct {
    repo UserRepository
}

func NewService(repo UserRepository) *Service {
    return &Service{repo: repo}
}
```

### Project Structure
```
microservice-chassis/
├── cmd/                    # Application entry points
├── internal/               # Private application code
│   ├── handler/            # HTTP/gRPC handlers
│   ├── middleware/         # HTTP/gRPC middleware
│   ├── service/            # Business logic
│   ├── repository/         # Data access layer
│   └── model/              # Domain models
├── pkg/                    # Public packages (importable by others)
├── config/                 # Configuration files
├── api/                    # OpenAPI/Proto definitions
├── Makefile
├── go.mod
└── go.sum
```

## Testing Guidelines

### Test Structure
```go
func TestService_ProcessRequest(t *testing.T) {
    // Arrange: set up test data and mocks
    mockRepo := &MockRepository{}
    svc := NewService(mockRepo)
    
    // Act: call the function under test
    result, err := svc.ProcessRequest(context.Background(), "test-input")
    
    // Assert: verify the results
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if result != "expected-output" {
        t.Errorf("got %q, want %q", result, "expected-output")
    }
}
```

### Test Naming
- Use `Test<FunctionName>` for test functions
- Use descriptive subtest names: `t.Run("handles timeout", ...)`
- Group related tests with table-driven tests
- Test files use `_test.go` suffix, in same package as code they test

## Configuration
- Use environment variables for configuration
- Prefer YAML/TOML files over JSON for config
- Use sensible defaults with environment variable overrides
- Never commit secrets to version control

## Logging
- Use structured logging (JSON format in production)
- Include correlation IDs in logs
- Log at appropriate levels: Debug, Info, Warn, Error
- Never log sensitive data (passwords, tokens, PII)

## Documentation
- Document public APIs with Go doc comments
- Include examples for complex functions
- Keep README updated with setup instructions

## Git Workflow
- Write meaningful commit messages (conventional commits recommended)
- Create PRs for all changes
- Ensure tests pass before merging
