# ADR 023: Collection vs Aggregate

## Context
Collections are often confused with aggregates.

## Decision
Collection is a list of entities with constraints, e.g., set, map. Aggregate is a consistency boundary. Use collections for grouping, aggregates for invariants.

## Consequences
Positive: Clear modeling.
Negative: Need discipline.

## Concrete Examples

```go
// Rough implementation placeholder for ADR-023-collection.md"
// See docs/adr/examples.md for a concrete sketch
```
