# Configuration and maintenance

## Configuration

Use environment variables and the standard library. This application needs one, `ADDR`.

- Read them in `cmd/` only, and pass values to constructors.
- Fail at startup when a required variable is missing.
- Keep them few and flat. Use a full URL instead of host, port and password.
- Do not store JSON or lists in them.
- Business rules are not configuration. They are constants in the domain.
- Give tests their own fixed settings, so that they cannot reach production.

## Commands

Put development tasks in the `Makefile`. Put anything that needs program logic, such as a data backfill, in its own `cmd/<name>`.

## Keeping it maintainable

A new developer should be able to find out:

- how to run and test the project, without asking anyone
- how to [add one endpoint](#adding-an-endpoint), start to end
- which business rules exist, and why the odd ones do
- who to ask: open an issue on the repository

Start with the domain package: if rules are hidden in SQL and handlers, no document will keep up with them.

## Adding an endpoint

Work from the inside out. Skip a step that has nothing to add.

1. Write the rule in the feature's domain package, such as `internal/domain/accounts`, with a test.
2. Add a method to the feature's use cases, such as `Account` in `internal/usecase/accounts/account.go`. If it needs new storage, add that to `AccountStore`, or to `UserLister` for a read.
3. Implement the new storage method in `internal/adapter/memory` and `internal/adapter/postgres`, with a test for both in `internal/adapter/storagetest`. The use case tests run on the in-memory adapter, so test the use case now too.
4. In `internal/controller/http.go`, add the use case method to `Accounts` and the route to `New`. Add a case to `TestRoutes`.
5. In `cmd/server/main.go`, connect any new dependency. Handle any new event in `connect`, and convert it in `internal/adapter/postgres/outbox.go`, because an unknown one blocks the outbox.
6. If you added a package under `internal/`, list its imports in `allowed` in `internal/dependency_test.go`.

Then run `make test-postgres`, or `make test` if you do not have Docker.
