# Testing

Run `make test` for everything that needs no database, and `make test-postgres` for everything. The second needs Docker.

| Layer | How | Example |
| --- | --- | --- |
| Domain | Table tests, no fakes. Test the most here | `internal/domain/accounts/user_test.go` |
| Use case | Real domain, in-memory adapter, controlled clock | `internal/usecase/accounts/account_test.go` |
| Adapter | Against the real database, for queries, constraints, rollback and overlapping transactions | `internal/adapter/postgres/postgres_test.go` |
| Both storage adapters | The same tests on each | `internal/adapter/storagetest/storagetest.go` |
| Controller | `httptest` with a stub use case, for parsing and error mapping | `internal/controller/http_test.go` |
| Architecture | Check imports between packages | `internal/dependency_test.go` |
| Whole system | A few critical paths, such as registering, confirming and listing a user over HTTP, and killing the server | `cmd/server/main_test.go`, `cmd/server/postgres_test.go` |

- Never fake the domain. It has no side effects to avoid.
- Prefer an in-memory adapter to generated mocks. It checks the result rather than the calls. Run [the same tests](#storage-tests) against it and the real adapter, because they can drift apart.
- Turn the clock, not the rule. To test expiry, move `now` past `ConfirmWithin`. Do not make `ConfirmWithin` configurable.
- Test request validation on its own, so that use case tests can start from valid input.
- Use `testing/synctest` for code that waits. Time is simulated, so tests are fast and do not flake.

## Storage tests

`TestStorage` in `adapter/memory` and `adapter/postgres` runs the tests in [`adapter/storagetest`](../internal/adapter/storagetest). They use only the interfaces that the use cases declare. What only one adapter can do, such as overlapping transactions, is tested in that adapter.

Tests that need Postgres read `TEST_DATABASE_URL`:

- **Not set**: they are skipped. `go test -v` shows the reason.
- **Set, but the database cannot be reached**: they fail.

`make test-postgres` starts Postgres 17 in Docker, runs all tests against it and removes it. To run single tests, start a database with `make db`, which prints its URL, and set `TEST_DATABASE_URL` to that:

```sh
export TEST_DATABASE_URL='<the URL it printed>'
go test -race -run TestEventSurvivesKill ./cmd/server
```

The tests never read `DATABASE_URL`, so they cannot reach the database that your server uses unless you give them its URL. Each test creates its own schema and drops it at the end.

When a test needs two transactions to overlap, make them overlap instead of hoping for it. `TestInTxRunsAgainOnVersionConflict` commits the second transaction from inside the callback of the first.

To test what survives a crash, kill a real process. In `TestEventSurvivesKill`, the test binary starts itself again as the server. The test holds the relay lock, so that nothing is delivered before the kill.

## Test data

The tests here build their few rows inline. When many tests need the same rows, write a helper that inserts a valid default and accepts changes, for example:

```go
func createUser(t *testing.T, db *DB, edit ...func(*accounts.UserState)) *accounts.User
```

For nested data, let each helper create its own parent unless one is given. In a shop, `createItem` calls `createProduct`, which calls `createUser`.
