# Clean architecture in Go

A small, runnable example of clean architecture and domain-driven design, with the notes behind it. It uses Go's own features (packages, implicit interfaces, function types, generics) instead of a framework, and has no dependencies.

The example registers a user and confirms their email address within five minutes.

## Run it

You need Go 1.25 or later.

```sh
make run    # listens on localhost:8080; set ADDR to change it
make test
```

```sh
curl localhost:8080/users -d '{"name":"Ann","email":"ann@example.com"}'
# The server prints the confirmation token within a second.
curl localhost:8080/confirmations -d '{"token":"<token>"}'
curl localhost:8080/users
# {"users":[{"id":"<id>","name":"Ann","confirmed":true}],"next":""}
```

The list comes in pages of 50. Set `limit` (1 to 100) to change that. If `next` is not empty, pass it back to get the next page: `curl 'localhost:8080/users?limit=10&cursor=<next>'`.

Data is kept in memory and is lost when the server stops. There is no authentication.

## Read the code

Follow one request from the inside out:

1. [`internal/domain/accounts/user.go`](internal/domain/accounts/user.go): the rules
2. [`internal/usecase/accounts/account.go`](internal/usecase/accounts/account.go): the steps, the transaction and the interfaces they need
3. [`internal/adapter/memory/memory.go`](internal/adapter/memory/memory.go): storage that satisfies those interfaces
4. [`internal/controller/http.go`](internal/controller/http.go): HTTP in and out
5. [`cmd/server/main.go`](cmd/server/main.go): connects everything

## Subdirectories & System Boundaries

Each code directory has a README that lists its interface, invariants and side effects.

- cmd: [./cmd/README.md](./cmd/README.md) - Programs. `cmd/server` connects every layer.
- internal: [./internal/README.md](./internal/README.md) - The layers: domain, use cases, adapters and controllers.

### Global invariants

- Imports point inwards, towards the domain. `[internal/dependency_test.go:TestDependencyRule]`
- A user change and its events are saved in one transaction. `[internal/usecase/accounts/account.go:UnitOfWork]`
- Events are delivered at least once while the process runs, so handlers must be idempotent. `[internal/adapter/memory/memory.go:DB.Relay]`

### Global side effects

- Listens on `ADDR`, writes logs to stderr and prints confirmation tokens to stdout. `[cmd/server/main.go:run]` `[cmd/server/main.go:sendMail]`

## Read the notes

| Topic | Contents |
| --- | --- |
| [Architecture](docs/architecture.md) | When to use it, layers, Go features, packages, mapping |
| [Domain](docs/domain.md) | Entities, aggregates, value objects, domain services |
| [Use cases](docs/usecase.md) | Transactions, interfaces, events, transaction scripts |
| [Repositories](docs/repository.md) | Reads, writes, uniqueness, partial updates |
| [Controllers](docs/controller.md) | HTTP, authorization, health, metrics |
| [Errors and validation](docs/errors.md) | Error kinds, translation, what to check where |
| [Testing](docs/testing.md) | What to test in each layer |
| [Configuration and maintenance](docs/operations.md) | Environment, commands, onboarding |
| [Writing Go libraries](docs/golang-library-patterns.md) | API design for reusable packages |
| [Decisions](docs/adr/README.md) | Short records of why |
| [References](docs/references.md) | Further reading |

Use a pattern when you have the problem it solves. Start simple, and add a layer when the rules need one.
