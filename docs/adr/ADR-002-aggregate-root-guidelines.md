# ADR 002: Aggregate Root Guidelines

## Context
The team has debated practical rules for aggregate design. Concerns include returning aggregates vs entities from repositories, size of aggregates, construction, and error handling. Need explicit guidelines to avoid inconsistent implementations.

## Decision
We will adopt the following guidelines:
- Aggregate root is a collection of entities; individual entities can also be aggregate roots.
- Repositories return aggregates for writes to validate invariants, and may return individual entities or projections for reads.
- Aggregate root is responsible for constructing and managing owned child entities.
- Keep aggregates small; reference associations by identity, not by loading full objects.
- Child entities lifecycle is tied to parent; deletion cascades.
- Aggregate methods can return errors for richer failure information rather than simple booleans.

## Consequences
**Positive**
- Clear contract for repository usage and read/write separation.
- Prevents N+1 and large graph loading.
- Errors provide actionable feedback.

**Negative**
- Requires discipline to keep aggregates bounded.
- Mapping between read models and aggregates adds complexity.

## Concrete Examples

```go
// Rough implementation placeholder for ADR-002-aggregate-root-guidelines.md"
// See docs/adr/examples.md for a concrete sketch
```
