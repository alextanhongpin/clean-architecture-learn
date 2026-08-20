# ADR 012: Repository Pattern

## Context
Persistence should be decoupled from domain. Need clear contract for fetching and saving aggregates.

## Decision
We will define repository interfaces in domain layer, implementations in infrastructure. Repositories are aggregate-specific, not table-specific. Input/output is domain entity. Repositories have no business logic. Partial updates allowed for performance. Transactions started at Application Service.

## Consequences
**Positive**
- Decoupling persistence.
- Testability.

**Negative**
- Mapping overhead between DB and domain.
- Partial updates risk invariant violation.

## Concrete Examples

```go
// Rough implementation placeholder for ADR-012-repository.md"
// See docs/adr/examples.md for a concrete sketch
```
