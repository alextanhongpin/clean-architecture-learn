# Controllers

A controller connects one transport to the use cases. HTTP is the example here. gRPC, GraphQL, CLI commands and queue consumers play the same role. Code: [`internal/controller`](../internal/controller).

## Responsibilities

Parse, validate, authorize, call one use case, render. It also owns versioning, middleware and localization, which the example leaves out. It holds no business rules.

```go
mux.HandleFunc("POST /users", handle(h, http.StatusCreated, h.register))
```

`handle` is generic over the request and response types. Decoding, validation, encoding and error mapping are written once, and each endpoint that takes a JSON body is a plain function that is easy to test:

```go
func (h *handler) register(ctx context.Context, r registerRequest) (registerResponse, error)
```

`GET /users` has no body to decode, so `listUsers` is an ordinary HTTP handler. It uses the same `respond` and `fail` helpers.

It returns one page: `{"users": [...], "next": "..."}`. `limit` sets the page size, 50 by default and from 1 to 100. To get the next page, send `next` back as `cursor`. An empty `next` marks the last page. A malformed `limit` or `cursor` gives a 400, and a well-formed cursor that matches no user gives a 422.

`POST /confirmation-mails` answers 202 with the same message for every well-formed address. The use case returns an error that says why no mail follows, such as `accounts.ErrUserNotFound`, and the handler hides it. Otherwise the answer would show a stranger who is registered. [What this does not cover](architecture.md#what-asking-for-a-new-mail-does-not-cover).

## Limiting requests

`POST /confirmation-mails` can send mail to anyone, so it has a limit per address and one per client. Too many requests get a 429 with a `Retry-After` header.

- **Why here?** How often a client may ask is a matter of HTTP. The domain has its own rule, no new mail while the last token works, which also holds for other callers.
- **Client first.** Middleware checks the client before the body is read. A refused client does not use up the request of an address.
- **Before the use case.** The limit per address counts every address, also unknown ones. If only registered addresses could get a 429, it would show who is registered.

## Request types

- Keep them, and their JSON tags, unexported in this package.
- Give each a `validate` method. See [validation](errors.md#validation).
- Limit the body size with `http.MaxBytesReader`.
- Return only the fields a client needs. The user list leaves out emails.

Prefer a specific endpoint per need over one with every filter. Clients come to depend on each filter you expose.

## Authorization

The example [has none](architecture.md#what-the-example-simplifies). In a real service:

- **Who are you?** Middleware verifies the session or JWT and passes a typed identity on. Token parsing never reaches the use case.
- **May you do this at all?** Check roles and scopes here.
- **May you do this to *this* record?** Ownership and tenancy need data, so the use case or the query checks them.

A small interface is enough when policies grow:

```go
type AccessControl interface {
	Allow(ctx context.Context, actor Actor, op Operation, res Resource) error
}
```

## Health and metrics

The example has two health routes. It has no metrics, and logs only unknown errors, failed readiness checks and failed writes. Add the rest before you deploy a real service.

- Expose liveness (the process runs) and readiness (it can serve), here `GET /livez` and `GET /readyz`. Readiness checks the database, cache and services it cannot work without. Liveness checks none of them, because restarting the process would not repair them.
- Pass the readiness check to the controller as a function. Then it knows nothing about databases.
- Measure rate, errors and duration for each route.
- Log what the user tried to do and the result: `payment.capture`, `result=failed`.
