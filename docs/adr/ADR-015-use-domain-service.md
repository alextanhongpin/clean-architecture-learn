# ADR 015: Use Domain Service

## Context
Need guidance on when to use domain services and how to model them in Go.

## Decision
We will model domain services as pure functions or stateless structs. They call domain model methods and return specific errors. Dependencies like time/random are injected via functions for testability. Services do not persist.

## Consequences
**Positive**
- Testable business rules.
- Clear naming.

**Negative**
- May increase number of functions.

## Concrete Examples

```go
// Rough implementation placeholder for ADR-015-use-domain-service.md"
// See docs/adr/examples.md for a concrete sketch
```
