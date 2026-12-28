# Postgres

## Overview

The storage adapter for a Postgres database. It serves both features, and implements the storage interfaces declared in [`internal/usecase/accounts`](../../usecase/accounts/README.md) and [`internal/usecase/notifications`](../../usecase/notifications/README.md). It passes the same [tests](../storagetest/README.md) as the [in-memory adapter](../memory/README.md). `cmd/server` uses it when `DATABASE_URL` is set. It is the only package that may import `github.com/lib/pq`.

## Subdirectories & Boundaries

- pgtest: [`./pgtest/README.md`](./pgtest/README.md) - Helpers for tests that need a database.

## Interface

- `Open(ctx, databaseURL) (*DB, error)`: connects and creates missing tables. `[postgres.go:Open]` `[schema.sql:users]`
- `DB`: a pool of connections, safe for concurrent use. `[postgres.go:DB]`
  - `Ping(ctx) error`: returns an error if the database cannot be reached. `[postgres.go:DB.Ping]`
  - `Close() error`: closes all connections. `[postgres.go:DB.Close]`
  - `InTx(ctx, fn) error`: runs `fn` in a transaction, and again after a version conflict. `[postgres.go:DB.InTx]`
  - `ListUsers(ctx, after, limit) (accountsuc.UserPage, error)`: returns one page of users; implements `accountsuc.UserLister`. `[accounts.go:DB.ListUsers]`
  - `Relay(ctx, handle) error`: passes outbox events and their IDs to `handle` until the outbox is empty or an error occurs. `[outbox.go:DB.Relay]`
  - `FindNotification` and `SaveNotification`: the result for an event; implement `notificationsuc.Store`. `[notifications.go:DB.FindNotification]` `[notifications.go:DB.SaveNotification]`
- `Tx`: one run of a transaction; implements `accountsuc.AccountStore`. Get one from `InTx`. `[postgres.go:Tx]` `[accounts.go:Tx.CreateUser]` `[accounts.go:Tx.UserByID]` `[accounts.go:Tx.UserByEmail]` `[accounts.go:Tx.UserByTokenHash]` `[accounts.go:Tx.UpdateUser]` `[outbox.go:Tx.AppendEvents]`
- `RelayLockKey`: the SQL expression for the key of the relay lock. `[outbox.go:RelayLockKey]`

## Invariants

Transactions ([ADR 066](../../../docs/adr/ADR-066-version-check.md)):

- `UpdateUser` changes a row only if it still has the version that the transaction saw first. Otherwise `InTx` rolls back and runs `fn` again: five runs in total, 10 to 50 ms apart. The version never leaves this package. `[accounts.go:Tx.UpdateUser]` `[postgres.go:maxRuns]`
- After five conflicts, `InTx` returns an error without a domain kind, so the API answers 500. `[postgres.go:DB.InTx]`
- `UpdateUser` rejects a user that was not loaded or created in the same transaction. `[accounts.go:Tx.UpdateUser]`
- If a method of `Tx` returned an error and `fn` returns nil, `InTx` returns the first such error and stores nothing. `[postgres.go:Tx.remember]`
- A violation of `users_email_key` becomes `accounts.ErrEmailTaken`. Any other violation is a plain error. `[postgres.go:violates]` `[accounts.go:userError]`

Relay:

- Only one `Relay` works on an outbox at a time, also across processes. While another one does, `Relay` returns nil without delivering. The lock belongs to a connection, so Postgres releases it when the connection is lost. `[outbox.go:DB.Relay]`
- Each step delivers the committed event with the lowest ID. An event that commits late can come after one with a higher ID, so order is only guaranteed for events of one user. `[outbox.go:DB.Relay]`
- IDs can have gaps, because a transaction that is rolled back uses them up. `[schema.sql:outbox]`
- An event of an unknown type is an error that names the event ID. It stays first and blocks the queue. This also happens to an older server that shares the database, so update every server before the first event of a new type is stored. `[outbox.go:decodeEvent]`
- `handle` uses other connections than the relay, so the pool must allow at least two. `[outbox.go:DB.Relay]`

Storage:

- "No token" and "not confirmed" are zero values in Go and NULL in the database. `[accounts.go:nullHash]` `[accounts.go:nullTime]`
- Times are stored to the microsecond and returned in UTC. `[accounts.go:Tx.loadUser]`
- Names and IDs are compared byte by byte, through `COLLATE "C"`. `[schema.sql:users]`
- `Open` does not change tables that exist. After a change to the schema or to a stored event, create the database again. A new type of event needs no change to the database. `TestStoredFormOfEvents` checks that stored events can still be read. `[postgres.go:Open]`
- Servers that start at the same time create the tables one after the other. `[postgres.go:schemaLock]`
- An error from `Open` does not repeat the URL, which may contain a password. For a URL that cannot be read, it does not give the cause either, because the driver's message repeats parts of the URL. `[postgres.go:Open]`
- A new connection gets 5 seconds, unless the URL sets `connect_timeout`. The driver ignores the context while it logs in. `[postgres.go:connectTimeout]`
- If the context ends while a statement runs, the driver returns its own error, which does not match `context.Canceled`. `Relay` makes such an error match, so that a shutdown can be told apart from a failure. Other methods return it as it is. `[postgres.go:contextError]` `[outbox.go:DB.Relay]`

## Side Effects

- Creates tables, and reads and writes `users`, `outbox` and `notifications`. Results are never removed. `[postgres.go:Open]` `[schema.sql:notifications]`
- Takes a Postgres advisory lock while it relays, and another one while it creates tables. `[outbox.go:RelayLockKey]` `[postgres.go:schemaLock]`

## Verification

From the repository root:

- With Docker: `make test-postgres`
- With your own database: `TEST_DATABASE_URL=postgres://... go test ./internal/adapter/postgres`. Without the variable, the tests that need a database are skipped.
