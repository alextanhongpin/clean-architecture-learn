# Prove the architecture with Postgres and a second feature

*   **Author:** alextanhongpin
*   **Status:** Proposed
*   **Date:** 2026-12-25

--------------------------------------------------------------------------------

## Overview

This repository teaches clean architecture in Go through one small feature: a user registers, receives a token and confirms their email address. The docs make claims about how the design behaves with a real database, with several features and after a crash. The code cannot show whether those claims are true, because it has one feature and keeps all data in memory.

This design adds the parts needed to test the claims: a Postgres adapter, an outbox that survives a restart, a user list that is read in pages, and a Notifications feature that sends the confirmation mail when a user registers. When a claim does not hold, the result is a corrected decision record, not a workaround.

## The Problem

Readers are asked to trust rules that have never been under pressure. The in-memory adapter runs one transaction at a time under a lock, so the problems these rules are meant to solve cannot happen in it.

| # | Claim | Where it is made | Why it is unproven today |
| --- | --- | --- | --- |
| C1 | A storage adapter can be replaced without changing the domain or the use cases | ADR-054, ADR-059 | There has only ever been one adapter |
| C2 | A use case can own a transaction without knowing how it works, and the transaction can safely run again | ADR-058, `docs/usecase.md` | Only a simulated retry in a test covers it |
| C3 | The database decides uniqueness, and the adapter translates the violation | ADR-059, `docs/repository.md` | The adapter checks first and inserts second, which the docs advise against |
| C4 | A lock or a condition prevents lost updates when a rule depends on the current value | `docs/repository.md` | Two transactions never overlap |
| C5 | No event is lost if the outbox is as durable as the data | ADR-062 | Stopping the process loses both |
| C6 | Handlers cope with an event that is delivered twice | ADR-062, `docs/usecase.md` | The only handler prints a line and remembers nothing |
| C7 | Reads stream rows, and sort, filter and page in the query | ADR-060, `docs/repository.md` | The list is copied into memory in full, and has no pages |
| C8 | Features do not import each other. They share events, or are connected in `cmd/` | `docs/architecture.md` | There is only one feature |

A reader who copies the pattern today meets these problems for the first time in their own production system.

## Goals

Each goal is met by an automated test, not by reading the code. The claims it tests are in brackets.

1.  **One set of storage tests passes on both adapters.** The in-memory and Postgres adapters run the same tests. Accounts rules change only where this design says so: how the token is created, the version number, and one check on names. None of them mentions Postgres. (C1)
2.  **A transaction that fails the version check and runs again leaves one change and one event.** The test uses two real overlapping transactions instead of simulating the failure. (C2)
3.  **When 20 requests register the same email at the same time, one succeeds and 19 are told that the email is taken.** (C3)
4.  **When two requests confirm the same token at the same time, one succeeds and one `EmailConfirmed` event is recorded.** (C4)
5.  **An event that was saved but not delivered when the process was killed is delivered after a restart.** (C5)
6.  **An event delivered twice sends one mail.** The one exception is described in the non-goals. (C6)
7.  **Reading 10,000 users in pages returns each user who was there at the start exactly once, even while others register.** No request returns more than one page. (C7)
8.  **A test fails if Accounts and Notifications import each other.** (C8)
9.  **The example still runs and passes its other tests without a database.** Tests that need Postgres say clearly that they were skipped.
10. **Every claim in the table ends with a result.** It is either backed by a named test, or its ADR is corrected.

## Non-Goals

*   **Sending each mail exactly once.** This is not possible with an outside mail system. If the process stops after a mail is sent and before that is recorded, the mail is sent again. The same can happen if the relay loses its database connection while a mail is being sent. The design keeps this window small and tests what happens inside it.
*   **Testing how well the architecture handles complex business rules.** Notifications has few rules, so claims about rich domain models stay unproven by a second feature.
*   **Sending real mail.** Mail goes to a stand-in. Choosing a provider is a separate decision.
*   **Splitting features into separate services, or adding a message broker.** Both features run in one process and share one database.
*   **Making this a template for production services.** Login, health checks, metrics and deployment stay out, as `docs/architecture.md` already says.
*   **Measuring speed.** Goal 7 is about completeness and page size, not response time.

## Open Questions

None. The choices that were open are now in the Technical Plan.

## Critical User Journeys (CUJs)

### CUJ 1: Register and confirm

*   **Given**: The server runs with a Postgres database.
*   **When**: A user registers, reads the token in the mail and sends it back.
*   **Then**: The user list shows them as confirmed. The database never contained the raw token.

### CUJ 2: The server is killed before the mail is sent

*   **Given**: A user has registered and received a 201 response, and the event has not been delivered.
*   **When**: The process is killed and started again.
*   **Then**: The mail is sent after the restart, and its token works.

### CUJ 3: An address can never receive mail

*   **Given**: Two users register, and the mail system permanently rejects the first address.
*   **When**: The relay runs.
*   **Then**: The first notification is recorded as rejected, and the second user still receives mail.

### CUJ 4: Read every user in pages

*   **Given**: The database holds more users than fit on one page.
*   **When**: A client follows the cursor until there is none, while new users register.
*   **Then**: Every user who was there at the start appears exactly once.

## Technical Plan (Architecture)

### Packages

Layers stay at the top level, and each is split by feature.

```text
cmd/server                      connects everything, translates events
internal/
  domain/                       error kinds shared by all features
    accounts/                   User, Email, Token, TokenHash, account events
    notifications/              Notification and its possible results
  usecase/
    accounts/                   Register, IssueToken, ConfirmEmail, ListUsers
    notifications/              SendConfirmation
  controller/                   HTTP
  adapter/
    memory/                     storage for both features
    postgres/                   storage for both features, uses lib/pq
    mail/                       prints mail, in place of a provider
    storagetest/                the tests that both storage adapters must pass
  sync/once/                    unchanged
```

`internal/dependency_test.go` lists what each package may import, so it enforces both rules: layers import inwards, and features do not import each other. An adapter may import both features, because it serves both and contains no rules. Only `adapter/postgres` may import `lib/pq`.

### From registration to mail

```mermaid
sequenceDiagram
    participant C as Client
    participant A as Accounts
    participant DB as Storage
    participant R as Relay and cmd
    participant N as Notifications
    participant M as Mail
    C->>A: register
    A->>DB: one transaction: user + UserRegistered
    A-->>C: 201
    R->>DB: read the oldest event
    R->>N: SendConfirmation(event ID, issue)
    N->>DB: is there a result for this event ID?
    N->>A: issue(), a closure supplied by cmd
    A->>DB: save the token hash
    A-->>N: address and raw token
    N->>M: send
    N->>DB: record the result
    R->>DB: delete the event
```

`cmd/server` translates the event. It passes Notifications the event ID and a closure, `issue`, that calls `IssueToken` in Accounts. The closure returns the address and the raw token, or says that no mail is needed.

**The order matters.** Notifications checks for an earlier result before it calls `issue`. If the token were created first, an event delivered a second time would replace the hash, and the token already in the user's inbox would stop working.

What happens if the process stops part way:

| Stopped after | On the next run | What the user sees |
| --- | --- | --- |
| Registration is saved | The event is delivered | One mail |
| The hash is saved | A new token replaces it | One mail |
| The mail is sent | A second mail with a new token is sent | Two mails, and only the newer token works |
| The mail is sent, and the user has already confirmed | `IssueToken` finds a confirmed user, so no mail is needed | One mail |
| The result is recorded | The result is found and the event is deleted | One mail |

### Accounts

*   **Token**: `NewUser` no longer takes a token, and `UserRegistered` carries only the user ID. `IssueToken` creates a random token, stores its SHA-256 hash and returns the raw value once. The token has at least 128 random bits, so a plain hash is enough. The five minutes now start when the token is issued, so a slow queue does not use them up.
*   **Confirming**: `ConfirmEmail` hashes the token it receives and looks the user up by hash.
*   **Version**: `UserState` gains a version number. The domain carries it but never reads it. This is a storage detail in the domain, and the price of the version check.
*   **Names**: `NewUser` rejects a name that contains a zero byte. Postgres cannot store one, so the two adapters would otherwise behave differently.

### Notifications

A `Notification` records the result for one event ID: `sent`, `rejected` or `not needed`. It holds no address and no token.

The mail adapter reports two kinds of failure:

*   **Rejected**: the address will never work. Notifications records it and reports success to the relay, so the queue moves on.
*   **Anything else**: treated as temporary. Nothing is recorded, and the relay tries again on its next run. All later events wait.

### Transactions

*   The Postgres adapter uses the default isolation level, *read committed*.
*   `UpdateUser` changes a row only if its version is the one that was read, and raises the version. If no row matches because the version has moved on, the adapter rolls back and runs the callback again, up to five times with a short random delay. After that it returns an error, and the API answers 500.
*   When two requests confirm one token at once, the second runs again, finds no user with that hash and gets a 404. A reused token gets the same answer today.
*   A unique constraint decides whether an email is taken. The adapter turns the violation into `ErrEmailTaken`.
*   **The storage contract becomes stricter**: after a store method returns an error, the callback must return it. Postgres refuses further work in a failed transaction, while the in-memory adapter allows it. One existing test relies on that and has to change.

### Outbox and relay

*   The outbox is a table. An event is stored with its type and a JSON payload, and the adapter converts both ways. The stored form is a contract: old rows must stay readable after a release.
*   One relay works at a time. It holds a Postgres advisory lock, and a second server process that cannot get the lock does nothing and tries again later.
*   Events are delivered by ascending ID. Postgres assigns the ID before the transaction commits, so an event that commits late can be delivered after one with a higher ID. Events of one user stay in order, because the second action can only start after the first has committed.
*   An event of an unknown type is an error and blocks the queue. This matches today's behaviour.

### User list

*   `ListUsers` takes a cursor and a limit. It returns a slice and the next cursor, which is empty on the last page.
*   The cursor is the name and ID of the last user returned. The query asks for users after it, so rows added earlier in the list do not shift later pages.
*   `GET /users` accepts `limit` (50 by default, 100 at most) and `cursor`. Other values give a 400.
*   **The response changes** from an array to `{"users": [...], "next": "..."}`. This breaks existing clients.
*   Names are compared byte by byte in both adapters. Postgres would otherwise sort by its language settings, and the adapters would disagree.

### Storage and startup

| Table | Holds | Rules |
| --- | --- | --- |
| `users` | ID, name, email, token hash, issue time, confirmation time, version | Email is unique. Token hash is unique when present. Index on name and ID |
| `outbox` | ID, type, payload, creation time | ID gives the order |
| `notifications` | Event ID, result, time | One row per event ID |

If `DATABASE_URL` is set, the server uses Postgres and creates missing tables at startup, under a lock so that two processes can start together. If it is not set, the server uses the in-memory adapter and logs that data will be lost.

### Expected result for each claim

| Claim | Expected result |
| --- | --- |
| C1 Replaceable adapter | Holds in part. Use cases never mention Postgres, but the storage contract and the user state had to change |
| C2 Repeatable transaction | Holds |
| C3 Database decides uniqueness | Holds |
| C4 No lost updates | Holds, through a version check. `docs/repository.md` gains this as a third option |
| C5 No event lost | Holds with Postgres, and still not in memory |
| C6 Repeated delivery | Holds, except in the window described in the non-goals |
| C7 Streaming reads | **Does not hold.** ADR-060 is corrected: reads return pages |
| C8 Separate features | Holds. ADR-053 is corrected: layer first, then feature |

## Alternatives Considered

Each entry is an option that was offered for one decision and not chosen.

### Second feature: Credits

*   **Pros**: A sign-up bonus with a balance tests locking and business rules, and a duplicate delivery would do visible harm.
*   **Cons**: The most code of the options, about money rather than architecture.
*   **Reason for Rejection**: Rejected by author: Notifications replaces an existing stand-in and tests delivery against an outside system. The cost is that claims about rich domain rules stay unproven.

### Second feature: Activity log

*   **Pros**: The least code, and a second list to read in pages.
*   **Cons**: No rules, no locking and no outside system.
*   **Reason for Rejection**: Rejected by author: it would leave several of the claims untested.

### Layout: feature, then layer

*   **Pros**: Everything about a feature sits in one folder, as ADR-053 planned.
*   **Cons**: Every file moves, there are many small packages, and each feature needs its own storage struct, against ADR-059.
*   **Reason for Rejection**: Rejected by author: two small features do not justify the extra folders. Worth another look when there are more features.

### Layout: one package per feature

*   **Pros**: The fewest packages and conversions. It follows the example in `docs/architecture.md`.
*   **Cons**: Nothing stops a rule from calling SQL in the same package.
*   **Reason for Rejection**: Rejected by author: the layer rule could no longer be tested, and it is one of the rules this design keeps.

### Event path: shared event package

*   **Pros**: Little wiring, and checked by the compiler.
*   **Cons**: Every feature depends on it, and the closed set of events would have to open up.
*   **Reason for Rejection**: Rejected by author: it couples the features through a package that tends to collect unrelated types.

### Event path: Notifications reads the stored JSON

*   **Pros**: The features share no Go code, as separate services would.
*   **Cons**: A renamed field fails at run time, not at compile time.
*   **Reason for Rejection**: Rejected by author: both features run in one process, so giving up compiler checks gains nothing.

### Token: store it raw in users and the outbox

*   **Pros**: No change to Accounts, and a retry sends the same token.
*   **Cons**: Anyone who can read the database can confirm another person's email for up to five minutes.
*   **Reason for Rejection**: Rejected by author: a durable database, its backups and its replicas should not hold a usable secret.

### Token: store it raw in users only

*   **Pros**: One copy fewer, and the event carries only an ID.
*   **Cons**: The same reader can still use the token.
*   **Reason for Rejection**: Rejected by author: it has the same weakness as storing both copies.

### Transactions: serializable isolation with retry

*   **Pros**: Postgres finds conflicts itself, across several rows, and no version number is needed in the domain.
*   **Cons**: More rejected transactions under load, including some that did not really conflict.
*   **Reason for Rejection**: Rejected by author: every rule here concerns a single row, which a version check covers at the default isolation level.

### Transactions: row locks

*   **Pros**: No version number and no retry.
*   **Cons**: A forgotten lock fails silently, and the retry claim (C2) would be hard to test.
*   **Reason for Rejection**: Rejected by author: a version check is enforced in one place, `UpdateUser`, instead of in each query.

### Conflict: return 409 to the client

*   **Pros**: Nothing is hidden, and there is no retry code.
*   **Cons**: The client must handle it, and nothing would ever run twice, so C2 could not be tested.
*   **Reason for Rejection**: Rejected by author: C2 is one of the claims this design sets out to prove.

### Conflict: each use case decides

*   **Pros**: A use case can choose what suits it.
*   **Cons**: Retry code in the use case layer, and a choice that is easy to forget.
*   **Reason for Rejection**: Rejected by author: ADR-058 says that use cases do not know how the transaction works.

### Delivery: independent events

*   **Pros**: A failing event does not hold up others, and several processes share the work.
*   **Cons**: No order, more columns, and someone must look after events that were set aside.
*   **Reason for Rejection**: Rejected by author: strict order is the current behaviour and simpler to reason about. The cost is that a mail outage delays everyone.

### Delivery: in order per user

*   **Pros**: Keeps order where it matters, without one user blocking another.
*   **Cons**: The hardest query to write and test.
*   **Reason for Rejection**: Rejected by author: each user has only two events, and one of them needs no action.

### User list: an iterator over one page

*   **Pros**: ADR-060 stands.
*   **Cons**: The controller collects the page into a slice anyway.
*   **Reason for Rejection**: Rejected by author: streaming one page gains nothing, and C7 would stay unproven.

### User list: an iterator over all users

*   **Pros**: An export could read on with the same method.
*   **Cons**: The page size is hidden in the adapter, and a caller can forget to stop.
*   **Reason for Rejection**: Rejected by author: no export exists, so this would be built for a need nobody has.

### Driver: pgx, directly or through database/sql

*   **Pros**: More Postgres features and typed errors.
*   **Cons**: Several more packages in `go.mod`.
*   **Reason for Rejection**: Rejected by author: the project has no dependencies today, and `lib/pq` adds a single module.

## Non-Functional Requirements

*   **Security**: The database, its backups and the outbox never hold a raw token. The mail stand-in still prints it to stdout, as today.
*   **Rollback**: An older version of the server cannot read the new tables. This is acceptable, because no version has stored data before.
*   **Load**: Every event passes through one relay, and one slow mail delays all later ones. This is the price of strict order.

### Additional Resources

*   [Architecture](../architecture.md), [Use cases](../usecase.md) and [Repositories](../repository.md)
*   [Decision records](../adr/README.md), mainly 053, 054, 058, 059, 060 and 062

### Future Improvements

*   **Resend a confirmation mail**: `IssueToken` already does most of the work. It would help a user whose token has expired and who cannot register again with the same address.
*   **Independent delivery**: Replace strict order if mail outages turn out to block users too often.

--------------------------------------------------------------------------------

## Detailed Implementation Plan

Work in five steps. Each one leaves the tests passing and can be reviewed and merged alone.

1.  **Move packages by feature**, with no change in behaviour.
2.  **Change Accounts, the user list and the in-memory adapter**, and add Notifications and the mail adapter. The example still needs no database.
3.  **Add the shared storage tests**, run them on the in-memory adapter, then add Postgres and make it pass.
4.  **Connect Postgres in `cmd/server`** and add the kill-and-restart test and CI.
5.  **Update the docs and decision records** from the test results.

If work stops after step 2, the repo is still consistent: C6 and C8 have evidence, and the other claims stay marked as unproven.

### Target Files to Create/Modify

#### Domain

| File | Action | What and why |
| --- | --- | --- |
| `internal/domain/errors.go` | Modify | Keep only the four error kinds, which both features and the controller share |
| `internal/domain/user.go`, `value.go`, `event.go`, `user_test.go` | Move | To `internal/domain/accounts/`, so that a feature owns its types |
| `internal/domain/accounts/errors.go` | Create | The specific Accounts errors, moved from `internal/domain/errors.go`. Adds `ErrNameFormat` for a zero byte |
| `internal/domain/accounts/user.go` | Modify | `NewUser(id, name, email, now)`. Add `IssueToken(hash, now) error`, which fails for a confirmed user. `UserState` replaces `Token` with `TokenHash` and gains `Version` |
| `internal/domain/accounts/value.go` | Modify | Add `TokenHash` and `Token.Hash() TokenHash` |
| `internal/domain/accounts/event.go` | Modify | `UserRegistered` keeps only the user ID |
| `internal/domain/accounts/user_test.go` | Modify | Cover the zero byte, issuing, issuing again, issuing after confirmation, and expiry counted from issue |
| `internal/domain/notifications/notification.go` and `_test.go` | Create | `EventID`, `Result` (`sent`, `rejected`, `not needed`), `Notification`, and `ErrRejected` for the mail adapter to return |

#### Use cases

| File | Action | What and why |
| --- | --- | --- |
| `internal/usecase/account.go`, `account_test.go` | Move | To `internal/usecase/accounts/` |
| `internal/usecase/accounts/account.go` | Modify | Add `IssueToken(ctx, UserID) (Issued, error)`, where `Issued` has the address and the raw token, or says that none is needed. `ConfirmEmail` looks up by hash. `AccountStore` gains `UserByID`, and `UserByToken` becomes `UserByTokenHash`. `UserLister` becomes `ListUsers(ctx, after Cursor, limit int) (UserPage, error)`. State in the contract that a callback must return a store error |
| `internal/usecase/accounts/account_test.go` | Modify | Read the token from `IssueToken` instead of the event. Keep the retry test |
| `internal/usecase/notifications/notification.go` | Create | `SendConfirmation(ctx, EventID, issue IssueFunc) error`, with the order check, issue, send, record. Declares `Store` (find and save a result), `Mailer` and `IssueFunc` |
| `internal/usecase/notifications/notification_test.go` | Create | One test for each row of the "stopped after" table, a rejected address, and a temporary failure that records nothing |

#### Adapters

| File | Action | What and why |
| --- | --- | --- |
| `internal/adapter/memory/memory.go` | Modify | Store notifications and versions, look up by hash and by ID, return pages, and pass an event ID to the relay handler |
| `internal/adapter/memory/memory_test.go` | Modify | Run the shared tests. Keep only tests of in-memory behaviour. The duplicate email test moves to the shared tests and rolls back after the error |
| `internal/adapter/storagetest/storagetest.go` | Create | `Run(t, open)`, the tests both adapters must pass: rollback, unique email and ID, unknown user, version, order and pages, outbox order, a failed event staying first, and one result per event ID |
| `internal/adapter/postgres/schema.sql` | Create | The three tables, embedded in the binary. Text used for sorting has `COLLATE "C"` |
| `internal/adapter/postgres/postgres.go` | Create | `Open(url)`, `Migrate(ctx)`, `InTx` with the rerun, and translation of unique violations by constraint name |
| `internal/adapter/postgres/accounts.go`, `notifications.go` | Create | The queries for each feature, on one storage struct as ADR-059 asks |
| `internal/adapter/postgres/outbox.go` | Create | Convert events to and from JSON, and relay under an advisory lock. The lock key depends on the schema, so that parallel tests do not block each other |
| `internal/adapter/postgres/postgres_test.go` | Create | Run the shared tests and the overlap tests listed below. Each test gets its own schema. Skip with a clear message when `TEST_DATABASE_URL` is not set, and fail when it is set but does not work |
| `internal/adapter/mail/mail.go` and `_test.go` | Create | A `Mailer` that prints to an `io.Writer`. It replaces `sendMail`. It rejects addresses that end in `@invalid.example`, so that a reader can try the rejected path |

#### Controller, command and rules

| File | Action | What and why |
| --- | --- | --- |
| `internal/controller/http.go` | Modify | Read `limit` and `cursor`, answer 400 for bad values, and return `users` and `next`. The cursor is URL-safe text that clients should not interpret |
| `internal/controller/http_test.go` | Modify | Cover the new response, the default, the maximum, and a bad limit or cursor |
| `cmd/server/main.go` | Modify | Choose the adapter from `DATABASE_URL`, translate events, and supply the `issue` closure. An unknown event is still an error |
| `cmd/server/main_test.go` | Modify | Expect pages, and add the kill-and-restart test |
| `internal/dependency_test.go` | Modify | List the new packages, and allow `github.com/lib/pq` in `adapter/postgres` only. Add cases for one feature importing the other |
| `go.mod`, `go.sum` | Modify, create | Add `github.com/lib/pq` |
| `Makefile` | Modify | `test-postgres` starts Postgres 17 in Docker, waits until it is ready, runs all tests and always removes the container |
| `.github/workflows/test.yml` | Create | On each push and pull request, run `make lint`, `make test-postgres` and `make test-oldest` |

#### Documentation

| File | Action | What and why |
| --- | --- | --- |
| `docs/adr/ADR-065-layer-then-feature.md` | Create | Replaces the grouping part of ADR-053 |
| `docs/adr/ADR-066-paged-reads.md` | Create | Replaces the streaming part of ADR-060 |
| `docs/adr/ADR-067-version-check.md` | Create | Version check and rerun. Adds to ADR-058 |
| `docs/adr/ADR-068-events-between-features.md` | Create | Translation in `cmd/`, the check before the token is created, and no raw token in storage. Adds to ADR-062 |
| `docs/adr/ADR-053-package-layers.md`, `ADR-060-read-models.md` | Modify | Change the status to say which part is replaced and by what |
| `docs/adr/ADR-058-use-cases.md`, `ADR-062-outbox.md`, `docs/adr/README.md` | Modify | Link to the new records and list them |
| `docs/architecture.md` | Modify | New package names and paths, remove `iter.Seq2` as an example, shorten "What the example simplifies", and add a table that links each claim to its test |
| `docs/domain.md`, `docs/errors.md`, `docs/controller.md`, `docs/golang-library-patterns.md` | Modify | New names and paths, the token rules, and the paged response |
| `docs/usecase.md` | Modify | The new `ConfirmEmail`, the stricter storage contract, and calling an outside system without a transaction |
| `docs/repository.md` | Modify | Point to real Postgres code, add the version check, and describe pages |
| `docs/testing.md`, `docs/operations.md` | Modify | Shared storage tests, the new commands, `DATABASE_URL`, and the steps for adding an endpoint |
| `README.md` | Modify | One dependency instead of none, how to run with Postgres, and the new response |
| `internal/README.md`, `internal/domain/README.md`, `internal/usecase/README.md`, `internal/adapter/README.md` | Modify | Describe the new sub-packages |
| `internal/adapter/memory/README.md`, `internal/controller/README.md`, `cmd/server/README.md` | Modify | Interface, invariants and side effects that change |
| README.md in each new package: `domain/accounts`, `domain/notifications`, `usecase/accounts`, `usecase/notifications`, `adapter/postgres`, `adapter/mail`, `adapter/storagetest` | Create | The repo keeps one README for each code directory |

Not affected: `internal/sync/`, `cmd/README.md`, `docs/references.md`, `.gitignore` and `.claude/settings.json`.

### Verification Plan

Each goal has a named test:

| Goal | Test | How it works |
| --- | --- | --- |
| 1 | `TestStorage` in `memory` and `postgres` | Both call `storagetest.Run` |
| 2 | `TestInTxRunsAgainOnVersionConflict` in `postgres` | The callback reads a user, a second transaction changes that user, and then the callback writes. It must run twice and leave one change and one event from the callback |
| 3 | `TestConcurrentRegisterSameEmail` in `postgres` | 20 goroutines start together. One succeeds and 19 get `ErrEmailTaken` |
| 4 | `TestConcurrentConfirmSameToken` in `postgres` | Two goroutines start together, repeated 20 times with a new user. One succeeds, one gets `ErrUserNotFound`, and there is one event |
| 5 | `TestEventSurvivesKill` in `cmd/server` | The test holds the relay lock so that nothing is delivered, starts the server as a separate process, registers and kills it. It then releases the lock, starts a new process, and must receive a working token |
| 6 | `TestRedeliverySendsOneMail` in `usecase/notifications` | Deliver one event twice. There must be one mail, and its token must still work |
| 7 | `TestPagesAreComplete` in `postgres` | Read 10,000 users in pages of 100 while another goroutine registers more |
| 8 | `TestDependencyRule` and `TestForbidden` in `internal` | An import between features must fail |
| 9 | `make test` without `TEST_DATABASE_URL` | Passes, and `go test -v` shows the reason for each skipped test |
| 10 | Review of the claims table in `docs/architecture.md` | Every claim links to a test above or to a new decision record |

*   **Each new test must be seen to fail**: break the behaviour it covers, watch it fail, and restore the code.
*   **Secrets**: after a registration and a delivery, a `postgres` test searches every column of the three tables for the raw token and must not find it.
*   **Build and lint**: `go build ./...`, `make lint` and `golangci-lint run ./...`
*   **Tests**: `make test`, `make test-postgres` and `make test-oldest`, all with the race detector
*   **By hand**: register and confirm with `make run`, with and without `DATABASE_URL`

--------------------------------------------------------------------------------

*Drafted with EGM*
