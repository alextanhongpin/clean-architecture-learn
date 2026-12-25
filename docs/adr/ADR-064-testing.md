# ADR 064: Test through real code, fake only the edges

Status: accepted. Replaces 043, 046.

## Context

Mocking each layer creates tests that check calls instead of behaviour.

## Decision

Test the domain directly, use cases with an in-memory adapter and a controlled clock, adapters against the real database, and controllers with a stub. `testing/synctest` covers concurrency.

## Consequences

Refactoring breaks fewer tests. The in-memory adapter is code to maintain. In the example it is [the only storage adapter](../architecture.md#what-the-example-simplifies), so no test uses a real database.

Details: [Testing](../testing.md)
