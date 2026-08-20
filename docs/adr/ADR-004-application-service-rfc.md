# ADR 004: Application Service RFC

## Context
Same as ADR 003, but formalized as RFC for review. Need documented responsibilities, design principles and validation strategies for Application Services.

## Decision
We will adopt the responsibilities and patterns described in the RFC:
- Orchestrate use cases: fetch entities, execute domain logic, persist changes.
- Adapter integration for external systems.
- Transaction management via Unit of Work.
- Use DTOs in/out, avoid exposing domain entities.
- Dependency injection for loose coupling.
- Centralized error handling with meaningful messages.

## Consequences
**Positive**
- Consistent service design across team.
- Clear contract for testing unit and integration.

**Negative**
- Requires discipline to keep services thin.
- DTO mapping overhead.

## Concrete Examples

```go
// Rough implementation placeholder for ADR-004-application-service-rfc.md"
// See docs/adr/examples.md for a concrete sketch
```
