# server

## Overview
Runs the example API. It is the composition root: the only place that knows
every layer and every feature, and connects them. It passes events from Accounts
to Notifications ([ADR 065](../../docs/adr/ADR-065-events-between-features.md)). It uses the in-memory storage adapter, so all
data is lost when the process stops.

## Interface
- Command: `go run ./cmd/server`. `[main.go:main]`
- `ADDR` environment variable: listen address, `localhost:8080` by default. `[main.go:main]` `[main.go:run]`
- `SIGINT` (Ctrl+C) and `SIGTERM` start a graceful shutdown. `[main.go:main]`
- Exits with code 1 if the server cannot run or shutdown fails. `[main.go:main]`
- HTTP routes are defined in the [controller package](../../internal/controller/README.md), not here. `[main.go:run]`

## Invariants
- The storage transaction is adapted to the use case port by the `inTx` closure, so the use cases do not import the adapter. `[main.go:connect]`
- Shutdown waits up to 10 seconds for open requests. It does not wait for the relay, so undelivered events are lost. `[main.go:run]`
- Request headers must arrive within 5 seconds. `[main.go:run]`
- The handler from `connect` must cover every `accounts.Event`; an unknown event returns an error and stays at the head of the outbox, blocking later events. `EmailConfirmed` is accepted and does nothing. `[main.go:connect]`
- An event that fails is tried again about a second later. Until it succeeds, all later events wait. `[main.go:relay]`
- Each delivery gets 10 seconds. This works only if the mail adapter stops when the context ends. `[main.go:deliveryTimeout]`
- Notifications gets the address and token through the `issue` closure, so neither feature imports the other. A confirmed user needs no mail. Any other error, also for an unknown user, is a failed delivery. `[main.go:issue]`
- Both features, the user list and the relay must share one `memory.DB`. Otherwise events are never delivered and lists stay empty. `[main.go:run]`
- `listening` is logged only after the port is open, with the actual address. If the port cannot be opened, the server exits without logging it. `[main.go:run]`
- A second Ctrl+C during shutdown does nothing. `[main.go:main]`
- There is no TLS, authentication, or time limit on reading a request body or writing a response. Keep `ADDR` on localhost. `[main.go:run]`

## Side Effects
- Listens for HTTP connections on `ADDR`. `[main.go:run]`
- Starts a goroutine that relays outbox events once a second until shutdown. `[main.go:relay]`
- Prints confirmation tokens to stdout in plain text, in place of sending mail, through the [mail adapter](../../internal/adapter/mail/README.md). Replace this before real use. `[main.go:main]` `[main.go:run]`
- Writes JSON logs to stderr. They never contain a token. `[main.go:main]`
  - `event delivered`, with `event_id` and `user_id`, for each delivered event. This is the only link between a stored result and a user. `[main.go:connect]`
  - `relay events`, with an `error` that names the event ID, for each failed delivery. `[main.go:relay]`

## Verification
- Run: `go test ./cmd/server`. `main_test.go` uses the whole server over HTTP. `delivery_test.go` tests how events are delivered, without HTTP or real waiting.
