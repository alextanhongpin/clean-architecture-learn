# ADR 059: One storage adapter per data source

Status: accepted. Replaces 012, 026, 033.

## Context

One repository per table leads to use cases with many dependencies and transactions that span them.

## Decision

Use one struct per data source. It maps rows to domain types and database errors to domain errors. Uniqueness is left to the database. Partial updates have specific names.

## Consequences

Construction is simple. The struct can grow large, so split it into files. The example has two storage adapters, for Postgres and in memory. They pass the [same tests](../testing.md#storage-tests), so that one can replace the other. The in-memory adapter [checks uniqueness itself](../architecture.md#what-the-example-simplifies).

Details: [Repositories](../repository.md)
