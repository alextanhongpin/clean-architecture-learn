# ADR 066: A version check prevents lost updates

Status: accepted.

## Context

Two transactions can load the same user, decide on what they read, and save. At the default isolation level of Postgres, *read committed*, the second save overwrites the first. Two requests that confirm one token would then both succeed. Use cases do not know how a transaction works ([ADR 058](ADR-058-use-cases.md)), so they cannot take care of this.

## Decision

- Each user row has a version. The transaction remembers the version of every user it loaded or created. `UpdateUser` changes the row only if it still has that version, and raises it.
- If the version has moved on, the Postgres adapter rolls back and runs the callback again. It runs it five times in total, with a random delay of 10 to 50 ms in between, and then returns an error. The API answers 500.
- `UpdateUser` rejects a user that was not loaded or created in the same transaction, because there is no version to compare.
- The version never leaves the adapter. The domain, the use cases and the in-memory adapter do not know about it. The in-memory adapter needs none, because its transactions never overlap.

Not chosen:

- **Serializable isolation**: Postgres would find conflicts across several rows, but every rule here concerns one row. It rejects more transactions, including some that did not conflict.
- **Row locks**: a forgotten `FOR UPDATE` fails silently. The version check is in one place, `UpdateUser`.
- **A 409 for the client, or a retry in each use case**: both move a storage problem into another layer.

## Consequences

A callback may run more than once, so it must be safe to repeat and must not call outside systems. It must also load the user inside the callback.

A rule that spans several rows is not protected. It needs a lock, a constraint or a stricter isolation level.

When two requests confirm one token, the second runs again, finds no user with that token, and gets a 404. A reused token gets the same answer.

Details: [Repositories](../repository.md#writes)
