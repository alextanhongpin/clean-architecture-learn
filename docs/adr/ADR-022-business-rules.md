# ADR 022: Business Rules vs Domain

## Context
Confusion between business rules and domain rules, and where to store them.

## Decision
Domain is general; business rules are specific. Business rules are applied to entities. Store rules as code, not DB scripts. E.g., Phone format is domain, supported country codes is business rule.

## Consequences
Positive: Clear separation.
Negative: Requires documentation.

## Concrete Examples

```go
// Rough implementation placeholder for ADR-022-business-rules.md"
// See docs/adr/examples.md for a concrete sketch
```
