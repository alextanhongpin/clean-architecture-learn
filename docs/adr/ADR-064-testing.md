# ADR 064: Test through real code, fake only the edges

Status: accepted. Replaces 043, 046.

## Context

Mocking each layer creates tests that check calls instead of behaviour.

## Decision

Test the domain directly, use cases with an in-memory adapter and a controlled clock, adapters against the real database, and controllers with a stub. `testing/synctest` covers concurrency.

## Consequences

Refactoring breaks fewer tests. The in-memory adapter is code to maintain, and it could drift from the Postgres adapter. Both therefore run the [same storage tests](../testing.md#storage-tests). The tests of the Postgres adapter use a real database, and are skipped when there is none. `make test-postgres` runs them.

Details: [Testing](../testing.md)
