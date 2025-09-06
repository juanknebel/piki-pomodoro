# Piki Pomodoro Constitution

## Core Principles

### Language
- Always in English
- Always translate the input into English

### Development principle
- **All code must be written in English**: variable names, function names, struct names, constants, and any code identifiers
- **Comments and documentation must be in English**: including inline comments, function documentation, and README files
- **Error messages and log entries must be in English**: ensure consistency across all user-facing and internal messages
- **Database schema and field names must be in English**: maintain consistency across all data layers

### Naming Conventions
- Use **camelCase** for private variables and functions: `userService`, `calculateTotal()`
- Use **PascalCase** for public variables, functions, and types: `UserService`, `CalculateTotal()`
- Use **SCREAMING_SNAKE_CASE** for constants: `MAX_RETRY_ATTEMPTS`, `DEFAULT_TIMEOUT`
- Use descriptive names that clearly indicate purpose: `getUserByID` instead of `getUser`

### Architecture style
- Use DDD Domain Driven Development
- Follow this structure
```
/cmd                 # Application entry points
/internal            # Private application code
  /domain           # Domain layer (entities, value objects, domain services)
  /application      # Application layer (use cases, application services)
  /infrastructure   # Infrastructure layer (repositories, external services)
  /interfaces       # Interface layer (HTTP handlers, gRPC, CLI)
/pkg                # Public libraries
/configs            # Configuration files
/docs               # Documentation
/scripts            # Build and deployment scripts
```

#### Domain Layer Principles
- **Entities**: Represent core business objects with identity
- **Value Objects**: Immutable objects that describe characteristics
- **Domain Services**: Business logic that doesn't belong to entities
- **Repositories**: Interfaces for data persistence (implement in infrastructure)
- **Domain Events**: Capture important business events

#### Application Layer Principles
- **Use Cases**: Orchestrate business workflows
- **Application Services**: Coordinate between domain and infrastructure
- **DTOs**: Data Transfer Objects for external communication
- **Dependency Inversion**: Depend on interfaces, not implementations

### Logging standards

#### Json logging format
- **Use structured JSON logging** for all log entries
- **Required fields** in every log entry:
  ```json
  {
    "timestamp": "2024-01-15T10:30:00Z",
    "level": "info",
    "service": "user-service",
    "message": "User created successfully",
    "trace_id": "abc123def456",
    "span_id": "xyz789",
    "user_id": "user-12345"
  }
  ```

#### Log Levels
- **ERROR**: System errors, exceptions, failures that require immediate attention
- **WARN**: Potentially harmful situations, deprecated usage
- **INFO**: General informational messages about application flow
- **DEBUG**: Detailed information for debugging purposes (not in production)

#### Logging Implementation
- Use a structured logging library (e.g., `logrus`, `zap`, or `slog`)
- Include correlation IDs for request tracing
- Log business events and domain operations
- Never log sensitive information (passwords, tokens, personal data)

### Testing Standards

#### Unit Testing Requirements
- **Minimum 80% code coverage** for all packages
- **Test file naming**: `*_test.go` in the same package as the code being tested
- **Test function naming**: `TestFunctionName_Scenario_ExpectedBehavior`
  ```go
  func TestUserService_CreateUser_WithValidData_ShouldReturnUser(t *testing.T)
  func TestUserService_CreateUser_WithInvalidEmail_ShouldReturnError(t *testing.T)
  ```

#### Testing Structure
- **Arrange-Act-Assert pattern** for test organization
- **Table-driven tests** for multiple scenarios:
  ```go
  func TestCalculateDiscount(t *testing.T) {
      tests := []struct {
          name     string
          amount   float64
          expected float64
          wantErr  bool
      }{
          {"valid amount", 100.0, 10.0, false},
          {"zero amount", 0.0, 0.0, false},
          {"negative amount", -50.0, 0.0, true},
      }
      // ... test implementation
  }
  ```

#### Test Categories
- **Unit Tests**: Test individual components in isolation
- **Integration Tests**: Test component interactions
- **Contract Tests**: Test API contracts and interfaces
- **End-to-End Tests**: Test complete user workflows

#### Mocking and Dependencies
- Use interfaces for external dependencies
- Mock external services and databases in unit tests
- Use dependency injection for testability
- Prefer testify/mock or similar mocking libraries

## Documentation Standards

### Code Documentation
- **Every public function, method, and type must have documentation**
- **Follow Go documentation conventions**:
  ```go
  // UserService provides operations for user management.
  // It handles user creation, retrieval, and validation.
  type UserService struct {
      repo UserRepository
  }

  // CreateUser creates a new user with the provided data.
  // It validates the user data and returns an error if validation fails.
  // Returns the created user with generated ID and timestamps.
  func (s *UserService) CreateUser(ctx context.Context, userData CreateUserRequest) (*User, error) 
  {
      // implementation
  }
  ```

### API Documentation
- **Use OpenAPI/Swagger** for REST API documentation
- **Document all endpoints** with request/response examples
- **Include error response formats** and status codes
- **Maintain up-to-date documentation** with code changes

### README Requirements
- **Project overview and purpose**
- **Installation and setup instructions**
- **Configuration options and environment variables**
- **Usage examples and API endpoints**
- **Development workflow and contribution guidelines**

## Code Quality Standards

### Error Handling
- **Always handle errors explicitly** - never ignore them
- **Return meaningful error messages** with context
- **Use custom error types** for domain-specific errors
- **Wrap errors with context** using `fmt.Errorf` or `errors.Wrap`

### Performance Guidelines
- **Use context.Context** for request lifecycle management
- **Implement proper connection pooling** for databases
- **Use buffered channels** appropriately
- **Profile and benchmark** critical code paths

### Security Standards
- **Validate all inputs** at service boundaries
- **Use parameterized queries** to prevent SQL injection
- **Implement proper authentication and authorization**
- **Never log sensitive information**
- **Use HTTPS for all external communications**

## Development Workflow

### Git Workflow
- **Use conventional commits**: `feat:`, `fix:`, `docs:`, `test:`, `refactor:`
- **Create feature branches** from main: `feature/user-authentication`
- **Require pull request reviews** before merging
- **Run all tests** before merging to main

### Code Review Checklist
- [ ] Code follows naming conventions
- [ ] All functions have proper documentation
- [ ] Tests are included and passing
- [ ] Error handling is implemented
- [ ] Logging follows JSON format standards
- [ ] No sensitive information is logged or exposed

### Continuous Integration
- **Run tests on every pull request**
- **Check code coverage** and maintain minimum threshold
- **Run static analysis** (golint, go vet, gosec)
- **Build and test** in multiple Go versions

**Version**: 1.1.1 | **Ratified**: 2025-09-15 | **Last Amended**: 2025-09-15
