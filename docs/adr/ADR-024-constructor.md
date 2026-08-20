# ADR 024: Constructor for Valid Objects

## Context
Objects should be created valid. Long constructors and validation duplication are problems.

## Decision
Use constructors to create always-valid objects. Share validation logic via separate functions. For Go, return errors from New. Consider Validate method with deferred validation where construction cannot be enforced.

## Consequences
Positive: Invariants enforced.
Negative: Boilerplate for many fields.

## Concrete Examples

```go
// Rough implementation placeholder for ADR-024-constructor.md"
// See docs/adr/examples.md for a concrete sketch
```
