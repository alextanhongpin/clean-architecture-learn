# ADR 020: API Filtering

## Context
Generic filter endpoints expose all fields and are hard to evolve.

## Decision
We will avoid generic filter endpoints. Provide specific endpoints per use case. Do not expose all fields publicly.

## Consequences
Positive: Stable API.
Negative: More endpoints to maintain.

## Concrete Examples

```go
// Rough implementation placeholder for ADR-020-api-filtering.md"
// See docs/adr/examples.md for a concrete sketch
```
