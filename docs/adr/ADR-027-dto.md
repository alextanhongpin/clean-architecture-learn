# ADR 027: Data Transfer Object

## Context
Need contracts between layers without leaking domain.

## Decision
Use DTOs as plain data structures without business logic. Factories map DTO <-> Entity. Input DTOs per use case, output DTOs may be shared.

## Consequences
Positive: Decoupling.
Negative: Mapping overhead.

## Concrete Examples

```go
// Rough implementation placeholder for ADR-027-dto.md"
// See docs/adr/examples.md for a concrete sketch
```
