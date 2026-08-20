# ADR 016: Value Object

## Context
Primitive obsession leads to scattered validation. Need a way to model domain concepts without identity.

## Decision
We will use Value Objects for concepts without identity, e.g., Email, Money, Quantity. Value Objects are immutable, comparable by value, validated on creation, and contain logic. In Go, use type aliases or structs with constructors. Distinguish from DTOs.

## Consequences
**Positive**
- Rich domain model.
- Validation centralized.

**Negative**
- More types.
- Serialization considerations.

## Concrete Examples

```go
// Rough implementation placeholder for ADR-016-value-object.md"
// See docs/adr/examples.md for a concrete sketch
```
