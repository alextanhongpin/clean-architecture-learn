# ADR 009: Domain Strategy

## Context
We need clarity on subdomain classification and when domain modeling adds value versus overhead.

## Decision
We will classify subdomains as Core, Supporting, and Generic. Core domains receive full DDD investment. Supporting domains get moderate modeling. Generic domains are bought/off-the-shelf. Domain models are used to encapsulate reusable business rules; if used only once, consider pure functions.

## Consequences
**Positive**
- Focus investment where value is highest.
- Avoid over-engineering generic areas.

**Negative**
- Classification requires ongoing judgment.

## Concrete Examples

```go
// Rough implementation placeholder for ADR-009-domain-strategy.md"
// See docs/adr/examples.md for a concrete sketch
```
