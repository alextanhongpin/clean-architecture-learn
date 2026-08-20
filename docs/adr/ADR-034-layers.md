# ADR 034: Layers in Clean Architecture

## Context
Need clear layer separation.

## Decision
Layers are namespaced modules. Use separate packages for repository, usecase. Avoid same package mixing. Consider vertical slicing to reduce type conversion.

## Consequences
Positive: Clear dependencies.
Negative: Mapping cost.

## Concrete Examples

```go
// Rough implementation placeholder for ADR-034-layers.md"
// See docs/adr/examples.md for a concrete sketch
```
