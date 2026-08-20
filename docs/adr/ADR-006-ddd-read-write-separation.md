# ADR 006: Separate Read from Mutation in DDD

## Context
Many systems conflate read and write paths. Admin APIs often CRUD directly, and read operations pull full aggregates unnecessarily, leading to performance and complexity issues.

## Decision
We will separate read and mutation paths.
- Mutations go through domain model and aggregates with full invariants.
- Reads use optimized projections / repository queries, often direct from store without domain layers.
- Admin CRUD APIs are treated as separate, not DDD.

## Consequences
**Positive**
- Performance gains for read-heavy workloads.
- Simpler queries.

**Negative**
- Dual model maintenance.
- Risk of stale reads if not managed.

## Concrete Examples

```go
// Rough implementation placeholder for ADR-006-ddd-read-write-separation.md"
// See docs/adr/examples.md for a concrete sketch
```
