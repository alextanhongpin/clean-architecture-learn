# ADR 037: Domain Model vs Entity

## Context
Confusion between model and entity.

## Decision
Entity mimics DB table. Domain model is behavior-rich, no DB tags. Domain methods should not depend on external input. Use domain services for side effects.

## Consequences
Positive: Clean domain.
Negative: Mapping.

## Concrete Examples

```go
// Rough implementation placeholder for ADR-037-domain-model.md"
// See docs/adr/examples.md for a concrete sketch
```
