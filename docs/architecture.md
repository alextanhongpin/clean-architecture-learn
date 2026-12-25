# Architecture

How this repository applies clean architecture in Go. The code in [`cmd/`](../cmd) and [`internal/`](../internal) follows these rules, and `internal/dependency_test.go` enforces the import rule, for third-party packages too.

## When to use it

Use layers when business rules are mixed up with storage or transport code, when the rules are complex, or when several entry points (HTTP, CLI, queue) share the same rules.

Skip them for plain CRUD. Admin APIs and bulk edits map closely to the database and have few rules, so a [transaction script](usecase.md#transaction-scripts) is shorter and easier to follow. Start with no abstraction, and add one when a second real case needs it.

## Layers

| Layer | Package | Does | May import |
| --- | --- | --- | --- |
| Domain | `internal/domain` | Business rules, entities, value objects, domain errors and events | Standard library |
| Use case | `internal/usecase` | Runs one operation from start to end, owns the transaction, declares the interfaces it needs | `domain` |
| Adapter | `internal/adapter/*` | Implements those interfaces for a database, API, cache or queue | `domain`, `usecase`, its driver or client |
| Controller | `internal/controller` | HTTP: parse, validate, authorize, call a use case, render | `domain`, `usecase` |
| Composition root | `cmd/*` | Builds the adapters and connects every layer | Everything |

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

## Go features that carry the design

| Go feature | What it replaces | Where to look |
| --- | --- | --- |
| A package is the layer boundary | Layer annotations and frameworks. Two files in one package are *not* two layers | `internal/dependency_test.go` |
| `internal/` | Documentation that says "do not import this" | `internal/` |
| Implicit interfaces, declared by the consumer | A shared `ports` package | `usecase.AccountStore`, `controller.Accounts` |
| Compile-time assertion, `var _ Port = (*Impl)(nil)` | An `implements` keyword | `adapter/memory` |
| Function types | Factories, and one-method interfaces whose implementation is a closure | `usecase.UnitOfWork`, `WithClock` |
| Unexported fields plus a state struct | Setters per field, builders, 80-argument constructors | `domain.User`, `domain.UserState` |
| Defined types | Primitive obsession | `domain.UserID`, `domain.Email` |
| `fmt.Formatter`, `slog.LogValuer`, `encoding.TextMarshaler` | Remembering to redact secrets | `domain.Token` |
| Interface with an unexported method | Enums or class hierarchies for a closed set | `domain.Event` |
| Error wrapping, `errors.Is`, `errors.Join` | Error codes and custom aggregate errors | `domain/errors.go`, `domain.NewUser` |
| `iter.Seq2` | Loading a whole table into a slice, or leaking `*sql.Rows` | `usecase.UserLister`, although the example [collects the list](#what-the-example-simplifies) |
| Generics | A copy of decode, validate and encode in each handler | `controller.handle`, `once.Group` |
| `ServeMux` patterns such as `"POST /users"` | A router dependency | `controller.New` |
| Useful zero value | A constructor that only makes a map | `memory.DB`, `once.Group` |
| `testing/synctest` | Sleeping in concurrent tests | `internal/sync/once` |

Generics and iterators have a cost for the reader. Use them when they remove repeated code or a real memory problem, not by default.

### Function types are invariant

`memory.DB.InTx` takes `func(context.Context, *memory.Tx) error`. The use case needs `func(context.Context, AccountStore) error`. Go does not convert between them, even though `*Tx` implements `AccountStore`. A small closure in `cmd/server/main.go` bridges the two, so neither package has to know about the other's type.

## Packages: by layer or by feature

This example groups by layer, because it has one feature. As an application grows, group by feature first:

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
- Parse at the edge. A repository should receive a `domain.UserID`, not parse a string.

If adding one field means editing four identical structs, you have too many types.
