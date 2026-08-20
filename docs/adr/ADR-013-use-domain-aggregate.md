# ADR 013: Use Domain Aggregate for Business Logic

## Context
Domain logic sometimes leaks into repository layer via computations on query results. Need guidance to keep logic in domain.

## Decision
We will keep business logic in domain aggregates/services. Repositories may perform aggregations for reads, but results should be mapped to domain objects/value objects before applying rules. Domain model methods should not depend on external data.

## Consequences
**Positive**
- Clear separation.
- Testable domain.

**Negative**
- Extra mapping steps.

## Concrete Examples

```go
// Rough implementation placeholder for ADR-013-use-domain-aggregate.md"
// See docs/adr/examples.md for a concrete sketch
```
