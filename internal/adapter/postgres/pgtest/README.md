# Pgtest

## Overview

Helpers for tests that need a Postgres database. Only tests import this package.

## Interface

- `TEST_DATABASE_URL` environment variable: the database to use, as a URL that starts with `postgres://`. The user must be allowed to create schemas. `[pgtest.go:Schema]`
- `Schema(t) string`: creates an empty schema for one test and returns a database URL that uses it. `[pgtest.go:Schema]`
- `Connect(t, databaseURL) *sql.DB`: opens a connection for SQL that the adapter does not offer. `[pgtest.go:Connect]`
- `HoldRelayLock(t, databaseURL) (release func())`: holds the relay lock, so that no event in that schema is delivered until `release` is called or the test ends. `[pgtest.go:HoldRelayLock]`

## Invariants

- If `TEST_DATABASE_URL` is not set, `Schema` skips the test and says why. `go test -v` shows the message. `[pgtest.go:Schema]`
- If it is set but the database cannot be reached, the test fails. `[pgtest.go:Connect]`
- Each test has its own schema, so tests do not see each other's rows. `[pgtest.go:Schema]`
- `HoldRelayLock` waits for a relay that is running, and fails the test after 10 seconds. `[pgtest.go:HoldRelayLock]`

## Side Effects

- Creates a schema named `test_` and random characters, and drops it when the test ends. A test process that is killed leaves its schema behind. `[pgtest.go:Schema]`

## Verification

The tests of the [Postgres adapter](../README.md) use every helper. Run `make test-postgres` from the repository root.
