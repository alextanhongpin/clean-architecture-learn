# ADR 058: Use cases own the transaction

Status: accepted. Replaces 003, 004, 005, 048.

## Context

Someone must decide which steps succeed or fail together. A repository method that starts its own transaction cannot be combined with another.

## Decision

Related operations share one struct. The transaction is a function type whose callback receives a store bound to it. Operations without rules may be a single query.

## Consequences

The scope is visible in the code, and rollback cannot be forgotten. `cmd/` needs a small closure, because Go function types are invariant.

Details: [Use cases](../usecase.md#transactions)
