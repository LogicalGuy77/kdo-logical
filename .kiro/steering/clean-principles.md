---
inclusion: always
---

# CLEAN Architecture Principles

This steering file enforces CLEAN architecture patterns as defined by Robert C. Martin. All code generation must adhere to these principles to ensure maintainability, testability, and independence from external concerns.

## The Dependency Rule

Dependencies MUST point inward toward higher-level policies. Outer layers can depend on inner layers, never the reverse.

Layer hierarchy (innermost to outermost):

1. **Entities** - Enterprise business rules, domain objects
2. **Use Cases** - Application-specific business rules
3. **Interface Adapters** - Controllers, presenters, gateways, repositories
4. **Frameworks & Drivers** - Web frameworks, databases, external services

### Enforcement

- Inner layers MUST NOT import from outer layers
- Use dependency injection to provide outer layer implementations to inner layers
- Define interfaces/ports in inner layers, implementations in outer layers

## Layer Responsibilities

### Entities Layer

- Contains enterprise-wide business rules and domain objects
- No dependencies on any other layer
- Pure business logic, no I/O operations
- Validate domain invariants within entity methods
- Encapsulate state and behavior that would exist regardless of application

### Use Cases Layer

- Contains application-specific business rules
- Orchestrates data flow between entities
- Defines input/output ports (interfaces for external dependencies)
- One use case per file, single responsibility
- Accepts simple data structures as input, returns simple data structures as output
- No knowledge of how input arrives or output is presented

### Interface Adapters Layer

- Converts data between use case format and external format
- Contains controllers, presenters, gateways, repository implementations
- Implements interfaces defined in use cases layer
- Handles serialization/deserialization
- Translates external requests into use case input
- Translates use case output into external responses

### Frameworks & Drivers Layer

- Contains framework-specific code (HTTP routers, database drivers, message queues)
- Glue code that wires everything together
- Application entry point and dependency injection setup
- Configuration loading
- This layer is where all the details live

## Directory Structure

Organize code by architectural layer. Do NOT organize by feature.

```
project/
├── src/
│   ├── entities/               # Entities layer - domain objects and business rules
│   ├── usecases/               # Use Cases layer - application logic
│   │   └── ports/              # Interfaces for external dependencies
│   └── adapters/               # Interface Adapters layer
│       ├── handlers/           # HTTP/gRPC/CLI handlers
│       ├── presenters/         # Response formatting
│       ├── repositories/       # Database implementations
│       └── clients/            # External service clients
├── main/                       # Entry points (Frameworks layer)
├── config/                     # Configuration loading
└── tests/                      # Test files (mirror src/ structure)
```

Layer-based organization enforces architectural boundaries through package/module structure. When imports are visible at the directory level, violations become obvious during code review.

## Testing Requirements

Each layer requires specific testing approaches:

### Entities

- Unit tests only, no mocks needed (no dependencies)
- Test all business rule edge cases
- Test domain invariant validation
- 100% coverage expected

### Use Cases

- Unit tests with mocked ports/interfaces
- Test business flow orchestration
- Test error handling and edge cases
- Verify correct port method calls

### Interface Adapters

- Integration tests against real dependencies where practical
- Test serialization/deserialization correctness
- Test data mapping between layers
- Use test containers or in-memory alternatives for databases

### End-to-End

- Test complete flows through all layers
- Verify system behavior from external interface

## Anti-Patterns to Avoid

### 1. Leaking Framework Types Into Inner Layers

- Don't pass HTTP request/response objects to use cases
- Don't return database-specific types from repositories
- Create boundary DTOs at each layer transition

### 2. Business Logic in Controllers

- Controllers only translate external requests to use case input
- All decisions happen in use cases or entities
- Controllers should be thin and boring

### 3. Entities Coupled to Infrastructure

- Keep entities pure, no database annotations or ORM decorators
- Use separate persistence models in adapters layer
- Map between domain entities and persistence models explicitly

### 4. Direct Infrastructure Calls in Use Cases

- Always access external systems through defined ports/interfaces
- Never import database drivers, HTTP clients, or SDKs in use cases
- Use cases should be testable without any infrastructure

### 5. Circular Dependencies

- If you need a reference from outer to inner, use interfaces
- Inner layers define contracts, outer layers fulfill them
- Dependencies flow one direction only: inward

### 6. Shared Mutable State

- Entities should be immutable or have controlled mutation
- Don't share entity instances across use case boundaries
- Return copies or new instances, not references to internal state

### 7. Anemic Domain Models

- Entities should contain behavior, not just data
- Business rules belong in entities, not spread across use cases
- If an entity is just a data container, reconsider the design

## Mandatory Practices

1. Every new feature MUST have a use case that orchestrates the flow
2. All external dependencies MUST be accessed through interfaces defined in the use cases layer
3. Entities MUST be framework-agnostic and contain only business logic
4. Tests MUST exist for each layer appropriate to that layer's responsibilities
5. Persistence models and API DTOs MUST be separate from domain entities
6. Dependency injection MUST be used to provide implementations to use cases
7. Use cases MUST NOT catch and swallow errors—propagate or handle explicitly
8. Interface adapters MUST handle all translation between external and internal representations