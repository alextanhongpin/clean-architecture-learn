# ADR 058: Use cases own the transaction

Status: accepted, corrected on 2026-12-25. Replaces 003, 004, 005, 048.

## Context

Someone must decide which steps succeed or fail together. A repository method that starts its own transaction cannot be combined with another.

## Decision

Related operations share one struct. The transaction is a function type whose callback receives a store bound to it. Operations without rules may be a single query.

The callback has three duties. It returns every error that the store returns. It updates only a user that it loaded or created itself. It is safe to run again.

**Correction, 2026-12-25:** this record used to leave out these duties. A Postgres adapter showed that they are needed: Postgres refuses to commit after a failed statement, and [ADR 066](ADR-066-version-check.md) runs a callback again after a conflict. A use case still does not know how the transaction works, but it must keep to this contract.

## Consequences

The scope is visible in the code, and rollback cannot be forgotten. Both storage adapters refuse to commit after a store error, so breaking the first duty fails in tests without a database. `cmd/` needs a small closure, because Go function types are invariant.

Details: [Use cases](../usecase.md#transactions)
