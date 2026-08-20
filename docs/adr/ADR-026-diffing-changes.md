# ADR 026: Diffing Changes for Partial Updates

## Context
ORM partial updates need manual queries.

## Decision
Use diffing libraries to compute changes and apply partial updates. Alternative is DB triggers.

## Consequences
Positive: Precise updates.
Negative: Complexity.

## Concrete Examples

```go
// Rough implementation placeholder for ADR-026-diffing-changes.md"
// See docs/adr/examples.md for a concrete sketch
```
