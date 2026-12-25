# Testing

Run everything with `make test`.

| Layer | How | Example |
| --- | --- | --- |
| Domain | Table tests, no fakes. Test the most here | `internal/domain/user_test.go` |
| Use case | Real domain, in-memory adapter, controlled clock | `internal/usecase/account_test.go` |
| Adapter | Against the real database, for queries, constraints and rollback | `internal/adapter/memory/memory_test.go` |
| Controller | `httptest` with a stub use case, for parsing and error mapping | `internal/controller/http_test.go` |
| Architecture | Check imports between packages | `internal/dependency_test.go` |
| Whole system | A few critical paths | |

- Never fake the domain. It has no side effects to avoid.
- Prefer an in-memory adapter to generated mocks. It checks the result rather than the calls. Run the same tests against it and the real adapter if they can drift apart.
- Turn the clock, not the rule. To test expiry, move `now` past `ConfirmWithin`. Do not make `ConfirmWithin` configurable.
- Test request validation on its own, so that use case tests can start from valid input.
- Use `testing/synctest` for code that waits. Time is simulated, so tests are fast and do not flake.

## Test data

Write a helper that inserts a valid default and accepts changes:

```go
func createUser(t *testing.T, db *DB, edit ...func(*domain.UserState)) *domain.User
```

For nested data, let each helper create its own parent unless one is given: `createItem` calls `createProduct`, which calls `createUser`.
