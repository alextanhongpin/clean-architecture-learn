# Examples

## Overview
The code of part 2 of the [learning guide](../README.md). Each directory is one
chapter. The directory itself is the domain package, and its subdirectories are
the other layers. The server does not use any of this.

| Chapter | Directory | Shows |
| --- | --- | --- |
| 14 | `returns` | One feature twice: in one HTTP handler (`before`) and in layers |
| 15 | `orders` | An aggregate with lines, and a money type. Domain only |
| 16 | `wallets` | A rule across two aggregates, and row locks |
| 17 | `rooms` | Bookings that must not overlap, decided by a constraint |
| 18 | `payments` | A call to an outside provider, with an idempotency key |
| 19 | `importusers` | A command that registers users from a CSV file, with the use case of the server |
| 20 | `new-confirmation-mail.patch` | A new endpoint for this application. Not applied |
| 21 | `tags` | An admin screen as a transaction script (`script`) and in layers (`layered`) |

## Interface
- `DATABASE_URL=<url> go run ./docs/guide/examples/importusers <file.csv>` registers the users in a file of names and email addresses. It creates missing tables. `[importusers/main.go:run]`
- `git apply docs/guide/examples/new-confirmation-mail.patch`, from the repository root, adds `POST /confirmation-mails` to the server, with its tests. It changes code only, not the notes. `git restore .` removes it, and all other uncommitted edits.

## Invariants
- Imports point inwards, as in `internal`. A new package must be added to `allowed`. `[dependency_test.go:allowed]`
- The PDF quotes these files and the patch. After a change, run `docs/guide/make.sh`, which stops if a quote no longer matches or the patch no longer applies. The tests do not check the patch.

## Verification
- Run: `go test ./docs/guide/examples/...`. Tests that need Postgres are skipped unless `TEST_DATABASE_URL` is set. `make test-postgres` runs them all.
- To test the patch, apply it and run `make test-postgres`.
