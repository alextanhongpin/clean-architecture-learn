# Architecture

How this repository applies clean architecture in Go. The code in [`cmd/`](../cmd) and [`internal/`](../internal) follows these rules, and `internal/dependency_test.go` enforces the import rule, for third-party packages too.

## When to use it

Use layers when business rules are mixed up with storage or transport code, when the rules are complex, or when several entry points (HTTP, CLI, queue) share the same rules.

Skip them for plain CRUD. Admin APIs and bulk edits map closely to the database and have few rules, so a [transaction script](usecase.md#transaction-scripts) is shorter and easier to follow. Start with no abstraction, and add one when a second real case needs it.

## Layers

| Layer | Package | Does | May import |
| --- | --- | --- | --- |
| Domain | `internal/domain/*`, and `internal/domain` for the error kinds and `Secret` | Business rules, entities, value objects, domain errors and events | `domain` |
| Use case | `internal/usecase/*` | Runs one operation from start to end, owns the transaction, declares the interfaces it needs | The domain layer |
| Adapter | `internal/adapter/*` | Implements those interfaces for a database, API, cache or queue | The domain and use case layers, its driver or client |
| Controller | `internal/controller` | HTTP: parse, validate, authorize, call a use case, render | The domain and use case layers |
| Composition root | `cmd/*` | Builds the adapters and connects every layer | Everything |

Every layer may also import the standard library. Inside the domain and use case layers, `*` is a feature, and features do not import each other. There are two: accounts and notifications. The domain and use case packages of a feature have the same name, so code that imports both calls the use case one `accountsuc` or `notificationsuc`.

Packages with no business meaning sit outside the layers and import none of them. Examples are `internal/sync/once` and helpers for sets, date ranges or string case. Put them under `internal/types` or `internal/sync`; see the [naming rules](golang-library-patterns.md#package-naming-conventions).

[ADR 067](adr/ADR-067-original-clean-architecture.md) lists where this differs from the original clean architecture, and why.

Other names you may meet for the same things:

- **Port**: an interface that a layer depends on.
- **Adapter**: the implementation. A *primary* adapter calls the application (controller, consumer, CLI). A *secondary* adapter is called by it (Postgres, mailer).
- **Application service**: a use case.

## What the example simplifies

| Simplification | Why |
| --- | --- |
| No authentication or authorization | The server is meant for localhost only. [ADR 063](adr/ADR-063-authorization.md) says where the checks belong |
| Without `DATABASE_URL`, the server keeps its data in memory | You can run it without a database. All data is then lost when the process stops, and the server logs a warning. [Set the variable](operations.md#configuration) to use Postgres |
| The server creates missing tables, but never changes one | Changing a table or a stored event means creating the example database again. A production system needs migrations |
| The in-memory adapter checks that an email is unique before it inserts | Transactions run one at a time under a lock, so nothing can insert in between |
| A duplicate user ID is a plain error, so the API answers 500 | It is a bug in the caller, not a business rule |
| Only `POST /confirmation-mails` has a limit on requests, and it is kept in memory | It is the endpoint that can send mail to anyone again and again. A public service needs limits on the others too, often in front of the server. [What this limit does not cover](#what-asking-for-a-new-mail-does-not-cover) |
| Mail is printed to stdout, with the raw token | `adapter/mail` takes the place of a mail provider. It rejects addresses that end in `@invalid.example`, so that you can try that path |

### What asking for a new mail does not cover

Anyone may call `POST /confirmation-mails` with any address. The domain refuses a new mail while the last token works, so normally an address gets at most one mail in five minutes. The controller adds two limits, because a request does not change the user, and the domain would accept several before the first mail is sent:

- **Per address:** one request a minute, whoever asks. It counts unknown and confirmed addresses too, so a 429 does not show who is registered.
- **Per client:** 10 requests at once, and then one every six seconds. A client is an IPv4 address or an IPv6 /64 network.

What remains open:

- **Several servers, or a restart.** Each server counts for itself and forgets its counts when it stops. So two requests at once to two servers can still send two mails. A firm limit would have to store when the user last asked, which needs a new column.
- **Mail that is held up.** The token is only replaced when the event is delivered. If mail fails for an hour, a request every minute leaves up to 60 events, and each sends a mail afterwards. Only the token in the last one works.
- **A proxy in front of the server.** All its clients then share one address, and one limit. The controller ignores `X-Forwarded-For`, because anyone can set it. Behind a proxy, set the limit per client there.
- **Many clients.** Somebody with many IP addresses gets around the limit per client, but not the one per address.
- **Refusals caused by others.** Somebody who keeps asking for an address can make its owner get a 429. The owner then still gets the mail, because the other request is accepted in their place. The 429 also shows that somebody asked for this address in the last minute.
- **Mail that nobody asked for.** A stranger who knows the address of an unconfirmed user can have a mail sent to it every five minutes. Each new mail replaces the token before it. A stranger cannot replace a token that still works, except in the first two cases above. The stranger never sees a token.
- **Time.** The answer has the same status and body for every well-formed address, but only an accepted request writes to the database. The time to answer may therefore show that an address is registered and waiting. This was not measured.
- **Registration tells anyway.** `POST /users` answers 409 "email is taken" for a registered address.
- **A failing database.** The answer is then 500, for every address.

## Claims and their evidence

These docs make claims about how the design behaves with a real database, with several features and after a crash. This table says what the code shows about each one. The plan for testing them is in [the design](designs/postgres-and-notifications.md).

| # | Claim | Where it is made | Result |
| --- | --- | --- | --- |
| C1 | A storage adapter can be replaced without changing the domain or the use cases | [ADR 054](adr/ADR-054-consumer-interfaces.md), [ADR 059](adr/ADR-059-storage-adapter.md) | Holds in part. `TestStorage` in `adapter/memory` and `adapter/postgres` runs the same tests on both adapters, and no use case or domain rule mentions Postgres. But the storage contract had to become stricter: a callback must return every error from the store, and may only update a user from its own transaction. ADR 058 is corrected |
| C2 | A use case can own a transaction without knowing how it works, and the transaction can safely run again | [ADR 058](adr/ADR-058-use-cases.md), [Use cases](usecase.md#transactions) | Holds. In `TestInTxRunsAgainOnVersionConflict` in `adapter/postgres`, two real transactions overlap. The callback runs twice and leaves one change and one event. `TestInTxGivesUp` shows that five conflicts in a row store nothing |
| C3 | The database decides uniqueness, and the adapter translates the violation | [ADR 059](adr/ADR-059-storage-adapter.md), [Repositories](repository.md#uniqueness) | Holds with Postgres. In `TestConcurrentRegisterSameEmail` in `adapter/postgres`, 20 requests register one email: one succeeds and 19 get `ErrEmailTaken`. The in-memory adapter still checks first and inserts second |
| C4 | A lock or a condition prevents lost updates when a rule depends on the current value | [Repositories](repository.md#writes) | A condition holds: the [version check](adr/ADR-066-version-check.md), tested by `TestConcurrentConfirmSameToken` in `adapter/postgres`. No use case needs a lock. One is tested in the learning guide's [wallets example](guide/examples/wallets) |
| C5 | No event is lost if the outbox is as durable as the data | [ADR 062](adr/ADR-062-outbox.md) | Holds with Postgres when the server process is killed. In `TestEventSurvivesKill` in `cmd/server`, a user registers and the server is killed with SIGKILL before the event is delivered. After a restart the mail arrives, and its token works. Not in memory, where stopping the process loses both. Untested: a kill during a delivery, and a crash of Postgres or its machine |
| C6 | Handlers cope with an event that is delivered twice | [ADR 062](adr/ADR-062-outbox.md), [Use cases](usecase.md#events-and-the-outbox) | Holds, [except in four cases](#when-a-second-mail-is-sent). `TestRedeliverySendsOneMail` in `usecase/notifications` and `TestTokenWorksAfterRedelivery` in `cmd/server` deliver one event twice. `TestNewMailAfterTokenExpired` in `cmd/server` does the same for a new mail, on both storage adapters |
| C7 | Reads sort, filter and page in the query | [ADR 060](adr/ADR-060-read-models.md), [Repositories](repository.md#reads) | Sorting and paging in the query hold. In `TestPagesAreComplete` in `adapter/postgres`, pages of 100 return each of 10,000 users exactly once while others register. Streaming was dropped by choice for lists served in pages, not disproved, and ADR 060 is corrected. Filtering is untested, because nothing needs a filter |
| C8 | Features do not import each other. They share events, or are connected in `cmd/` | [Packages](#packages-by-layer-or-by-feature) | Holds for imports: `TestDependencyRule` and `TestForbidden` in `internal`. Notifications still calls Accounts once at run time, through `cmd/`, and no test can see that. The rule in [Use cases](usecase.md#responsibilities) is corrected |

### When a second mail is sent

Sending each mail exactly once is not possible with an outside mail system. An event that is delivered twice sends a second mail when:

- the process stops after the mail is sent and before that is recorded
- the mail is sent, but recording it fails
- the mail system accepts the mail, but its answer is late or lost
- the relay loses its database connection during a send, and another server process delivers the same event

Only the token in the newest mail works. `TestSecondMailWhenResultIsLost` in `usecase/notifications` covers the first three cases. The last one is untested, because it needs a network fault. It cannot happen with the in-memory adapter.

## Go features that carry the design

| Go feature | What it replaces | Where to look |
| --- | --- | --- |
| A package is the layer boundary | Layer annotations and frameworks. Two files in one package are *not* two layers | `internal/dependency_test.go` |
| `internal/` | Documentation that says "do not import this" | `internal/` |
| Implicit interfaces, declared by the consumer | A shared `ports` package | `accountsuc.AccountStore`, `controller.Accounts` |
| Compile-time assertion, `var _ Port = (*Impl)(nil)` | An `implements` keyword | `adapter/memory`, `adapter/postgres` |
| Function types | Factories, and one-method interfaces whose implementation is a closure | `accountsuc.UnitOfWork`, `notificationsuc.IssueFunc`, `WithClock` |
| Unexported fields plus a state struct | Setters per field, builders, 80-argument constructors | `accounts.User`, `accounts.UserState` |
| Defined types | Primitive obsession | `accounts.UserID`, `accounts.Email` |
| `fmt.Formatter`, `slog.LogValuer`, `encoding.TextMarshaler` | Remembering to redact secrets | `domain.Secret` |
| Interface with an unexported method | Enums or class hierarchies for a closed set | `accounts.Event` |
| Error wrapping, `errors.Is`, `errors.Join` | Error codes and custom aggregate errors | `domain/errors.go`, `accounts.NewUser` |
| `iter.Seq2` | Loading a whole table into a slice, or leaking `*sql.Rows` | Not in the example, which [reads lists in pages](repository.md#reads). It suits a full export |
| Generics | A copy of decode, validate and encode in each handler | `controller.handle`, `once.Group` |
| `ServeMux` patterns such as `"POST /users"` | A router dependency | `controller.New` |
| Useful zero value | A constructor that only makes a map | `memory.DB`, `once.Group` |
| `testing/synctest` | Sleeping in concurrent tests | `internal/sync/once` |

Generics and iterators have a cost for the reader. Use them when they remove repeated code or a real memory problem, not by default.

### Function types are invariant

`memory.DB.InTx` takes `func(context.Context, *memory.Tx) error`. The use case needs `func(context.Context, AccountStore) error`. Go does not convert between them, even though `*Tx` implements `AccountStore`. A small closure in `cmd/server/main.go` bridges the two, one for each storage adapter, so neither package has to know about the other's type.

## Packages: by layer or by feature

This example keeps the layers at the top and splits the domain and the use cases by feature:

```
internal/
  domain/      error kinds and Secret, shared by all features
    accounts/  notifications/
  usecase/
    accounts/  notifications/
  adapter/     memory/  postgres/  mail/
  controller/
```

This suits a small application, and the compiler keeps the layers of each feature apart. Adapters and the controller are not split, because they serve every feature and hold no business rules.

Group by feature first when most changes touch one feature in every layer, or when different teams own the features:

```
internal/
  account/   domain.go  usecase.go  store.go  http.go
  billing/   ...
```

A feature completes the sentence "I want to…". Keeping its code in one package means fewer type conversions and smaller diffs. The price is that the compiler no longer keeps its layers apart, so split a feature into sub-packages once its rules are complex.

Features should not import each other. Let one publish an event that the other handles, or connect them in `cmd/`. The example does both: `cmd/server` passes the `UserRegistered` and `ConfirmationRequested` events to Notifications, together with a function that gets the token from Accounts. [ADR 065](adr/ADR-065-events-between-features.md) says why.

Name a package after what it provides. If it converts between two things, name the conversion: `html2md`, not a `ToMarkdown` function in `html`.

## Mapping between layers

Each layer may have its own types, but do not add one that only repeats another.

- An adapter converts its rows or API responses to domain types.
- A controller converts requests to use case arguments, and results to responses.
- The outer layer always does the conversion. The inner layer never learns the outer type.
- Parse at the edge. A repository should receive an `accounts.UserID`, not parse a string.

If adding one field means editing four identical structs, you have too many types.
