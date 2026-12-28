# server

## Overview
Runs the example API. It is the composition root: the only place that knows
every layer and every feature, and connects them. It passes events from Accounts
to Notifications ([ADR 065](../../docs/adr/ADR-065-events-between-features.md)). It stores data in
Postgres when `DATABASE_URL` is set. Otherwise it uses memory, and all data is
lost when the process stops.

## Interface
- Command: `go run ./cmd/server`. `[main.go:main]`
- `ADDR` environment variable: listen address, `localhost:8080` by default. `[main.go:main]` `[main.go:run]`
- `DATABASE_URL` environment variable: a Postgres database, such as `postgres://user:password@host:5432/name`. If it is empty or not set, data is kept in memory. `[main.go:main]` `[main.go:openStorage]`
- `SIGINT` (Ctrl+C) and `SIGTERM` start a graceful shutdown. `[main.go:main]`
- Exits with code 1 if the server cannot run or shutdown fails. `[main.go:main]`
- HTTP routes are defined in the [controller package](../../internal/controller/README.md), not here. `[main.go:run]`

## Invariants
- The storage transaction is adapted to the use case port by an `inTx` closure for each storage adapter, so the use cases do not import the adapters. `[main.go:memoryStorage]` `[main.go:postgresStorage]`
- If the database cannot be reached within 10 seconds, the server exits with an error before it logs `listening`. It never falls back to memory. `[main.go:openStorage]`
- The database URL and its password are never logged. `[main.go:config]`
- Shutdown waits up to 10 seconds in total for open requests and the relay, and only then closes the database. If they take longer, the server exits with an error. `[main.go:run]`
- Shutdown cancels a delivery that is running. Undelivered events stay in Postgres for the next start, and are lost in memory. If the mail was already sent but its result was not recorded, the next start sends a second one. `[main.go:run]`
- Request headers must arrive within 5 seconds, and the whole request within 10. A connection without a request is closed after 10 seconds. `[main.go:readTimeout]`
- The handler from `connect` must cover every `accounts.Event`; an unknown event returns an error and stays at the head of the outbox, blocking later events. `UserRegistered` and `ConfirmationRequested` each send one mail, and `EmailConfirmed` is accepted and does nothing. `[main.go:connect]`
- An event that fails is tried again about a second later. Until it succeeds, all later events wait. `[main.go:relay]`
- Each delivery gets 10 seconds. This works only if the mail adapter stops when the context ends. `[main.go:deliveryTimeout]`
- Notifications gets the address and token through the `issue` closure, so neither feature imports the other. A confirmed user needs no mail. Any other error, also for an unknown user, is a failed delivery. `[main.go:issue]`
- Both features, the user list and the relay must share one database, which `storage` holds. Otherwise events are never delivered and lists stay empty. `[main.go:storage]`
- `listening` is logged only after the port is open, with the actual address. If the port cannot be opened, the server exits without logging it. `[main.go:run]`
- A second Ctrl+C during shutdown does nothing. `[main.go:main]`
- There is no TLS, authentication, or time limit on handling a request or writing its response. Keep `ADDR` on localhost. `[main.go:run]`

## Side Effects
- Listens for HTTP connections on `ADDR`. `[main.go:run]`
- With `DATABASE_URL`, creates missing tables and stores users, events and notification results. `[main.go:openStorage]`
- Starts a goroutine that relays outbox events once a second until shutdown. `[main.go:relay]`
- Prints confirmation tokens to stdout in plain text, in place of sending mail, through the [mail adapter](../../internal/adapter/mail/README.md). Replace this before real use. `[main.go:main]` `[main.go:run]`
- Writes JSON logs to stderr. They never contain a token. `[main.go:main]`
  - `listening`, always the first line. In memory, a warning that data will be lost follows. `[main.go:run]`
  - `event delivered`, with `event_id` and `user_id`, for each delivered event. This is the only link between a stored result and a user. `[main.go:connect]`
  - `relay events`, with an `error` that names the event ID, for each failed delivery. A delivery that was only stopped by shutdown is not logged. [How to clear a stuck event](../../docs/operations.md#clearing-a-stuck-event). `[main.go:relay]`

## Verification
- Run: `go test ./cmd/server`. Tests that need Postgres are skipped unless `TEST_DATABASE_URL` is set. `make test-postgres` runs them all.
- `main_test.go` uses the whole server over HTTP, in memory, and checks that startup fails without the database.
- `delivery_test.go` tests how events are delivered, without HTTP or real waiting.
- `postgres_test.go` tests what needs Postgres: a killed server, and shutdown. For the kill, the test binary starts itself as the server. `[postgres_test.go:TestMain]`
