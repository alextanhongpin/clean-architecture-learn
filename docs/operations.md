# Configuration and maintenance

## Configuration

Use environment variables and the standard library. This application has two, and both are optional:

| Variable | Meaning | If not set |
| --- | --- | --- |
| `ADDR` | The address to listen on | `localhost:8080` |
| `DATABASE_URL` | The Postgres database, as `postgres://user:password@host:5432/name`. Percent-encode special characters in the password | Data is kept in memory and lost when the process stops |

With `DATABASE_URL`, the server creates missing tables when it starts. If it cannot reach the database, it stops with an error. It does not fall back to memory, because that would lose data without anyone noticing. The driver uses TLS unless the URL ends in `?sslmode=disable`, which suits a local database only.

The tests use another variable, [`TEST_DATABASE_URL`](testing.md#storage-tests).

In general:

- Read them in `cmd/` only, and pass values to constructors.
- Fail at startup when a required variable is missing.
- Keep them few and flat. Use a full URL instead of host, port and password.
- Do not store JSON or lists in them.
- Business rules are not configuration. They are constants in the domain.
- Give tests their own fixed settings, so that they cannot reach production.

## Commands

Put development tasks in the `Makefile`. Put anything that needs program logic, such as a data backfill, in its own `cmd/<name>`.

## Clearing a stuck event

Events are delivered one at a time, so one that keeps failing holds up all later mail. The log then repeats an error every second, or every 10 seconds if the mail system hangs. It names the event:

```json
{"level":"ERROR","msg":"relay events","error":"deliver event 42: ..."}
```

1. Fix the cause if you can, such as a mail system that is down. The event is then delivered without a restart.
2. Otherwise look at the event, and delete it:

   ```sql
   SELECT id, type, payload, created_at FROM outbox WHERE id = 42;
   DELETE FROM outbox WHERE id = 42;
   ```

   Its mail is never sent. The user can [ask for a new one](../README.md#run-it), at the latest five minutes after the last attempt. The server goes on with the next event within a second.

An address that the mail system rejects for good does not block the queue. It is recorded as `rejected` in the `notifications` table.

If no mail is sent and no error is logged, another process may hold the relay lock. If the machine of that process disappeared, restart Postgres to release the lock.

In memory there is no `outbox` table. Restarting the server clears the events, and all other data.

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
5. In `cmd/server/main.go`, connect any new dependency. Handle any new event in `connect`, and convert it in `internal/adapter/postgres/outbox.go`, because an unknown one blocks the outbox. If several servers share a database, update all of them before the first such event is stored.
6. If you added a package under `internal/`, list its imports in `allowed` in `internal/dependency_test.go`.

Then run `make test-postgres`, or `make test` if you do not have Docker.
