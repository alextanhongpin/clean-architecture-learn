# Architecture

How this repository applies clean architecture in Go. The code in [`cmd/`](../cmd) and [`internal/`](../internal) follows these rules, and `internal/dependency_test.go` enforces the import rule, for third-party packages too.

## When to use it

Use layers when business rules are mixed up with storage or transport code, when the rules are complex, or when several entry points (HTTP, CLI, queue) share the same rules.

Skip them for plain CRUD. Admin APIs and bulk edits map closely to the database and have few rules, so a [transaction script](usecase.md#transaction-scripts) is shorter and easier to follow. Start with no abstraction, and add one when a second real case needs it.

## Layers

| Layer | Package | Does | May import |
| --- | --- | --- | --- |
| Domain | `internal/domain/*`, and `internal/domain` for the error kinds | Business rules, entities, value objects, domain errors and events | `domain` |
| Use case | `internal/usecase/*` | Runs one operation from start to end, owns the transaction, declares the interfaces it needs | The domain layer |
| Adapter | `internal/adapter/*` | Implements those interfaces for a database, API, cache or queue | The domain and use case layers, its driver or client |
| Controller | `internal/controller` | HTTP: parse, validate, authorize, call a use case, render | The domain and use case layers |
| Composition root | `cmd/*` | Builds the adapters and connects every layer | Everything |

Every layer may also import the standard library. Inside the domain and use case layers, `*` is a feature, and features do not import each other. There is one feature today, accounts. Its domain and use case packages are both named `accounts`, so code that imports both calls the use case one `accountsuc`.

Packages with no business meaning sit outside the layers and import none of them. Examples are `internal/sync/once` and helpers for sets, date ranges or string case. Put them under `internal/types` or `internal/sync`; see the [naming rules](golang-library-patterns.md#package-naming-conventions).

Other names you may meet for the same things:

- **Port**: an interface that a layer depends on.
- **Adapter**: the implementation. A *primary* adapter calls the application (controller, consumer, CLI). A *secondary* adapter is called by it (Postgres, mailer).
- **Application service**: a use case.

## What the example simplifies

| Simplification | Why |
| --- | --- |
| No authentication or authorization | The server is meant for localhost only. [ADR 063](adr/ADR-063-authorization.md) says where the checks belong |
| An in-memory adapter instead of a database, so its tests have no real database either | It takes the place of a Postgres adapter: it maps rows to domain types and failures to domain errors, with no dependencies |
| The adapter checks that an email is unique before it inserts | Transactions run one at a time under a lock, so nothing can insert in between |
| `GET /users` collects the list instead of streaming it | An error midway can still return an error response. The adapter yields from a snapshot |
| A duplicate user ID is a plain error, so the API answers 500 | It is a bug in the caller, not a business rule |
| Mail is a function in `cmd/server`, with no interface or adapter | `sendMail` stands in for a mail adapter by printing to stdout |

## Claims and their evidence

These docs make claims about how the design behaves with a real database, with several features and after a crash. This table says what the code shows about each one. The plan for testing them is in [the design](designs/postgres-and-notifications.md).

| # | Claim | Where it is made | Result |
| --- | --- | --- | --- |
| C1 | A storage adapter can be replaced without changing the domain or the use cases | [ADR 054](adr/ADR-054-consumer-interfaces.md), [ADR 059](adr/ADR-059-storage-adapter.md) | Untested: there has only ever been one adapter |
| C2 | A use case can own a transaction without knowing how it works, and the transaction can safely run again | [ADR 058](adr/ADR-058-use-cases.md), [Use cases](usecase.md#transactions) | Untested: a test only simulates the retry |
| C3 | The database decides uniqueness, and the adapter translates the violation | [ADR 059](adr/ADR-059-storage-adapter.md), [Repositories](repository.md#uniqueness) | Untested: the in-memory adapter checks first and inserts second |
| C4 | A lock or a condition prevents lost updates when a rule depends on the current value | [Repositories](repository.md#writes) | Untested: two transactions never overlap |
| C5 | No event is lost if the outbox is as durable as the data | [ADR 062](adr/ADR-062-outbox.md) | Untested: stopping the process loses both |
| C6 | Handlers cope with an event that is delivered twice | [ADR 062](adr/ADR-062-outbox.md), [Use cases](usecase.md#events-and-the-outbox) | Untested: the only handler prints a line and remembers nothing |
| C7 | Reads stream rows, and sort, filter and page in the query | [ADR 060](adr/ADR-060-read-models.md), [Repositories](repository.md#reads) | Untested: the list is copied into memory in full, and has no pages |
| C8 | Features do not import each other. They share events, or are connected in `cmd/` | [Packages](#packages-by-layer-or-by-feature) | Untested: there is only one feature |

## Go features that carry the design

| Go feature | What it replaces | Where to look |
| --- | --- | --- |
| A package is the layer boundary | Layer annotations and frameworks. Two files in one package are *not* two layers | `internal/dependency_test.go` |
| `internal/` | Documentation that says "do not import this" | `internal/` |
| Implicit interfaces, declared by the consumer | A shared `ports` package | `accountsuc.AccountStore`, `controller.Accounts` |
| Compile-time assertion, `var _ Port = (*Impl)(nil)` | An `implements` keyword | `adapter/memory` |
| Function types | Factories, and one-method interfaces whose implementation is a closure | `accountsuc.UnitOfWork`, `WithClock` |
| Unexported fields plus a state struct | Setters per field, builders, 80-argument constructors | `accounts.User`, `accounts.UserState` |
| Defined types | Primitive obsession | `accounts.UserID`, `accounts.Email` |
| `fmt.Formatter`, `slog.LogValuer`, `encoding.TextMarshaler` | Remembering to redact secrets | `accounts.Token` |
| Interface with an unexported method | Enums or class hierarchies for a closed set | `accounts.Event` |
| Error wrapping, `errors.Is`, `errors.Join` | Error codes and custom aggregate errors | `domain/errors.go`, `accounts.NewUser` |
| `iter.Seq2` | Loading a whole table into a slice, or leaking `*sql.Rows` | `accountsuc.UserLister`, although the example [collects the list](#what-the-example-simplifies) |
| Generics | A copy of decode, validate and encode in each handler | `controller.handle`, `once.Group` |
| `ServeMux` patterns such as `"POST /users"` | A router dependency | `controller.New` |
| Useful zero value | A constructor that only makes a map | `memory.DB`, `once.Group` |
| `testing/synctest` | Sleeping in concurrent tests | `internal/sync/once` |

Generics and iterators have a cost for the reader. Use them when they remove repeated code or a real memory problem, not by default.

### Function types are invariant

`memory.DB.InTx` takes `func(context.Context, *memory.Tx) error`. The use case needs `func(context.Context, AccountStore) error`. Go does not convert between them, even though `*Tx` implements `AccountStore`. A small closure in `cmd/server/main.go` bridges the two, so neither package has to know about the other's type.

## Packages: by layer or by feature

This example keeps the layers at the top and splits the domain and the use cases by feature:

```
internal/
  domain/      error kinds, shared by all features
    accounts/
  usecase/
    accounts/
  adapter/     memory/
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

Features should not import each other. Let one publish an event that the other handles, or connect them in `cmd/`.

Name a package after what it provides. If it converts between two things, name the conversion: `html2md`, not a `ToMarkdown` function in `html`.

## Mapping between layers

Each layer may have its own types, but do not add one that only repeats another.

- An adapter converts its rows or API responses to domain types.
- A controller converts requests to use case arguments, and results to responses.
- The outer layer always does the conversion. The inner layer never learns the outer type.
- Parse at the edge. A repository should receive an `accounts.UserID`, not parse a string.

If adding one field means editing four identical structs, you have too many types.
