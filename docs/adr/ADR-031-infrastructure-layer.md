# ADR 031: Infrastructure Layer

## Context
Need to abstract technical concerns.

## Decision
Infrastructure layer implements domain interfaces, contains adapters for DB, messaging, etc. Repository implementations live here.

## Consequences
Positive: Dependency inversion.
Negative: Mapping overhead.

## Concrete Examples

```go
// Rough implementation placeholder for ADR-031-infrastructure-layer.md"
// See docs/adr/examples.md for a concrete sketch
```
