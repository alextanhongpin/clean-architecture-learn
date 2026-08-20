# ADR 014: Domain Separation

## Context
Unclear where to place logic between domain model, domain service, and aggregate.

## Decision
We will separate:
- Domain Model: single entity loaded from DB, no associations except FK refs, methods without args.
- Domain Aggregate: multiple models with invariants.
- Domain Service: external dependencies, side effects, or cross-aggregate logic.

## Consequences
**Positive**
- Clear responsibilities.

**Negative**
- Requires discipline.

## Concrete Examples

```go
// Rough implementation placeholder for ADR-014-use-domain-separation.md"
// See docs/adr/examples.md for a concrete sketch
```
