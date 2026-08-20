# ADR 017: Feature-Oriented Structure

## Context
Clean architecture guidelines are often over-engineered. Need a simple, reproducible structure that avoids deep nesting, excessive imports, and confusion.

## Decision
We will use feature-oriented architecture with flat vertical slices: feature folder contains controller, actions, store, entity. Actions are verbs with metrics. Store is a single repository facade for data sources.

## Consequences
Positive: Easy to understand, reproducible.
Negative: May blur domain boundaries for large systems.

## Concrete Examples

```go
// Rough implementation placeholder for ADR-017-feature-oriented-structure.md"
// See docs/adr/examples.md for a concrete sketch
```
