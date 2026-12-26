# Test the architecture claims with Postgres and a second feature

*   **Author:** alextanhongpin
*   **Status:** Implemented
*   **Date:** 2026-12-25

--------------------------------------------------------------------------------

## Overview

This repository teaches clean architecture in Go through one small feature: a user registers, receives a token and confirms their email address. The docs make claims about how the design behaves with a real database, with several features and after a crash. The code cannot show whether those claims are true, because it has one feature and keeps all data in memory.

This design adds the parts needed to test the claims: a Postgres storage adapter, a list of undelivered events that survives a restart, a user list that is read in pages, and a Notifications feature that sends the confirmation mail when a user registers. When a claim does not hold, the result is a corrected decision record, not a workaround.

## The Problem

### How it works today

*   **Transactions**: A use case passes a function, the *callback*, to the storage adapter. The adapter runs it in a transaction and gives it a store: the methods that read and write in that transaction. If the callback returns an error, everything is rolled back. The adapter is the code that connects the use cases to one kind of storage. The only one keeps data in memory and runs one transaction at a time.
*   **Events**: `Register` creates a user with a confirmation token and saves a `UserRegistered` event in the same transaction, in a list called the *outbox*. `ConfirmEmail` saves an `EmailConfirmed` event the same way.
*   **Relay**: A loop inside the server, the *relay*, reads the outbox once a second. It passes each event to `cmd/server` and removes it when that succeeds. For `UserRegistered`, `cmd/server` prints a mail with the token. For `EmailConfirmed`, it does nothing. If an event fails, the relay stops and tries it again a second later.
*   **Token**: It works once and expires after five minutes.

### Claims without evidence

The docs ask readers to trust these claims, and nothing in the code tests them.

| # | Claim | Where it is made | Why it is unproven today |
| --- | --- | --- | --- |
| C1 | A storage adapter can be replaced without changing the domain or the use cases | [ADR-054](../adr/ADR-054-consumer-interfaces.md), [ADR-059](../adr/ADR-059-storage-adapter.md) | There has only ever been one adapter |
| C2 | A use case can own a transaction without knowing how it works, and the transaction can safely run again | [ADR-058](../adr/ADR-058-use-cases.md), [`docs/usecase.md`](../usecase.md) | Only a simulated retry in a test covers it |
| C3 | The database decides uniqueness, and the adapter translates the violation | [ADR-059](../adr/ADR-059-storage-adapter.md), [`docs/repository.md`](../repository.md) | The adapter checks first and inserts second, which the docs allow only for this adapter |
| C4 | A lock or a condition prevents lost updates when a rule depends on the current value | [`docs/repository.md`](../repository.md) | Two transactions never overlap |
| C5 | No event is lost if the outbox is as durable as the data | [ADR-062](../adr/ADR-062-outbox.md) | Stopping the process loses both |
| C6 | Handlers cope with an event that is delivered twice | [ADR-062](../adr/ADR-062-outbox.md), [`docs/usecase.md`](../usecase.md) | The only handler prints a line and remembers nothing |
| C7 | Reads stream rows, and sort, filter and page in the query | [ADR-060](../adr/ADR-060-read-models.md), [`docs/repository.md`](../repository.md) | The list is copied into memory in full, and has no pages |
| C8 | Features do not import each other. They share events, or are connected in `cmd/` | [`docs/architecture.md`](../architecture.md) | There is only one feature |

## Goals

Goals 1 to 9 are checked by automated tests, and goal 10 by review. The claims each goal tests are in brackets.

1.  **One set of storage tests passes on both adapters.** The in-memory and Postgres adapters run the same tests. The Accounts rules change only as listed under [Accounts](#accounts), and none of them mentions Postgres. (C1)
2.  **A transaction that fails the version check and runs again leaves one change and one event from its callback.** The test uses two real overlapping transactions instead of simulating the failure. (C2)
3.  **When 20 requests register the same email at the same time, one succeeds and 19 are told that the email is taken.** (C3)
4.  **When two requests confirm the same token at the same time, one succeeds and one `EmailConfirmed` event is recorded.** (C4)
5.  **An event that was saved but not delivered when the process was killed is delivered after a restart.** (C5)
6.  **An event delivered twice sends one mail.** The exceptions are listed in the non-goals. (C6)
7.  **Reading 10,000 users in pages returns each user who was there at the start exactly once, even while others register.** No request returns more than one page. (C7)
8.  **A test fails if Accounts imports Notifications, or Notifications imports Accounts.** (C8)
9.  **The example still runs and passes its other tests without a database.** Tests that need Postgres say clearly that they were skipped.
10. **Every claim in the table ends with a result.** It is backed by a named test, or its decision record is corrected, or it is marked as untested with the reason.

## Non-Goals

*   **Sending each mail exactly once.** This is not possible with an outside mail system. A second mail is sent in four cases:
    *   The process stops after the mail is sent and before that is recorded.
    *   The mail is sent, but recording it fails.
    *   The mail system accepts the mail, but its answer is late or lost.
    *   The relay loses its database connection during a send, and another server process delivers the same event.

    The result is recorded directly after the send. Tests cover the first three cases, but not the lost connection.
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
  domain/                       shared by all features: error kinds, Secret
    accounts/                   User, Email, Token, TokenHash, account events
    notifications/              Notification, its results and ErrRejected
  usecase/
    accounts/                   Register, IssueToken, ConfirmEmail, ListUsers
    notifications/              SendConfirmation
  controller/                   HTTP
  adapter/
    memory/                     storage for both features
    postgres/                   storage for both features, uses lib/pq
      pgtest/                   test helpers: a schema per test, the relay lock
    mail/                       prints mail, in place of a provider
    storagetest/                the tests that both storage adapters must pass
  sync/once/                    helper with no business meaning, unchanged
```

`internal/dependency_test.go` lists what each package may import, so it enforces both rules: layers import inwards, and features do not import each other. An adapter may import both features, because it serves both and contains no rules. Only `adapter/postgres` may import `lib/pq`.

`domain/notifications` holds only a few types. It is kept as a package so that both features have the same shape.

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

`cmd/server` translates the event. It passes Notifications the event ID and a closure, `issue`, that calls `IssueToken` in Accounts. The closure returns the address and the raw token, or says that no mail is needed because the user is already confirmed. `cmd/server` accepts an `EmailConfirmed` event and does nothing, as today.

**This is one use case calling another at run time.** `docs/usecase.md` calls that a sign of a leaked rule. Here the call cannot become an event, because the raw token must not be stored. The rule is therefore narrowed: a use case may call another feature through a function type that it declares itself and `cmd/` supplies. The import test cannot see such a call, so the result for C8 states it.

**The order matters.** Notifications checks for an earlier result before it calls `issue`. If the token were created first, an event delivered a second time would replace the hash, and the token already in the user's inbox would stop working.

Each step in the diagram commits on its own: the registration, the token hash, the result, and the removal of the event. This is what happens when delivery is interrupted:

| Interrupted after | On the next run | What the user sees |
| --- | --- | --- |
| Registration is saved | The event is delivered | One mail |
| The hash is saved | A new token replaces it | One mail |
| The mail is sent, and the process stops | A second mail with a new token is sent | Two mails, and only the newer token works |
| The mail system accepts the mail, but its answer is late or lost | The same: this cannot be told apart from a failure | Two mails, and only the newer token works |
| The mail is sent, but saving the result fails | The same | Two mails, and only the newer token works |
| The mail is sent, and the user has already confirmed | `IssueToken` finds a confirmed user, so no mail is needed | One mail |
| The result is recorded | The result is found and the event is deleted | One mail |

### Accounts

*   **Token**: `NewUser` no longer takes a token, and `UserRegistered` carries only the user ID. `IssueToken` creates a random token, stores its SHA-256 hash and returns the raw value once. The token has at least 128 random bits, so a plain hash is enough. The five-minute lifetime now starts when the token is issued, so a slow queue does not use it up.
*   **Confirming**: `ConfirmEmail` hashes the token it receives and looks the user up by hash. Confirming clears the hash, as it clears the token today, so a used token no longer finds anyone.
*   **Names**: `NewUser` rejects a name that contains control characters, such as a line break. This includes the zero byte, which Postgres cannot store.
*   **Emails**: An email may have at most 254 characters, the longest address that mail systems accept. Postgres cannot index a very long one.

### Notifications

A `Notification` records the result for one event ID: `sent` or `rejected`. It holds no address, token or user ID. The relay log links the two: `cmd/server` logs the event ID and the user ID of each delivered event. When no mail is needed, nothing is recorded, because a second delivery gives the same answer.

The raw token crosses from Accounts to Notifications as `domain.Secret`, a type that redacts itself when printed or logged, as `Token` does today.

The mail adapter reports two kinds of failure:

*   **Rejected**: the address will never work. Notifications records it and reports success to the relay, so the queue moves on.
*   **Anything else**: treated as temporary. Nothing is recorded, and the relay tries again a second later. All later events wait.

**A failing event blocks the queue until it succeeds or someone removes it.** This is the cost of delivering one event at a time.

*   `cmd/server` gives each delivery 10 seconds, so a hung send does not stop the relay forever. A mail adapter must respect the deadline.
*   Each failure is logged with the event ID.
*   To clear a stuck event, fix the cause, or delete its row from `outbox`. Deleting it means that this mail is never sent.

### Transactions

*   The Postgres adapter uses the default isolation level, *read committed*.
*   Each user row has a version number. The Postgres transaction remembers the version of every user it loaded or created. `UpdateUser` changes the row only if it still has that version, and raises it. The version never leaves the adapter, so the domain does not know about it.
*   If the version has moved on, the adapter rolls back and runs the callback again. It tries five times in total, with a random delay of 10 to 50 ms in between. After that it returns an error, and the API answers 500.
*   In both adapters, `UpdateUser` returns an error for a user that was not loaded or created in the same transaction. The in-memory adapter needs no version, because its transactions never overlap.
*   When two requests confirm one token at once, the second runs again. The first has cleared the hash, so the second finds no user and gets a 404. A reused token gets the same answer today.
*   A unique constraint decides whether an email is taken. The adapter turns the violation into `ErrEmailTaken`.
*   **The storage contract becomes stricter**: after a store method returns an error, the callback must return it. Postgres refuses to commit a failed transaction. To make use case tests catch the mistake, both adapters remember the first error, and refuse to commit if the callback returned none. One existing test commits after an error and has to change.

### Outbox and relay

*   The outbox is a table. An event is stored with its type and a JSON payload, and the adapter converts both ways.
*   One relay works at a time, even if two server processes run, for example during a restart. Each run takes a Postgres advisory lock on its own connection and releases it at the end. A process that cannot get the lock does nothing and tries again a second later.
*   The relay reads and deletes events on that same connection. If the connection is lost, Postgres releases the lock and the run ends with an error.
*   Each step delivers the event with the lowest ID that has been committed. Postgres assigns the ID before the transaction commits, so an event that commits late can be delivered after one with a higher ID. Order is therefore only guaranteed for events of one user, because the second action can only start after the first has committed.
*   An event of an unknown type is an error and blocks the queue. This matches today's behaviour.

### User list

*   `ListUsers` takes a cursor and a limit. It returns a slice and the next cursor, which is empty on the last page.
*   Users are sorted by name, then ID. The cursor is the ID of the last user returned. The query looks up that user's name and asks for the users after it, so rows added earlier in the list do not shift later pages. This works because users are never renamed or deleted. It also keeps names out of URLs and logs.
*   `GET /users` accepts `limit` (50 by default, 1 to 100) and `cursor`. A malformed value gives a 400. A well-formed cursor that matches no user gives a 422, like other broken rules.
*   **The response changes** from an array to `{"users": [...], "next": "..."}`. On the last page, `next` is an empty string. This breaks existing clients.
*   Names are compared byte by byte in both adapters. Postgres would otherwise sort by its language settings, and the adapters would disagree.

### Storage and startup

| Table | Holds | Rules |
| --- | --- | --- |
| `users` | ID, name, email, token hash, issue time, confirmation time, version | Email is unique. Token hash is unique when present |
| `outbox` | ID, type, payload, creation time | ID gives the order |
| `notifications` | Event ID, result, time | One row per event ID |

The [full schema](#schema-and-stored-events) is in the implementation plan. There is no index on names, because speed is not a goal. A large list would need one, and then a limit on the length of names.

*   If `DATABASE_URL` is set, the server uses Postgres and creates missing tables at startup. If the database cannot be reached, the server stops with an error and does not fall back to memory.
*   If it is not set, the server uses the in-memory adapter and logs that all data is lost when the process stops.
*   Changing a table or a stored event later means creating the example database again. A production system would need migrations.

### Expected result for each claim

| Claim | Expected result |
| --- | --- |
| C1 Replaceable adapter | Holds in part. No use case or domain rule mentions Postgres, but the storage contract had to become stricter. ADR-058 is corrected |
| C2 Repeatable transaction | Holds |
| C3 Database decides uniqueness | Holds |
| C4 No lost updates | A condition holds, tested with the version check. A lock is untested, because no use case needs one |
| C5 No event lost | Holds with Postgres, and still not in memory |
| C6 Repeated delivery | Holds, except in the cases listed in the non-goals |
| C7 Reads | Sorting and paging in the query hold. Streaming is dropped by choice for lists served in pages, not disproved, and ADR-060 is corrected. Filtering is untested, because nothing needs a filter |
| C8 Separate features | Holds for imports. Notifications still calls Accounts once at run time, through `cmd/`. The rule in `docs/usecase.md` is corrected |

One decision record changes for another reason. ADR-053 says to group by feature first once there is more than one feature. This design keeps layers first, which suits a small application. The advice for growing applications stays.

## Alternatives Considered

Each entry is an option that was offered for one decision and not chosen.

### Second feature: Credits

*   **Pros**: A sign-up bonus with a balance tests locking and business rules, and a duplicate delivery would do visible harm.
*   **Cons**: It needs its own balance, history and rules, which are about money rather than architecture.
*   **Reason for Rejection**: Rejected by author: Notifications replaces an existing stand-in and tests delivery through an adapter that takes the place of an outside system. The cost is that claims about rich domain rules stay unproven.

### Second feature: Activity log

*   **Pros**: The least code, and a second list to read in pages.
*   **Cons**: No rules, no locking and no outside system.
*   **Reason for Rejection**: Rejected by author: it would leave several of the claims untested.

### Layout: feature, then layer

*   **Pros**: Everything about a feature sits in one folder, as ADR-053 planned.
*   **Cons**: Every file moves, there are many small packages, and each feature needs its own storage struct, against ADR-059.
*   **Reason for Rejection**: Rejected by author: two small features do not justify the extra folders. Look at it again when most changes touch one feature in every layer, or when different teams own the features.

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

### Token: derive it from the event ID and a secret key

*   **Pros**: The raw token is still never stored, and a retry sends the same token, so a second mail does no harm.
*   **Cons**: A key must be configured, protected and rotated. Whoever has the key can compute every token.
*   **Reason for Rejection**: Raised in review, after the token decision. Not chosen because mail is only printed here, so a second mail does not justify managing a key. With a real mail provider this is worth another look. A provider's own duplicate check would only be safe with this option: otherwise it could drop the mail that has the working token.

### Transactions: serializable isolation with retry

*   **Pros**: Postgres finds conflicts itself, across several rows. No version number is needed.
*   **Cons**: More rejected transactions under load, including some that did not really conflict.
*   **Reason for Rejection**: Rejected by author: every rule here concerns a single row, which a version check covers at the default isolation level.

### Transactions: row locks

*   **Pros**: No version number and no retry.
*   **Cons**: A forgotten lock fails silently, and the retry claim (C2) would be hard to test.
*   **Reason for Rejection**: Rejected by author: a version check is enforced in one place, `UpdateUser`, instead of in each query.

### Conflict: return 409 to the client

*   **Pros**: Nothing is hidden, and there is no retry code.
*   **Cons**: The client must handle it, and nothing would ever run twice, so C2 could not be tested.
*   **Reason for Rejection**: Rejected by author: C2 is one of the claims this design sets out to test.

### Conflict: each use case decides

*   **Pros**: A use case can choose what suits it.
*   **Cons**: Retry code in the use case layer, and a choice that is easy to forget.
*   **Reason for Rejection**: Rejected by author: ADR-058 says that use cases do not know how the transaction works.

### Delivery: independent events

*   **Pros**: A failing event does not hold up others, and several processes share the work.
*   **Cons**: No order, more columns, and someone must look after events that were set aside.
*   **Reason for Rejection**: Rejected by author: delivering one event at a time is the current behaviour, and it needs no extra columns or rules for events that were set aside. The cost is that a mail outage delays everyone.

### Delivery: in order per user

*   **Pros**: Keeps order where it matters, without one user blocking another.
*   **Cons**: The query must skip every user who has a failed event, while other relays are running.
*   **Reason for Rejection**: Rejected by author: each user has only two events, and one of them needs no action.

### User list: an iterator over one page

*   **Pros**: ADR-060 stands.
*   **Cons**: The controller collects the page into a slice anyway.
*   **Reason for Rejection**: Rejected by author: streaming one page gains nothing.

### User list: an iterator over all users

*   **Pros**: An export could read on with the same method.
*   **Cons**: The page size is hidden in the adapter, and a caller can forget to stop.
*   **Reason for Rejection**: Rejected by author: no export exists.

### Driver: pgx, directly or through database/sql

*   **Pros**: More Postgres features. Both drivers report the error code and constraint name.
*   **Cons**: Several more packages in `go.mod`.
*   **Reason for Rejection**: Rejected by author: the project has no dependencies today, and `lib/pq` adds a single module.

## Non-Functional Requirements

*   **Secrets**: The database and its backups never hold a raw token. The mail stand-in still prints it to stdout, as today.
*   **Personal data**: Names and email addresses are now stored durably. The API still has no login, so the server is meant for localhost only.

## Risks & Mitigations

| Risk | Effect | Response |
| --- | --- | --- |
| A mail fails again and again | All later mail waits | Mitigated: deadline, log with the event ID, and [manual removal](#notifications) |
| An event has an unknown type | All later mail waits | Accepted: it means a programming error, and skipping it would lose the event. It is cleared the same way |
| A second mail replaces a token that already arrived | The first mail's token stops working | Accepted: the [cases are listed](#from-registration-to-mail), and the newest mail always works |
| Many slow answers from the mail system | Several mails for one user | Accepted, because mail is only printed. A real provider needs a new decision |
| A machine disappears while it holds the relay lock | No mail until Postgres notices the dead connection | Accepted: restarting Postgres releases the lock |
| Five conflicts in a row on one user | The request gets a 500 | Accepted: the client can send it again |
| `GET /users` returns a new format | Existing clients break | Accepted: the example has no known clients |
| The server is rolled back to an older version | It ignores the tables | Accepted: no earlier version stored data |

## Additional Resources

*   [Architecture](../architecture.md), [Use cases](../usecase.md) and [Repositories](../repository.md)
*   [Decision records](../adr/README.md)

## Future Improvements

*   **Resend a confirmation mail** (done after this design, as `POST /confirmation-mails`): `IssueToken` already does most of the work. It would help a user whose token has expired and who cannot register again with the same address.
*   **Independent delivery**: Let other events pass a failing one, if mail outages block users too often.

--------------------------------------------------------------------------------

## Detailed Implementation Plan

Work in five steps, in this order. Each one includes its docs, leaves the tests passing and can be merged before the next one starts.

1.  **Move packages by feature.** No change in behaviour. The claims table is added to `docs/architecture.md`, with every claim marked as untested.
2.  **Return the user list in pages**, on the in-memory adapter.
3.  **Change the token, and add Notifications and the mail adapter.** This gives results for C6 and C8.
4.  **Add the shared storage tests and the Postgres adapter.** This gives results for C1, C2, C3, C4 and C7. The server does not use Postgres yet.
5.  **Use Postgres in `cmd/server`**, and add the test that kills the server. This gives the result for C5.

### Schema and stored events

`internal/adapter/postgres/schema.sql`:

```sql
CREATE TABLE IF NOT EXISTS users (
    id              text COLLATE "C" CONSTRAINT users_pkey PRIMARY KEY,
    name            text COLLATE "C" NOT NULL,
    email           text NOT NULL CONSTRAINT users_email_key UNIQUE,
    token_hash      text CONSTRAINT users_token_hash_key UNIQUE, -- hex, NULL when there is no token
    token_issued_at timestamptz,                                 -- NULL when there is no token
    confirmed_at    timestamptz,                                 -- NULL until confirmed
    version         bigint NOT NULL DEFAULT 1
);

CREATE TABLE IF NOT EXISTS outbox (
    id         bigint GENERATED ALWAYS AS IDENTITY CONSTRAINT outbox_pkey PRIMARY KEY,
    type       text NOT NULL,
    payload    jsonb NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS notifications (
    event_id    bigint CONSTRAINT notifications_pkey PRIMARY KEY,
    result      text NOT NULL CONSTRAINT notifications_result_check CHECK (result IN ('sent', 'rejected')),
    recorded_at timestamptz NOT NULL
);
```

| Event | `type` | `payload` |
| --- | --- | --- |
| `UserRegistered` | `user_registered` | `{"user_id": "..."}` |
| `EmailConfirmed` | `email_confirmed` | `{"user_id": "..."}` |

The adapter turns a violation of `users_email_key` into `ErrEmailTaken`. Any other violation is a plain error. In Go, "no token" and "not confirmed" are the empty string and the zero time, and the adapter stores them as NULL.

### Shared declarations

These cross package boundaries, so they are fixed here. Bodies and private names are left to the implementer.

```go
// internal/domain
type Secret string // the redaction methods that Token has today

// internal/domain/accounts
type Token = domain.Secret // an alias, so the value can cross to Notifications
type TokenHash string      // hex SHA-256, empty when there is no token

func HashToken(Token) TokenHash
func NewUser(id UserID, name string, email Email) (*User, error)
func (u *User) IssueToken(hash TokenHash, now time.Time) error // ErrAlreadyConfirmed

// internal/usecase/accounts
type AccountStore interface {
	CreateUser(context.Context, *accounts.User) error                          // ErrEmailTaken
	UserByID(context.Context, accounts.UserID) (*accounts.User, error)         // ErrUserNotFound
	UserByTokenHash(context.Context, accounts.TokenHash) (*accounts.User, error) // ErrUserNotFound
	UpdateUser(context.Context, *accounts.User) error // the user must come from this transaction
	AppendEvents(context.Context, ...accounts.Event) error
}

type UserPage struct {
	Users []UserView
	Next  accounts.UserID // empty on the last page
}

type UserLister interface {
	ListUsers(ctx context.Context, after accounts.UserID, limit int) (UserPage, error) // ErrCursorUnknown
}

type Issued struct {
	Email accounts.Email
	Token accounts.Token
}

func (a *Account) IssueToken(context.Context, accounts.UserID) (Issued, error) // ErrAlreadyConfirmed, ErrUserNotFound

// internal/domain/notifications
type EventID int64
type Result string // Sent or Rejected
type Notification struct {
	EventID    EventID
	Result     Result
	RecordedAt time.Time
}

// internal/usecase/notifications
type Message struct {
	To    string
	Token domain.Secret
}

type IssueFunc func(context.Context) (msg Message, needed bool, err error)

type Mailer interface {
	SendConfirmation(context.Context, Message) error // notifications.ErrRejected
}

type Store interface {
	FindNotification(context.Context, notifications.EventID) (n notifications.Notification, found bool, err error)
	SaveNotification(context.Context, notifications.Notification) error // an error if the event has a result
}

func NewNotifier(store Store, mailer Mailer, opts ...Option) *Notifier // WithClock, as in Accounts
func (n *Notifier) SendConfirmation(context.Context, notifications.EventID, IssueFunc) error

// both storage adapters, on their DB type
func (db *DB) Relay(ctx context.Context, handle func(context.Context, notifications.EventID, accounts.Event) error) error

// internal/adapter/storagetest
type Storage struct {
	InTx          accounts.UnitOfWork
	Users         accounts.UserLister
	Notifications notifications.Store
	Relay         func(context.Context, func(context.Context, notifications.EventID, accounts.Event) error) error
}

func Run(t *testing.T, open func(*testing.T) Storage)
```

*   The domain and use case packages of a feature have the same name. The listing writes `accounts` and `notifications` for both. Real code imports the use case packages under other names, such as `accountsuc`.
*   `Storage` holds functions because Go does not convert between function types. Each adapter's test builds a small closure around `InTx`, as `cmd/server` does today, and `cmd/server` chooses between the adapters the same way.
*   The new Accounts errors are `ErrNameFormat` (kind `ErrInvalid`), `ErrCursorUnknown` (`ErrInvalid`) and `ErrAlreadyConfirmed` (`ErrConflict`). `notifications.ErrRejected` has kind `ErrInvalid`.
*   The `issue` closure in `cmd/server` turns `ErrAlreadyConfirmed` into `needed = false`. Any other error, including `ErrUserNotFound`, stops the relay at that event.
*   `FindNotification` and `SaveNotification` are single statements, so they need no unit of work.

### The relay lock

The lock is `pg_try_advisory_lock` on a dedicated connection, taken at the start of each `Relay` call and released at the end. `adapter/postgres` exports its key as a constant, so that a test can hold the same lock:

```sql
hashtextextended(current_schema() || ':outbox', 0)
```

Advisory locks belong to a whole database. The schema name in the key keeps tests in different schemas from blocking each other.

### Target Files to Create/Modify

The number is the step in which the file changes.

#### Domain

| File | Step | Action | What and why |
| --- | --- | --- | --- |
| `internal/domain/errors.go` | 1 | Modify | Keep only the four error kinds (invalid, not found, conflict, expired), which both features and the controller share |
| `internal/domain/user.go`, `value.go`, `event.go`, `user_test.go` | 1 | Move | To `internal/domain/accounts/`, so that a feature owns its types |
| `internal/domain/accounts/errors.go` | 1, 2, 3 | Create, modify | The specific Accounts errors. Step 2 adds `ErrCursorUnknown`. Step 3 adds `ErrNameFormat` and `ErrAlreadyConfirmed` |
| `internal/domain/secret.go`, `secret_test.go` | 3 | Create | `Secret`, with the redaction methods and tests that `Token` has today |
| `internal/domain/accounts/user.go` | 3 | Modify | The new `NewUser` and `IssueToken`. In `UserState`, `TokenHash` and `TokenIssuedAt` replace `Token` and `TokenSentAt` |
| `internal/domain/accounts/value.go` | 3 | Modify | `Token` becomes an alias. Add `TokenHash`, `HashToken` and the limit on email length |
| `internal/domain/accounts/event.go` | 3 | Modify | `UserRegistered` keeps only the user ID |
| `internal/domain/accounts/user_test.go` | 3 | Modify | Cover control characters, email length, issuing, issuing again, issuing after confirmation, and expiry counted from issue. `TestNewUserReportsEveryBrokenRule` no longer expects `ErrTokenRequired`. `TestTokenIsRedacted` and `TestTokenRefusesToMarshal` no longer build events or states with a token |
| `internal/domain/notifications/notification.go` | 3 | Create | The types above and `ErrRejected` |

#### Use cases

| File | Step | Action | What and why |
| --- | --- | --- | --- |
| `internal/usecase/account.go`, `account_test.go` | 1 | Move | To `internal/usecase/accounts/` |
| `internal/usecase/accounts/account.go` | 2, 3 | Modify | Step 2: `ListUsers` returns a page. Step 3: add `IssueToken`, confirm by hash, and state in the contract that a callback must return a store error |
| `internal/usecase/accounts/account_test.go` | 2, 3 | Modify | Read a page. Then read the token from `IssueToken` instead of the event. Keep the test that runs a callback twice |
| `internal/usecase/notifications/notification.go` | 3 | Create | `Notifier`. `SendConfirmation` works in this order: look for a result, issue, send, record |
| `internal/usecase/notifications/notification_test.go` | 3 | Create | With a fake `issue` and mailer: one test for each row of the "Interrupted after" table that concerns this feature, a rejected address, no mail needed, and a temporary failure that records nothing |

#### Adapters

| File | Step | Action | What and why |
| --- | --- | --- | --- |
| `internal/adapter/memory/memory.go` | 2, 3, 4 | Modify | Step 2: pages. Step 3: look up by hash and by ID, give each event an ID, store notifications. Step 4: remember the first store error, and reject an update of a user from another transaction |
| `internal/adapter/memory/memory_test.go` | 2, 3, 4 | Modify | Follow the code. In step 4 it runs the shared tests and keeps only tests of in-memory behaviour. `TestCreateUserRejectsDuplicateEmail` moves to the shared tests and no longer commits after the error |
| `internal/adapter/mail/mail.go`, `mail_test.go` | 3 | Create | A `Mailer` that prints to an `io.Writer`, replacing `sendMail`. The text stays exactly the same, because `TestRegisterAndConfirm` reads it. It rejects addresses that end in `@invalid.example`, so that a reader can try the rejected path |
| `internal/adapter/storagetest/storagetest.go` | 4 | Create | The [shared tests](#shared-storage-tests) |
| `internal/adapter/postgres/schema.sql` | 4 | Create | The schema above, embedded in the binary |
| `internal/adapter/postgres/postgres.go` | 4 | Create | `Open(ctx, url)`, which connects and creates missing tables, `InTx` with the version check and rerun, and translation of violations |
| `internal/adapter/postgres/accounts.go`, `notifications.go` | 4 | Create | The queries for each feature, on one storage struct as ADR-059 asks |
| `internal/adapter/postgres/outbox.go` | 4 | Create | Convert events to and from JSON, and relay under the lock. Errors name the event ID |
| `internal/adapter/postgres/postgres_test.go` | 4 | Create | The shared tests and the Postgres tests in the [Verification Plan](#verification-plan) |
| `internal/adapter/postgres/pgtest/pgtest.go` | 4 | Create | Test helpers that `cmd/server` can import too. One creates a schema for a test and returns a database URL with that schema in `search_path`. The other holds the relay lock. Tests are skipped with a message when `TEST_DATABASE_URL` is not set, and fail when it is set but cannot be reached |

#### Controller, command and rules

| File | Step | Action | What and why |
| --- | --- | --- | --- |
| `internal/controller/http.go` | 1, 2, 3 | Modify | Step 1: imports. Step 2: read `limit` and `cursor`, and return `users` and `next`. A bad value gives a 400 with `fields`, like other bad input. A cursor may contain only ASCII letters and digits. Step 3: the token type |
| `internal/controller/http_test.go` | 1, 2 | Modify | Imports, `stub` and the new response. Cover the default, both limits, a malformed cursor and an unknown one |
| `cmd/server/main.go` | 1, 2, 3, 5 | Modify | Step 1: imports. Step 3: translate events, supply `issue`, set the 10-second deadline and log each delivery. An unknown event is still an error. Step 5: choose the adapter. `run` takes a config struct with the address, database URL and mail writer |
| `cmd/server/main_test.go` | 2, 3, 5 | Modify | Step 2: the new response. Step 3: the delivery tests. Step 5: `TestEventSurvivesKill` and an unreachable database |
| `internal/dependency_test.go` | 1, 3, 4 | Modify | List each new package in the step that adds it. Allow `github.com/lib/pq` in `adapter/postgres` only. Add cases for one feature importing the other, in both directions |
| `go.mod`, `go.sum` | 4 | Modify, create | Add `github.com/lib/pq` v1.12.3 |
| `Makefile` | 4 | Modify | `db` runs Postgres 17 in Docker in the foreground, for use by hand. `test-postgres` starts it in the background on another port, waits until `pg_isready -h 127.0.0.1` succeeds inside the container, runs all tests with the race detector, and removes the container even after a failure. `lint` fails when `gofmt -l` lists a file; today it always passes |
| `.github/workflows/test.yml` | 4 | Create | On each push and pull request, run `make lint`, `make test-postgres` and `make test-oldest`. Without it, the Postgres tests could go unrun, because they are skipped by default |

`listening` stays the first line the server logs, because `startServer` in the tests depends on it. The warning about losing data comes after it.

#### Documentation

| File | Step | Action | What and why |
| --- | --- | --- | --- |
| `docs/architecture.md` | 1 to 5 | Modify | Step 1: package names, "Packages: by layer or by feature" and the claims table. Later steps fill in results and remove entries from "What the example simplifies". Step 2 also removes `UserLister` as the example for `iter.Seq2` |
| `docs/adr/ADR-053-package-layers.md` | 1 | Modify | Correct the decision in place, with a dated note: small applications keep layers first, and when to switch |
| `docs/adr/ADR-060-read-models.md` | 2 | Modify | Correct it in place, with a dated note: lists served in pages return a slice. Streaming stays an option for a full export |
| `docs/adr/ADR-065-events-between-features.md` | 3 | Create | `cmd/` translates events, the check comes before the token, the raw token is not stored, and the exception to the use case rule |
| `docs/adr/ADR-066-version-check.md` | 4 | Create | Version check and rerun, kept inside the adapter |
| `docs/adr/ADR-054-consumer-interfaces.md` | 3 | Modify | Add `IssueFunc` as an example next to `UnitOfWork` |
| `docs/adr/ADR-056-value-objects.md` | 3 | Modify | The redacting type is now `Secret` |
| `docs/adr/ADR-058-use-cases.md` | 4 | Modify | The stricter storage contract, and a link to ADR-066 |
| `docs/adr/ADR-062-outbox.md` | 3, 5 | Modify | Link to ADR-065. Then the durable outbox |
| `docs/adr/ADR-059-storage-adapter.md`, `ADR-064-testing.md` | 4 | Modify | The in-memory adapter is no longer the only one, and some tests use a real database |
| `docs/adr/README.md` | 3, 4 | Modify | List the new records |
| `docs/domain.md`, `docs/errors.md` | 1, 3 | Modify | Names and paths, then the token rules and new errors |
| `docs/controller.md` | 1, 2 | Modify | Names and paths, then the paged response |
| `docs/golang-library-patterns.md` | 2 | Modify | "Return `iter.Seq2[T, error]` for long or paged results" becomes long results only |
| `docs/usecase.md` | 1, 3, 4, 5 | Modify | Step 1: paths. Step 3: `ConfirmEmail`, the rule about one use case calling another, repeated delivery and the mail adapter. Step 4: the storage contract. Step 5: the durable outbox |
| `docs/repository.md` | 2, 4 | Modify | Step 2: pages. Step 4: point to the Postgres code, describe the version check as a form of the `WHERE` condition, and use the field name `Constraint` from `lib/pq` |
| `docs/testing.md` | 1, 4 | Modify | Paths, then the shared storage tests and `make test-postgres` |
| `docs/operations.md` | 1, 3, 5 | Modify | The steps for adding an endpoint, then `DATABASE_URL` and how to clear a stuck event |
| `README.md` | 1 to 5 | Modify | Links to moved files, the new response, the mail adapter, one dependency instead of none, and how to run with Postgres |
| `internal/README.md`, `internal/domain/README.md`, `internal/usecase/README.md`, `internal/adapter/README.md` | 1, 3, 4 | Modify | Describe the sub-packages as they appear |
| `internal/adapter/memory/README.md`, `internal/controller/README.md`, `cmd/server/README.md` | 1 to 5 | Modify | In each step that changes the code they describe |
| README.md in `domain/accounts`, `usecase/accounts` | 1, 2, 3 | Create, modify | The repo keeps one README for each code directory |
| README.md in `domain/notifications`, `usecase/notifications`, `adapter/mail` | 3 | Create | The same |
| README.md in `adapter/postgres`, `adapter/postgres/pgtest`, `adapter/storagetest` | 4 | Create | The same |

Not affected: `internal/sync/`, `cmd/README.md`, `docs/references.md`, `.gitignore` and `.claude/settings.json`.

### Shared storage tests

`TestStorage` in `adapter/memory` and `adapter/postgres` runs these on each adapter:

| Case | Expected result |
| --- | --- |
| The callback returns an error | No user and no event is stored |
| The callback ignores an error from the store | `InTx` returns that error and stores nothing |
| Two users with one email | `ErrEmailTaken` |
| Two users with one ID | An error that has no domain kind |
| Look up an unknown ID or hash | `ErrUserNotFound` |
| Update a user from an earlier transaction | An error, and the stored user is unchanged |
| Save and load a user | All fields are equal, with times compared to the microsecond, which is what Postgres stores |
| Pages of users whose names differ only in case, or are equal | Sorted by byte, then ID. The last page has an empty `Next` |
| An unknown cursor | `ErrCursorUnknown` |
| Three events, and the handler fails on the second | The first is removed. The next run starts with the second |
| Save two results for one event ID | The second returns an error, and the first stays |

### Verification Plan

Goals 1 to 8 have named tests. Goal 9 is checked by a command and goal 10 by review.

| Goal | Test | How it works |
| --- | --- | --- |
| 1 | `TestStorage` in `memory` and `postgres` | The table above |
| 2 | `TestInTxRunsAgainOnVersionConflict` in `postgres` | The callback reads a user, a second transaction changes that user, and then the callback writes. It must run twice and leave one change and one event from the callback |
| 3 | `TestConcurrentRegisterSameEmail` in `postgres` | 20 goroutines start together. One succeeds and 19 get `ErrEmailTaken` |
| 4 | `TestConcurrentConfirmSameToken` in `postgres` | Two goroutines start together, repeated 20 times with a new user. One succeeds, one gets `ErrUserNotFound`, and there is one event |
| 5 | `TestEventSurvivesKill` in `cmd/server` | Described below |
| 6 | `TestRedeliverySendsOneMail` in `usecase/notifications`, and `TestTokenWorksAfterRedelivery` in `cmd/server` | Deliver one event twice. There must be one mail and one call to `issue`. In `cmd/server`, the token in that mail must confirm the user |
| 7 | `TestPagesAreComplete` in `postgres` | Read 10,000 users in pages of 100 while another goroutine registers more. Every user from the start must appear exactly once, and no page may hold more than 100 |
| 8 | `TestDependencyRule` and `TestForbidden` in `internal` | The test must fail when one feature imports the other. It checks normal code, not test files |
| 9 | `make test` without `TEST_DATABASE_URL` | Passes, and `go test -v` shows the reason for each skipped test |
| 10 | Review of the claims table in `docs/architecture.md` | Every claim has one of the three results that goal 10 allows |

**`TestEventSurvivesKill`**: The test binary starts itself again as the server: `TestMain` calls `main` when a certain environment variable is set. The child gets its address and database URL from the environment, and the test reads its log from stderr and its mail from stdout.

1.  Create a schema and hold the relay lock, so that nothing is delivered.
2.  Start the server, register a user, and check that `outbox` has one row.
3.  Kill the server with SIGKILL, and release the lock.
4.  Start a new server on the same schema. It must print a mail whose token confirms the user.

These tests cover behaviour that no goal names:

| Behaviour | Test |
| --- | --- |
| Five conflicts in a row return an error and store nothing | `TestInTxGivesUp` in `postgres` |
| A second relay delivers nothing while the lock is held | `TestRelaySkipsWhileLocked` in `postgres` |
| An unknown stored event type stays first and blocks the queue | `TestRelayStopsAtUnknownEvent` in `postgres` |
| No column of any table holds the raw token after a delivery | `TestRawTokenIsNotStored` in `cmd/server`, on Postgres |
| After a rejected address, the next user still receives mail | `TestRejectedAddressDoesNotBlock` in `cmd/server` |
| An unreachable `DATABASE_URL` stops startup before `listening` | `TestRunFailsWithoutDatabase` in `cmd/server` |

Not tested on purpose: a relay connection lost during a send, and a machine that disappears while it holds the lock. Both need a network fault, and their effect is listed under [Risks & Mitigations](#risks--mitigations).

*   **Each new test must be seen to fail**: break the behaviour it covers, watch it fail, and restore the code.
*   **Commands**: `make lint`, `make test`, `make test-postgres` and `make test-oldest` (the oldest supported Go version). All tests run with the race detector.
*   **By hand**: register and confirm with `make run`. Then run `make db` in a second terminal and repeat with the `DATABASE_URL` it prints.

--------------------------------------------------------------------------------

*Drafted with EGM*
