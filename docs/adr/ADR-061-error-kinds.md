# ADR 061: Errors have a kind and a specific value

Status: accepted. Replaces 033 (part), 052 (part).

## Context

The controller needs few categories, while the domain needs precise errors.

## Decision

Specific domain errors wrap a kind with `%w`. Several are combined with `errors.Join`. Adapters translate into them, and the controller maps kinds to status codes. Unknown errors are logged and hidden.

## Consequences

New errors need no controller change. Every new kind does.

Details: [Errors](../errors.md)
