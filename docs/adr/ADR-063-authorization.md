# ADR 063: Authorize at the edge, check ownership with the data

Status: accepted. Replaces 018, 021, 029, 050.

## Context

Roles are known from the request, but ownership is only known from the data.

## Decision

Controllers authenticate and check roles. Use cases or queries check ownership and tenancy. The domain does not know about tokens. The example has no authentication.

## Consequences

The domain stays free of access rules. There are two places to review.

Details: [Controllers](../controller.md#authorization)
