# ADR 008: Domain Service

## Context
Some business logic does not naturally fit within an entity or aggregate. We need a place for cross-entity rules without polluting entities.

## Decision
We will use Domain Services for complex business logic that cannot be attributed to a single entity. Services are part of domain layer, stateless, operate on aggregates/entities, and do not access infrastructure. They accept domain types and return domain types/errors. Repositories are avoided; entities are passed in by Application Service.

## Consequences
**Positive**
- Keeps entities focused.
- Reusable business rules.

**Negative**
- Risk of anemic domain if overused.
- Potential for service proliferation.

## Concrete Examples

```go
// Rough implementation placeholder for ADR-008-domain-service.md"
// See docs/adr/examples.md for a concrete sketch
```
