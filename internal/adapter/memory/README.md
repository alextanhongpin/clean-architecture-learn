# Memory

## Overview

An in-process storage adapter that needs no database. It passes the same [tests](../storagetest/README.md) as the [Postgres adapter](../postgres/README.md). It serves both features: it stores users, events and notification results, and implements the storage interfaces declared in [`internal/usecase/accounts`](../../usecase/accounts/README.md) and [`internal/usecase/notifications`](../../usecase/notifications/README.md), which are imported as `accountsuc` and `notificationsuc`. It returns domain errors. Data is lost when the process stops.

## Interface

- `DB`: the database. The zero value is ready to use. `[memory.go:DB]`
  - `InTx(ctx, fn) error`: runs `fn` in a transaction. `[memory.go:DB.InTx]`
  - `ListUsers(ctx, after, limit) (accountsuc.UserPage, error)`: returns one page of users, or `accounts.ErrCursorUnknown` if no user has the ID `after`; implements `accountsuc.UserLister`. `[memory.go:DB.ListUsers]`
  - `Relay(ctx, handle) error`: passes outbox events and their IDs to `handle` until the outbox is empty or an error occurs. `[memory.go:DB.Relay]`
  - `FindNotification(ctx, id) (n, found, err)` and `SaveNotification(ctx, n) error`: the result for an event; implement `notificationsuc.Store`. `[memory.go:DB.FindNotification]` `[memory.go:DB.SaveNotification]`
- `Tx`: the data inside a transaction; implements `accountsuc.AccountStore`. Get one from `InTx`. `[memory.go:Tx]`
  - `CreateUser(ctx, user) error`: returns `accounts.ErrEmailTaken` if the email is in use. `[memory.go:Tx.CreateUser]`
  - `UserByID(ctx, id) (*accounts.User, error)`: returns `accounts.ErrUserNotFound` if no user has the ID. `[memory.go:Tx.UserByID]`
  - `UserByEmail(ctx, email) (*accounts.User, error)`: returns `accounts.ErrUserNotFound` if no user has the email. `[memory.go:Tx.UserByEmail]`
  - `UserByTokenHash(ctx, hash) (*accounts.User, error)`: returns `accounts.ErrUserNotFound` if no user has the hash. `[memory.go:Tx.UserByTokenHash]`
  - `UpdateUser(ctx, user) error`: replaces a user that was loaded or created in the same transaction. `[memory.go:Tx.UpdateUser]`
  - `AppendEvents(ctx, events...) error`: adds events to the outbox on commit. `[memory.go:Tx.AppendEvents]`

## Invariants

- User changes and events are committed together, and only if `fn` returns nil. `[memory.go:DB.InTx]`
- If a method of `Tx` returned an error and `fn` returns nil, `InTx` returns the first such error and stores nothing. `[memory.go:Tx.remember]`
- `UpdateUser` returns a plain error for a user that was not loaded or created in the same transaction. `[memory.go:Tx.UpdateUser]`
- Transactions run one at a time, so there are no conflicts and `fn` runs once. `fn` must not call methods on the same `DB`, or it deadlocks. `[memory.go:DB.InTx]`
- `DB` methods are safe for concurrent use. `Tx` has no locking of its own. `[memory.go:DB]` `[memory.go:Tx]`
- `CreateUser` enforces unique emails; `UpdateUser` does not check them. `[memory.go:Tx.CreateUser]` `[memory.go:Tx.UpdateUser]`
- `CreateUser` returns an error if the ID is already stored. It is not a domain error, so the API answers 500. `[memory.go:Tx.CreateUser]`
- `UserByTokenHash` with an empty hash finds nobody, because users without a token have an empty hash. `[memory.go:Tx.UserByTokenHash]`
- Event IDs start at 1, follow the order of commits and are never reused. An event that is delivered again keeps its ID. `[memory.go:DB.InTx]`
- `SaveNotification` returns a plain error if the event already has a result, and keeps the first one. `[memory.go:DB.SaveNotification]`
- Only the hash of a token reaches this package. `[memory.go:DB]`
- Do not keep a `Tx` after `fn` returns. After a commit it shares its map with the `DB`, so using it changes stored data without the lock. `[memory.go:DB.InTx]`
- `InTx` checks the context once, before `fn` runs. If the context is cancelled later and `fn` returns nil, the transaction still commits. `[memory.go:DB.InTx]`
- `Relay` does not check the context; it only passes it to `handle`. `[memory.go:DB.Relay]`
- `ListUsers` orders users by name, then ID, both byte by byte. `[memory.go:compareUsers]`
- `ListUsers` copies all users for each page, so its cost grows with the number of users, not the page size. `[memory.go:DB.ListUsers]`
- Users added while a client reads the pages do not repeat or hide others. This relies on users never being renamed or deleted. `[memory.go:DB.ListUsers]`
- `ListUsers` returns a plain error for a limit below 1, because that is a bug in the caller. It checks the context once, at the start. `[memory.go:DB.ListUsers]`
- `Relay` delivers events in order and removes each one only after `handle` succeeds. Delivery is at least once, so `handle` must be idempotent. `[memory.go:DB.Relay]`
- `handle` must not call `Relay` on the same `DB`, or it deadlocks. `[memory.go:DB.relayMu]`

## Side Effects

- Changes the users, outbox and notification results held in process memory. Results are never removed. There is no disk or network access in this package. `[memory.go:DB.InTx]` `[memory.go:DB.Relay]` `[memory.go:DB.SaveNotification]`
- `InTx` holds the database lock while `fn` runs, which blocks the other `DB` methods. `[memory.go:DB.mu]`
- `Relay` calls `handle` without the database lock, but holds a separate lock that blocks other `Relay` calls. `[memory.go:DB.relayMu]`

## Verification

From the repository root:

- Run: `go test ./internal/adapter/memory/...`. `TestStorage` runs the shared tests. The other tests cover only what is special about this adapter.
