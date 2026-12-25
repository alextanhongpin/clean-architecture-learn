# Adapter

## Overview

Groups the packages that connect the use cases to infrastructure. Each adapter implements interfaces declared under `internal/usecase`. There are two: in-memory storage and mail.

## Subdirectories & Boundaries

- mail: [`./mail/README.md`](./mail/README.md) - Prints mail, in place of a provider.
- memory: [`./memory/README.md`](./memory/README.md) - In-process storage with transactions, a user listing, an event outbox and notification results. It serves both features.
