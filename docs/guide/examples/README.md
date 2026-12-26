# Examples

## Overview
The code of part 2 of the [learning guide](../README.md). Each directory is one
chapter. The directory itself is the domain package, and its subdirectories are
the other layers. The server does not use any of this. Chapter 20 has no directory,
because it follows a commit of the application itself.

| Chapter | Directory | Shows |
| --- | --- | --- |
| 14 | `returns` | One feature twice: in one HTTP handler (`before`) and in layers |
| 15 | `orders` | An aggregate with lines, and a money type. Domain only |
| 16 | `wallets` | A rule across two aggregates, and row locks |
| 17 | `rooms` | Bookings that must not overlap, decided by a constraint |
| 18 | `payments` | A call to an outside provider, with an idempotency key |
| 19 | `importusers` | A command that registers users from a CSV file, with the use case of the server |
| 21 | `tags` | An admin screen as a transaction script (`script`) and in layers (`layered`) |

## Interface
- `DATABASE_URL=<url> go run ./docs/guide/examples/importusers <file.csv>` registers the users in a file of names and email addresses. It creates missing tables. `[importusers/main.go:run]`

## Invariants
- Imports point inwards, as in `internal`. A new package must be added to `allowed`. `[dependency_test.go:allowed]`
- The PDF quotes these files. After a change, run `docs/guide/make.sh`, which stops if a quote no longer matches.

## Verification
- Run: `go test ./docs/guide/examples/...`. Tests that need Postgres are skipped unless `TEST_DATABASE_URL` is set. `make test-postgres` runs them all.
