# Clean architecture in Go

A small, runnable example of clean architecture and domain-driven design, with the notes behind it. It uses Go's own features (packages, implicit interfaces, function types, generics) instead of a framework. Its only dependency is the Postgres driver, `lib/pq`.

The example has two features. Accounts registers a user and confirms their email address within five minutes. If the user is too late, they can ask for a new mail. Notifications sends the mails with the confirmation token.

## Run it

You need Go 1.25 or later.

```sh
make run    # listens on localhost:8080, keeps data in memory
make test   # skips the tests that need Postgres
make test-postgres   # runs all tests, with Postgres in Docker
```

```sh
curl localhost:8080/users -d '{"name":"Ann","email":"ann@example.com"}'
# The server prints the confirmation token within a second.
curl localhost:8080/confirmations -d '{"token":"<token>"}'
curl localhost:8080/users
# {"users":[{"id":"<id>","name":"Ann","confirmed":true}],"next":""}
```

A token works for five minutes. After that, ask for a new mail:

```sh
curl localhost:8080/confirmation-mails -d '{"email":"ann@example.com"}'
# {"message":"if this address needs a new confirmation mail, it is on its way"}
```

The answer is the same for every well-formed address, so that it does not show who is registered. No mail follows if the address is unknown or confirmed, or if its last token still works. You can ask once a minute for the same address. A second request gets a 429. [What this does not cover](docs/architecture.md#what-asking-for-a-new-mail-does-not-cover).

The list comes in pages of 50. Set `limit` (1 to 100) to change that. If `next` is not empty, pass it back to get the next page: `curl 'localhost:8080/users?limit=10&cursor=<next>'`.

Mail is printed to stdout. An address that ends in `@invalid.example` is rejected and gets none.

Without a database, all data is lost when the server stops. To keep it, use Postgres. `make db` starts one in Docker and prints the `DATABASE_URL` to set:

```sh
make db     # in a second terminal; Ctrl+C removes the database and its data
export DATABASE_URL='<the URL it printed>'
make run    # creates missing tables
```

[Configuration](docs/operations.md#configuration) lists the settings. There is no authentication.

## Read the code

Follow one request from the inside out:

1. [`internal/domain/accounts/user.go`](internal/domain/accounts/user.go): the rules
2. [`internal/usecase/accounts/account.go`](internal/usecase/accounts/account.go): the steps, the transaction and the interfaces they need
3. [`internal/adapter/memory/memory.go`](internal/adapter/memory/memory.go): storage that satisfies those interfaces. [`internal/adapter/postgres`](internal/adapter/postgres) does the same with a database
4. [`internal/controller/http.go`](internal/controller/http.go): HTTP in and out
5. [`cmd/server/main.go`](cmd/server/main.go): connects everything

Then follow the event that registering leaves behind:

1. [`cmd/server/main.go`](cmd/server/main.go): `connect` passes it from one feature to the other
2. [`internal/usecase/notifications/notification.go`](internal/usecase/notifications/notification.go): sends one mail, even if the event arrives twice
3. [`internal/adapter/mail/mail.go`](internal/adapter/mail/mail.go): takes the place of a mail provider

## Subdirectories & System Boundaries

Each code directory has a README that lists its interface, invariants and side effects.

- cmd: [./cmd/README.md](./cmd/README.md) - Programs. `cmd/server` connects every layer.
- internal: [./internal/README.md](./internal/README.md) - The layers: domain, use cases, adapters and controllers.
- docs/guide/examples: [./docs/guide/examples/README.md](./docs/guide/examples/README.md) - The code of the learning guide, as a Go module of its own. The server does not use it.

### Global invariants

- Imports point inwards, towards the domain, and features do not import each other. `[internal/dependency_test.go:TestDependencyRule]`
- A user change and its events are saved in one transaction. An event can also be saved without a user change. `[internal/usecase/accounts/account.go:UnitOfWork]`
- Events are delivered at least once, so handlers must be idempotent. With Postgres, undelivered events survive a restart. In memory, they are lost with the rest of the data. `[internal/adapter/postgres/outbox.go:DB.Relay]` `[internal/adapter/memory/memory.go:DB.Relay]`
- If `DATABASE_URL` is set, the server uses that database or does not start. It never falls back to memory. `[cmd/server/main.go:openStorage]`
- Both storage adapters pass the same tests, and only the Postgres adapter imports the driver. `[internal/adapter/storagetest/storagetest.go:Run]` `[internal/dependency_test.go:allowed]`
- Only the hash of a confirmation token is stored, and the raw token is never logged. `[internal/domain/accounts/value.go:HashToken]` `[internal/domain/secret.go:Secret]`

### Global side effects

- Listens on `ADDR`, writes logs to stderr and prints confirmation tokens to stdout. `[cmd/server/main.go:run]` `[internal/adapter/mail/mail.go:Mailer.SendConfirmation]`
- With `DATABASE_URL`, creates missing tables and stores names and email addresses in the database. `[internal/adapter/postgres/postgres.go:Open]`

## Read the notes

| Topic | Contents |
| --- | --- |
| [Learning guide](docs/guide/README.md) | A standalone book (PDF) with diagrams, exercises and [worked examples](docs/guide/examples/README.md). Start here if clean architecture is new to you |
| [Architecture](docs/architecture.md) | When to use it, layers, Go features, packages, mapping |
| [Domain](docs/domain.md) | Entities, aggregates, value objects, domain services |
| [Use cases](docs/usecase.md) | Transactions, interfaces, events, transaction scripts |
| [Repositories](docs/repository.md) | Reads, writes, lost updates, uniqueness |
| [Controllers](docs/controller.md) | HTTP, authorization, health, metrics |
| [Errors and validation](docs/errors.md) | Error kinds, translation, what to check where |
| [Testing](docs/testing.md) | What to test in each layer |
| [Configuration and maintenance](docs/operations.md) | Environment, commands, onboarding |
| [Writing Go libraries](docs/golang-library-patterns.md) | API design for reusable packages |
| [Decisions](docs/adr/README.md) | Short records of why |
| [References](docs/references.md) | Further reading |

Use a pattern when you have the problem it solves. Start simple, and add a layer when the rules need one.

## License

[Apache License 2.0](LICENSE)
