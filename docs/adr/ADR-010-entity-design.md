# ADR 010: Entity Design

## Context
Entities need clear responsibilities for validation, construction, immutability, and separation from persistence concerns.

## Decision
We will model entities as database-free domain objects with private fields and getters, constructed in valid state via factories/builders. Mutations via withers, not individual setters. Entities contain primary business logic, do not perform IO. Application services do not return entities, only DTOs. Validation belongs in entity unless it requires external data, in which case use domain service.

## Consequences
**Positive**
- Invariants enforced.
- Clear boundary from infrastructure.

**Negative**
- More boilerplate in Go.
- Builder pattern adds complexity.

## Concrete Examples

```go
// Rough implementation placeholder for ADR-010-entity-design.md"
// See docs/adr/examples.md for a concrete sketch
```
