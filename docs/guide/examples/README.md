# Examples

## Overview
All the code that the [learning guide](../README.md) quotes, as a Go module of its
own. It imports nothing from the rest of the repository. In the examples of part 2,
the directory itself is the domain package, and its subdirectories are the other layers.

| Chapter | Directory | Shows |
| --- | --- | --- |
| 1 to 13, 20 | `signup` | A program that registers users and confirms their email address |
| 14 | `returns` | One feature twice: in one HTTP handler (`before`) and in layers |
| 15, 22 | `orders` | An aggregate with lines, and a money type. Domain only |
| 16 | `wallets` | A rule across two aggregates, and row locks |
| 17 | `rooms` | Bookings that must not overlap, decided by a constraint |
| 18 | `payments` | A call to an outside provider, with an idempotency key |
| 19 | `signup/cmd/importusers` | A second command for `signup`, which registers users from a CSV file |
| 21 | `tags` | An admin screen as a transaction script (`script`) and in layers (`layered`) |

`domain` holds the error kinds that part 2 shares, and `pgtest` helps tests that need Postgres.

## Interface
Run these in this directory:
- `go run ./signup/cmd/server` serves the API on `localhost:8080`. It keeps data in memory unless `DATABASE_URL` is set. `[signup/cmd/server/main.go:run]`
- `DATABASE_URL=<url> go run ./signup/cmd/importusers <file.csv>` registers the users in a file of names and email addresses. It creates missing tables. `[signup/cmd/importusers/main.go:run]`

## Invariants
- Imports point inwards. A new package must be added to `allowed`. `[dependency_test.go:allowed]` `[signup/dependency_test.go:allowed]`
- The book quotes these files. After a change, run `../make.sh`, which stops if a quote no longer matches.
- `orders` imports only the standard library, because chapter 22 prints it for the reader to run. `[dependency_test.go:allowed]`

## Verification
- Run `go test ./...` in this directory. Tests that need Postgres are skipped unless `TEST_DATABASE_URL` is set. `make test-postgres` in the root of the repository runs them all.
