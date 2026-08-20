# ADR 005: Application Service Detailed Design

## Context
Application Service details need clarification for Go implementation: relationship to controller, DTO usage, error handling, and when services can update multiple entities.

## Decision
We will define Application Service as:
- Glue code between controllers and domain. Controller is primary adapter, not service.
- Accepts/returns DTOs/request-response objects, not domain entities.
- Handles application workflow, input validation at presentation, domain validation via services.
- Updates multiple entities only if within same aggregate; otherwise publish domain events.
- Errors are part of response, e.g., dedicated error per use case.
- Simple flow; complex flow indicates domain logic leakage.

## Consequences
**Positive**
- Clear boundary prevents domain leakage.
- Immutable outputs protect domain model.
- Error modeling improves API clarity.

**Negative**
- More mapping code.
- Potential for service layer to become procedural if not watched.

## Concrete Examples

```go
// Rough implementation placeholder for ADR-005-application-service-detailed.md"
// See docs/adr/examples.md for a concrete sketch
```
