# Adapter

## Overview

Groups the packages that connect the use cases to infrastructure. Each adapter implements interfaces declared under `internal/usecase`. There are two for storage, in memory and in Postgres, and one for mail.

## Subdirectories & Boundaries

- mail: [`./mail/README.md`](./mail/README.md) - Prints mail, in place of a provider.
- memory: [`./memory/README.md`](./memory/README.md) - In-process storage with transactions, a user listing, an event outbox and notification results. It serves both features.
- postgres: [`./postgres/README.md`](./postgres/README.md) - The same storage in a Postgres database. The only package that may import the driver.
- storagetest: [`./storagetest/README.md`](./storagetest/README.md) - The tests that both storage adapters must pass.
