# ADR 021: Authorization Placement

## Context
Authorization concerns where to enforce.

## Decision
Authorization belongs to outermost layer, controller level. JWT generation/validation is external to application service, passed via DTO.

## Consequences
Positive: Clean domain.
Negative: Domain-specific access may need extra checks.

## Concrete Examples

```go
// Rough implementation placeholder for ADR-021-authorization-layer.md"
// See docs/adr/examples.md for a concrete sketch
```
