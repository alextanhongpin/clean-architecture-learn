# ADR 003: Application Service Layer

## Context
Domain logic must be isolated from external concerns. We need a layer that orchestrates use cases without containing business rules, and integrates adapters such as repositories, messaging and auth.

## Decision
We will introduce an Application Service / Use Case Layer. It orchestrates fetching entities via repositories, invokes domain services for business logic, manages transactions, and persists changes. It does not contain business logic. Input validation happens in presentation layer; domain validation is delegated to domain services.

## Consequences
**Positive**
- Clean separation between application workflow and domain model.
- Transaction boundaries are explicit.
- Testable orchestration with mocked dependencies.

**Negative**
- Risk of anemic domain if services accumulate logic.
- Additional layer adds indirection for simple CRUD.

## Concrete Examples

```go
// Rough implementation placeholder for ADR-003-application-service.md"
// See docs/adr/examples.md for a concrete sketch
```
