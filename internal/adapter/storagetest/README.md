# Storagetest

## Overview

The tests that every storage adapter must pass. They use only the interfaces that the use cases declare, so they show whether one adapter can replace another. Only tests import this package.

## Interface

- `Storage`: one storage adapter, as `cmd/` would connect it: a unit of work, a user list, a notification store and a relay. `[storagetest.go:Storage]`
- `Run(t, open)`: runs every test. `open` must return an empty storage each time. `[storagetest.go:Run]`

## Invariants

- The tests cover rollback, the first store error, unique emails and IDs, lookups, updates from another transaction, saved fields, pages, event delivery and notification results. `[storagetest.go:Run]`
- Times are compared to the microsecond, which is what Postgres stores. `[storagetest.go:sameTime]`
- Transactions do not overlap here. Tests of overlapping transactions belong to the adapter that allows them. `[storagetest.go:Run]`

## Side Effects

- Writes users, events and results to the storage that `open` returns. `[storagetest.go:Run]`

## Verification

`TestStorage` in each storage adapter runs these tests. From the repository root:

- In memory: `go test -run TestStorage ./internal/adapter/memory`
- Postgres: `make test-postgres`
