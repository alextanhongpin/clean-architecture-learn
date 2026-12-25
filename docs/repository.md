# Repositories and adapters

A repository turns stored data into domain types and back. It is an adapter, not a table wrapper. Code: [`internal/adapter/memory`](../internal/adapter/memory). The example [has no database](architecture.md#what-the-example-simplifies), so the SQL and Postgres parts below describe what a real adapter would do.

## Shape

- Use one storage struct per data source, with methods such as `CreateUser` and, in a shop, `CreateProduct`. Do not create one per table: most operations need several.
- The [use case declares the interface](usecase.md#interfaces-belong-here). There is no `repository` interface package.
- Name adapters after the technology: `postgres.DB`, not `UserRepositoryImpl`.
- Combine sources by embedding (`struct{ *Postgres; *Redis }`) if callers should not care which one answers.

It maps types, runs queries, translates errors, and may hide caching. It does not decide business rules or start its own transactions, because methods that do so cannot be combined.

## Writes

Save the state of an aggregate, not its behaviour:

```go
row := user.State()                 // to storage
user := accounts.RestoreUser(row)   // from storage
```

A full update is simple, and fast enough in Postgres for most rows. Use a partial update when:

- the change needs no rule based on old data, or
- two people may edit different fields at once.

Give it a specific name, such as `UpdateRemarks`. A generic "update non-zero fields" cannot tell *unset* from *set to empty*.

If a rule depends on the current value, such as a balance, lock the row (`SELECT … FOR UPDATE`) or put the condition in the `WHERE` clause and check the affected rows. Loading, changing and saving without a lock loses updates.

## Uniqueness

Do not check first and then insert: another request can insert in between. Let the database constraint decide, and translate the violation:

```go
if errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "users_email_key" {
	return accounts.ErrEmailTaken
}
```

The use case then sees a domain error and never a database one. Checking first is only useful as an early hint to the user. The in-memory adapter is [an exception](architecture.md#what-the-example-simplifies).

## Reads

Reads rarely have rules, so skip the aggregate and return a view:

```go
ListUsers(ctx context.Context) iter.Seq2[UserView, error]
```

- A separate read type also keeps secrets out of responses.
- `iter.Seq2` streams rows without exposing `*sql.Rows`. Stop when `yield` returns false, and close the rows with `defer`.
- Do not keep a lock or a transaction open while yielding, unless the caller expects it.
- Sort, filter and page in the query. For a ranking, one query can compute the ordered IDs and a second can load the rows. The example does not page or filter: `GET /users` returns every user. Add a limit and a cursor to `UserLister` before the table grows.

## Query names

Prefer explicit methods to a generic `Find(filter)`: they are easy to search for, test and index. Say what is matched, not what is valid. `UserByToken` is right. `UserByValidToken` hides the expiry rule in SQL, and then "not found" and "expired" look the same.

## Config for adapters

Connection settings come from the environment and are read in `cmd/`. Prefer one URL (`REDIS_URL`) over separate host and port variables.
