# ADR 033: Layer Violation Prevention

## Context
Layers have responsibilities.

## Decision
Avoid leaking layer concerns, e.g., parsing UUID in repo. Each layer only knows its own types.

## Consequences
Positive: Clean boundaries.
Negative: More mapping.

## Concrete Examples

```go
// Rough implementation placeholder for ADR-033-layer-violation.md"
// See docs/adr/examples.md for a concrete sketch
```
