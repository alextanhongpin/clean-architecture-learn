# Repositories and adapters

A repository turns stored data into domain types and back. It is an adapter, not a table wrapper. Code: [`internal/adapter/postgres`](../internal/adapter/postgres), and [`internal/adapter/memory`](../internal/adapter/memory), which needs no database. Both pass the [same tests](testing.md#storage-tests). The server uses Postgres when [`DATABASE_URL`](operations.md#configuration) is set, and memory otherwise.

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

If a rule depends on the current value, such as a balance, lock the row (`SELECT … FOR UPDATE`) or put the condition in the `WHERE` clause and check the affected rows. Loading, changing and saving without either loses updates.

A version number is a general form of that condition. The Postgres adapter uses it for users:

```sql
UPDATE users SET ..., version = version + 1 WHERE id = $1 AND version = $2
```

If no row was changed, another transaction was faster. The adapter then rolls back and runs the callback again, so the use case decides on fresh data. The version stays inside the adapter. See [ADR 066](adr/ADR-066-version-check.md).

## Uniqueness

Do not check first and then insert: another request can insert in between. Let the database constraint decide, and translate the violation:

```go
pqErr := new(pq.Error)
if errors.As(err, &pqErr) && pqErr.Code == "23505" && pqErr.Constraint == "users_email_key" {
	return accounts.ErrEmailTaken
}
```

Name the constraint in the schema, and check the name. Any other violation, such as a duplicate ID, is a bug and stays a plain error. After a violation, Postgres refuses every further statement in the transaction, so the callback must [return the error](usecase.md#transactions).

The use case then sees a domain error and never a database one. Checking first is only useful as an early hint to the user. The in-memory adapter is [an exception](architecture.md#what-the-example-simplifies).

## Reads

Reads rarely have rules, so skip the aggregate and return a view:

```go
ListUsers(ctx context.Context, after accounts.UserID, limit int) (UserPage, error)
```

- A separate read type also keeps secrets out of responses.
- Sort, filter and page in the query. For a ranking, one query can compute the ordered IDs and a second can load the rows. The Postgres adapter does this in `ListUsers`. The in-memory adapter has no query, so it sorts and pages in Go. The example has no filter.
- Return a page as a slice, with the cursor for the next page. The cursor is empty on the last page.
- Continue after the last row returned, not at an offset. Rows added earlier in the list then do not shift later pages. Sort by a unique column last, such as the ID, so that rows with equal names keep a fixed order.
- The cursor here is the ID of the last user, and the adapter looks up that user's name. This keeps names out of URLs and logs. It works because users are never renamed or deleted.
- Compare text the same way in every adapter. Go compares strings byte by byte, but Postgres uses its language settings unless the column has `COLLATE "C"`.
- To export a whole table, `iter.Seq2` can stream rows without exposing `*sql.Rows`. Stop when `yield` returns false, and close the rows with `defer`. Do not keep a lock or a transaction open while yielding, unless the caller expects it.

## Query names

Prefer explicit methods to a generic `Find(filter)`: they are easy to search for, test and index. Say what is matched, not what is valid. `UserByTokenHash` is right. `UserByValidToken` hides the expiry rule in SQL, and then "not found" and "expired" look the same.

## Config for adapters

Connection settings come from the environment and are read in `cmd/`. Prefer one URL (`REDIS_URL`) over separate host and port variables.
