# Drift report, 2026-12-25

Compares `docs/` with the Go code at commit `042e972`. `docs/adr/README.md` is an index, so it was skipped. Advice that starts with a condition that does not apply here ("if you have several…") was not counted as drift.

## docs/architecture.md

*   **[Medium] Unexplained deviation**: The import test does not stop a layer from importing a third-party package. The domain could import a database driver and the test would still pass.
    *   Design: docs/architecture.md:3 "`internal/dependency_test.go` enforces the import rule", and docs/architecture.md:15 limits the domain to the standard library
    *   Code: internal/dependency_test.go:43 checks only imports that start with this module's own path. Confirmed on a copy: `domain` importing `github.com/lib/pq` passed the test
    *   Priority: A reader who trusts the test would believe the innermost layer is protected when it is not.
    *   Proposed action: Code change
*   **[Medium] Unexplained deviation**: The doc says function types replace one-method interfaces, but `UserLister` is a one-method interface. The same table uses it as an example of another feature.
    *   Design: docs/architecture.md:37 "Function types \| One-method interfaces and factories"; docs/architecture.md:43 names `usecase.UserLister`
    *   Code: internal/usecase/account.go:40-42
    *   Priority: The doc and the example give opposite advice, so a reader cannot tell which to copy.
    *   Proposed action: Design correction
*   **[Low] Intentional deviation**: `iter.Seq2` is said to replace loading a whole table into a slice, but the list is copied into a slice twice: in the adapter and in the controller.
    *   Design: docs/architecture.md:43
    *   Code: internal/adapter/memory/memory.go:66 and internal/controller/http.go:99-106
    *   Record: internal/controller/README.md, "Invariants": every user is collected so that an error midway returns an error response. internal/adapter/memory/memory.go:62 says the adapter yields a snapshot
    *   Priority: The interface still allows streaming; only this adapter and handler do not use it.
    *   Proposed action: Accept deviation
*   **[Low] Intentional deviation**: The controller layer does not authorize.
    *   Design: docs/architecture.md:18 "HTTP: parse, validate, authorize, call a use case, render"
    *   Code: internal/controller/http.go:31-38 registers routes with no check; searches for `Authorization`, `jwt` and `session` in Go files found nothing
    *   Record: docs/adr/ADR-063-authorization.md:11 "The example has no authentication"; README.md:30
    *   Priority: The gap is stated in the README and an ADR.
    *   Proposed action: Accept deviation

## docs/controller.md

*   **[Medium] Missing implementation**: There are no liveness or readiness endpoints.
    *   Design: docs/controller.md:44 "Expose liveness (the process runs) and readiness (it can serve)"
    *   Code: internal/controller/http.go:34-36 has three routes; searches for `health`, `healthz`, `readyz`, `liveness` and `readiness` in Go files found nothing
    *   Priority: A reader who deploys the example would have nothing for an orchestrator to probe.
    *   Proposed action: Design correction
*   **[Medium] Missing implementation**: Rate, errors and duration are not measured, and successful operations are not logged.
    *   Design: docs/controller.md:45-46
    *   Code: internal/controller/http.go:156 and :167 log only unknown errors and failed writes; searches for `metric`, `prometheus`, `expvar` and `histogram` in Go files found nothing
    *   Priority: A known 4xx error or a successful request leaves no trace, which the doc says it should.
    *   Proposed action: Design correction
*   **[Low] Intentional deviation**: There is no authentication middleware, role check or ownership check.
    *   Design: docs/controller.md:7 and docs/controller.md:30-32
    *   Code: internal/controller/http.go:31-38; searches for `Authorization`, `jwt`, `session` and `AccessControl` in Go files found nothing
    *   Record: docs/adr/ADR-063-authorization.md:11; README.md:30
    *   Priority: The gap is stated in an ADR and the README.
    *   Proposed action: Accept deviation
*   **[Low] Missing implementation**: Versioning, middleware and localization are listed as controller duties, and the example has none.
    *   Design: docs/controller.md:7
    *   Code: internal/controller/http.go:31-38; searches for `middleware`, `/v1`, `locale` and `Accept-Language` in Go files found nothing
    *   Priority: The doc describes who owns them, so nothing breaks, but it does not say that the example leaves them out.
    *   Proposed action: Design correction
*   **[Low] Unexplained deviation**: `GET /users` is not a plain typed function and does not go through `handle`. It calls `respond` and `fail` itself.
    *   Design: docs/controller.md:13 "Decoding, validation, encoding and error mapping are written once, and each endpoint is a plain function"
    *   Code: internal/controller/http.go:35 and :98-108
    *   Priority: It has no body to decode and shares the same helpers, so only the word "each" is wrong.
    *   Proposed action: Design correction

## docs/domain.md

*   **[Medium] Intentional deviation**: `Token` is a defined type that does not work with JSON: marshalling it returns an error.
    *   Design: docs/domain.md:86 "It works with `==`, map keys, JSON and SQL without extra code"
    *   Code: internal/domain/value.go:47-49
    *   Record: internal/domain/value.go:44-46; commit 19ffcea
    *   Priority: A reader who writes a JSON outbox would expect `UserRegistered` to marshal, and it fails at run time.
    *   Proposed action: Design correction
*   **[Low] Unexplained deviation**: `UserID` and `Token` have no `Validate` method. `NewUser` checks for an empty token inline and never checks the ID.
    *   Design: docs/domain.md:86-87
    *   Code: internal/domain/value.go:13 and :31, internal/domain/user.go:42-44; a search for `Validate(` methods found only `Email.Validate`
    *   Priority: The use case generates both values, so an invalid one is unlikely.
    *   Proposed action: Design correction
*   **[Low] Missing implementation**: `OrderQuota`, `Expenses`, `CanCheckout` and `PaymentMethodMustBeActive` do not exist, and the doc does not say they are made-up examples.
    *   Design: docs/domain.md:62-69, :72, :104 and :107
    *   Code: Searches for each name in Go files found nothing
    *   Priority: They read as illustrations, but a reader may look for them in the code.
    *   Proposed action: Design correction

## docs/errors.md

*   **[Low] Intentional deviation**: A duplicate user ID is a constraint violation that the adapter does not turn into a domain error, so the API answers 500.
    *   Design: docs/errors.md:23
    *   Code: internal/adapter/memory/memory.go:115-117
    *   Record: internal/adapter/memory/memory.go:111-112; commit 042e972
    *   Priority: IDs are generated by the server, so a duplicate is a bug and 500 is the right answer.
    *   Proposed action: Accept deviation
*   **[Low] Unexplained deviation**: A field with the wrong JSON type is reported as a malformed body, without the field name.
    *   Design: docs/errors.md:46-47 lists "wrong type" and says input validation reports "every bad field, by name"
    *   Code: internal/controller/http.go:120-122
    *   Priority: The status is correct; only the detail is missing.
    *   Proposed action: Design correction
*   **[Low] Unexplained deviation**: No domain or use case code matches a specific error. Only tests do.
    *   Design: docs/errors.md:14 "The domain and use cases match the specific error"
    *   Code: Searches for `errors.Is` and `errors.As` in non-test files of `internal/domain` and `internal/usecase` found nothing
    *   Priority: Line 24 of the same doc says the use case returns errors as they are, so the two lines only need to agree.
    *   Proposed action: Design correction

## docs/golang-library-patterns.md

*   **[Low] Missing implementation**: `once.Group` has no `Example` function and no benchmark.
    *   Design: docs/golang-library-patterns.md:121 and :138
    *   Code: Searches for `func Example` and `func Benchmark` in Go files found nothing
    *   Priority: `once.Group` is internal, and the checklist is for packages that others import.
    *   Proposed action: Code change
*   **[Low] Missing implementation**: No test covers a function that returns an error, although keeping errors is a documented guarantee.
    *   Design: docs/golang-library-patterns.md:118 "Test cancellation and errors as well as success"; :91 "keeps every result, errors included"
    *   Code: internal/sync/once/once_test.go:13, :42 and :61 cover success, cancellation and panic only
    *   Priority: The code is correct today, but a change could break the guarantee unnoticed.
    *   Proposed action: Code change
*   **[Low] Missing implementation**: The comments on `once.Group` do not say that it is safe for concurrent use.
    *   Design: docs/golang-library-patterns.md:137
    *   Code: internal/sync/once/once.go:15-16 and :27-29
    *   Priority: The package comment says it coordinates goroutines, so a reader can work it out.
    *   Proposed action: Code change
*   **[Low] Missing implementation**: `types/stringcase`, `types/set`, `sync/ratelimit` and `dsync/*` do not exist here.
    *   Design: docs/golang-library-patterns.md:96-98
    *   Code: `internal/types` and `internal/dsync` do not exist, and `internal/sync` contains only `once`
    *   Priority: The doc calls them examples, but mixes them with `sync/once`, which does exist.
    *   Proposed action: Design correction
*   **[Low] Missing implementation**: Nothing in the repository tests with Go 1.25, the version set in `go.mod`.
    *   Design: docs/golang-library-patterns.md:126 "the oldest version you test with"
    *   Code: go.mod:3; there is no `.github` directory or other CI configuration, and Makefile:7 uses whichever Go is installed
    *   Priority: A newer standard library function could be used by mistake without anyone noticing.
    *   Proposed action: Code change

## docs/operations.md

*   **[Low] Missing implementation**: No document says how to add an endpoint from start to end, or who to ask.
    *   Design: docs/operations.md:23 and :25
    *   Code: README.md:32-40 explains how to read the code; searches for adding an endpoint, maintainers and contacts in Markdown files found only operations.md itself, and there is no CODEOWNERS file
    *   Priority: The project is small enough to follow by reading, but the doc sets this as its own standard.
    *   Proposed action: Design correction

## docs/references.md

No drift detected

## docs/repository.md

*   **[Medium] Missing implementation**: There is no paging or filtering. `GET /users` returns every user.
    *   Design: docs/repository.md:55 "Sort, filter and page in the query"
    *   Code: internal/usecase/account.go:41 takes no limit or cursor; internal/adapter/memory/memory.go:63-83; searches for `limit`, `offset`, `cursor` and `page` in the layers found nothing
    *   Priority: A Postgres adapter written to the same interface would have to read the whole table.
    *   Proposed action: Code change
*   **[Low] Intentional deviation**: Email uniqueness is checked with a scan and then an insert, which the doc says not to do.
    *   Design: docs/repository.md:34 "Do not check first and then insert"
    *   Code: internal/adapter/memory/memory.go:118-123
    *   Record: internal/adapter/memory/memory.go:41-42 says transactions run one at a time; :111 says `CreateUser` enforces the unique email
    *   Priority: It is safe here because transactions run one at a time under a lock.
    *   Proposed action: Accept deviation
*   **[Low] Intentional deviation**: The only adapter is in memory, so `postgres.DB`, the constraint translation and row locking have no code behind them.
    *   Design: docs/repository.md:9, :30 and :36-40
    *   Code: A search for `postgres` in non-test Go code found only a comment, at internal/adapter/memory/memory.go:2
    *   Record: internal/adapter/memory/memory.go:1-3; README.md:30
    *   Priority: The package comment and README say so.
    *   Proposed action: Accept deviation
*   **[Low] Missing implementation**: `CreateProduct` does not exist.
    *   Design: docs/repository.md:7
    *   Code: A search for `CreateProduct` in Go files found nothing
    *   Priority: It is clearly an example, next to the real `CreateUser`.
    *   Proposed action: Design correction

## docs/testing.md

*   **[Low] Unexplained deviation**: The whole-system row has no example, but such tests now exist. They also leave out the critical path: registering and confirming over HTTP.
    *   Design: docs/testing.md:12 "A few critical paths", with an empty example
    *   Code: cmd/server/main_test.go:15 and :31 test the port and `GET /users` only
    *   Priority: The doc is out of date, and the path is covered in parts by the lower layers.
    *   Proposed action: Design correction
*   **[Low] Missing implementation**: The adapter tests do not cover user order, `UpdateUser` for a missing user, or a duplicate email.
    *   Design: docs/testing.md:9 "for queries, constraints and rollback"
    *   Code: internal/adapter/memory/memory_test.go:12, :30 and :62 cover rollback, relay and duplicate IDs. The duplicate email is tested only through the use case, at internal/usecase/account_test.go:71
    *   Priority: These are the behaviours a real adapter would have to match.
    *   Proposed action: Code change
*   **[Low] Missing implementation**: The test helper `createUser(t, db, edit...)` does not exist, nor do `createItem` and `createProduct`. Adapter tests build their data inline.
    *   Design: docs/testing.md:22-28
    *   Code: internal/adapter/memory/memory_test.go:16 and :66; searches for `createUser(` and `createItem` in Go files found nothing
    *   Priority: With three adapter tests, a helper would save little.
    *   Proposed action: Design correction
*   **[Low] Intentional deviation**: The adapter is not tested against a real database, because there is none.
    *   Design: docs/testing.md:9
    *   Code: internal/adapter/memory/memory_test.go
    *   Record: internal/adapter/memory/memory.go:1-3
    *   Priority: The in-memory adapter is the real one in this example.
    *   Proposed action: Accept deviation

## docs/usecase.md

*   **[Medium] Unexplained deviation**: `UserLister` has a single method but is an interface, not a function type.
    *   Design: docs/usecase.md:49 "For a dependency with a single method, use a function type"
    *   Code: internal/usecase/account.go:40-42
    *   Priority: The rule is stated without exceptions and the main example breaks it.
    *   Proposed action: Design correction
*   **[Medium] Intentional deviation**: Events are lost if the process stops before they are delivered. The outbox is in memory, and shutdown does not wait for the relay.
    *   Design: docs/usecase.md:68-72 presents the outbox as the way not to lose an email
    *   Code: internal/adapter/memory/memory.go:30, cmd/server/main.go:70-72 and :81-82
    *   Record: cmd/server/README.md, "Invariants": undelivered events are lost; README.md:30
    *   Priority: A user can get a 201 and never receive a token, which is the problem the outbox should solve.
    *   Proposed action: Design correction
*   **[Low] Unexplained deviation**: `sendMail` does nothing to handle a repeated event; it prints the token again.
    *   Design: docs/usecase.md:74 "handlers must be safe to repeat"
    *   Code: cmd/server/main.go:92-97
    *   Priority: A second copy of the same token does no harm.
    *   Proposed action: Design correction
*   **[Low] Intentional deviation**: Sending mail has no interface in domain terms and no adapter package. A function in `cmd/server` does it.
    *   Design: docs/usecase.md:96
    *   Code: cmd/server/main.go:92-102
    *   Record: cmd/server/main.go:91
    *   Priority: It is a stand-in with one caller.
    *   Proposed action: Accept deviation
*   **[Low] Missing implementation**: `Library.BlockMember` and `LibrarianID` do not exist, and the doc does not say they are made-up examples.
    *   Design: docs/usecase.md:87-89
    *   Code: Searches for `BlockMember` and `LibrarianID` in Go files found nothing
    *   Priority: It reads as an illustration, although the first snippet in the doc is real code.
    *   Proposed action: Design correction

## docs/adr/ADR-053-package-layers.md

No drift detected

## docs/adr/ADR-054-consumer-interfaces.md

*   **[Medium] Unexplained deviation**: `UserLister` has a single method but is an interface.
    *   Design: docs/adr/ADR-054-consumer-interfaces.md:11 "A single-method dependency is a function type"
    *   Code: internal/usecase/account.go:40-42
    *   Priority: An accepted decision is broken by the main example. This is the same drift as in docs/usecase.md.
    *   Proposed action: Design correction

## docs/adr/ADR-055-aggregates.md

No drift detected

## docs/adr/ADR-056-value-objects.md

*   **[Medium] Intentional deviation**: `Token` does not work with JSON.
    *   Design: docs/adr/ADR-056-value-objects.md:15 "Values work with JSON, SQL, `==` and map keys without extra code"
    *   Code: internal/domain/value.go:47-49
    *   Record: internal/domain/value.go:44-46; commit 19ffcea
    *   Priority: A reader would expect events that contain a token to marshal. This is the same drift as in docs/domain.md.
    *   Proposed action: Design correction
*   **[Low] Unexplained deviation**: `UserID` and `Token` have no `Validate` method.
    *   Design: docs/adr/ADR-056-value-objects.md:11
    *   Code: internal/domain/value.go:13 and :31
    *   Priority: The use case generates both values.
    *   Proposed action: Design correction

## docs/adr/ADR-057-domain-functions.md

No drift detected

## docs/adr/ADR-058-use-cases.md

No drift detected

## docs/adr/ADR-059-storage-adapter.md

*   **[Low] Intentional deviation**: Uniqueness is checked in Go code, not by a database.
    *   Design: docs/adr/ADR-059-storage-adapter.md:11 "Uniqueness is left to the database"
    *   Code: internal/adapter/memory/memory.go:115-122
    *   Record: internal/adapter/memory/memory.go:1-3 and :111
    *   Priority: The in-memory adapter plays the database's role.
    *   Proposed action: Accept deviation

## docs/adr/ADR-060-read-models.md

*   **[Low] Intentional deviation**: The list is copied into a slice in the adapter and again in the controller, so nothing is streamed.
    *   Design: docs/adr/ADR-060-read-models.md:11 "streamed with `iter.Seq2`"
    *   Code: internal/adapter/memory/memory.go:66 and internal/controller/http.go:99-106
    *   Record: internal/controller/README.md, "Invariants"; internal/adapter/memory/memory.go:62
    *   Priority: Only memory use differs, and the interface still allows streaming.
    *   Proposed action: Accept deviation

## docs/adr/ADR-061-error-kinds.md

*   **[Low] Intentional deviation**: A duplicate user ID is not translated into a domain error.
    *   Design: docs/adr/ADR-061-error-kinds.md:11 "Adapters translate into them"
    *   Code: internal/adapter/memory/memory.go:115-117
    *   Record: internal/adapter/memory/memory.go:111-112; commit 042e972
    *   Priority: A duplicate ID is a bug, and unknown errors are logged and hidden as the ADR asks.
    *   Proposed action: Accept deviation

## docs/adr/ADR-062-outbox.md

*   **[Medium] Intentional deviation**: Events are lost when the process stops.
    *   Design: docs/adr/ADR-062-outbox.md:15 "No event is lost or invented"
    *   Code: internal/adapter/memory/memory.go:30, cmd/server/main.go:70-72 and :81-82
    *   Record: cmd/server/README.md, "Invariants"; README.md:30
    *   Priority: The ADR promises more than this adapter can give. This is the same drift as in docs/usecase.md.
    *   Proposed action: Design correction

## docs/adr/ADR-063-authorization.md

No drift detected

## docs/adr/ADR-064-testing.md

*   **[Low] Intentional deviation**: The adapter is not tested against a real database.
    *   Design: docs/adr/ADR-064-testing.md:11
    *   Code: internal/adapter/memory/memory_test.go
    *   Record: internal/adapter/memory/memory.go:1-3
    *   Priority: There is no real database in the example.
    *   Proposed action: Accept deviation
