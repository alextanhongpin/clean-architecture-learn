# server

## Overview
Runs the example API. It is the composition root: the only place that knows
every layer and connects them. It uses the in-memory storage adapter, so all
data is lost when the process stops.

## Interface
- Command: `go run ./cmd/server`. `[main.go:main]`
- `ADDR` environment variable: listen address, `localhost:8080` by default. `[main.go:main]` `[main.go:run]`
- `SIGINT` (Ctrl+C) and `SIGTERM` start a graceful shutdown. `[main.go:main]`
- Exits with code 1 if the server cannot run or shutdown fails. `[main.go:main]`
- HTTP routes are defined in the [controller package](../../internal/controller/README.md), not here. `[main.go:run]`

## Invariants
- The storage transaction is adapted to the use case port by the `inTx` closure, so the use cases do not import the adapter. `[main.go:run]`
- Shutdown waits up to 10 seconds for open requests. It does not wait for the relay, so undelivered events are lost. `[main.go:run]`
- Request headers must arrive within 5 seconds. `[main.go:run]`
- `sendMail` must handle every `domain.Event`; an unknown event returns an error and stays at the head of the outbox, blocking later events. `[main.go:sendMail]`
- The use cases, the user list and the relay must share one `memory.DB`. Otherwise events are never delivered and lists stay empty. `[main.go:run]`
- The `listening` log line does not mean the port is open. It is written before the bind result is known, so do not use it as a readiness signal. `[main.go:run]`
- A second Ctrl+C during shutdown does nothing. `[main.go:main]`
- There is no TLS, authentication, or time limit on reading a request body or writing a response. Keep `ADDR` on localhost. `[main.go:run]`

## Side Effects
- Listens for HTTP connections on `ADDR`. `[main.go:run]`
- Starts a goroutine that relays outbox events once a second until shutdown. `[main.go:relay]`
- Prints confirmation tokens to stdout in plain text, in place of sending mail. Replace this before real use. `[main.go:sendMail]`
- Writes JSON logs to stderr. `[main.go:main]`

## Verification
This package has no tests.

- Run: `go build -o /dev/null ./cmd/server`
- Run: `go vet ./cmd/server`
