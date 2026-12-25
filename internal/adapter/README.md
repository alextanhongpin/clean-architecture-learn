# Adapter

## Overview

Groups the packages that connect the use cases to infrastructure. Each adapter implements interfaces declared under `internal/usecase`. There is one today: in-memory storage.

## Subdirectories & Boundaries

- memory: [`./memory/README.md`](./memory/README.md) - In-process storage with transactions, a user listing and an event outbox.
