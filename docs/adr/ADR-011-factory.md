# ADR 011: Factory for Entity Construction

## Context
Constructing aggregates with invariants requires more than simple struct literals. Need a pattern for creation and reconstitution.

## Decision
We will use Factories to construct entities/aggregates in valid state. Factories belong to domain layer, handle complex initialization, and can also reconstitute from external sources. Use builders for testing data.

## Consequences
**Positive**
- Centralized validation.
- Avoid invalid objects.

**Negative**
- Additional abstraction.

## Concrete Examples

```go
// Rough implementation placeholder for ADR-011-factory.md"
// See docs/adr/examples.md for a concrete sketch
```
