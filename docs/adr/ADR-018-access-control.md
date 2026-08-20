# ADR 018: Access Control Interface

## Context
Applications need to restrict access to resources/operations based on actor, operation, resource. Access control is not core domain.

## Decision
We will define `AccessControl` interface with `Allow(actor, op, resource) (bool, reason)`. Implement centrally outside domain.

## Consequences
Positive: Clear contract, reusable.
Negative: Risk of leaking policy into domain.

## Concrete Examples

```go
// Rough implementation placeholder for ADR-018-access-control.md"
// See docs/adr/examples.md for a concrete sketch
```
