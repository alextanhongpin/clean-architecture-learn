# Errors and validation

Code: the kinds in [`internal/domain/errors.go`](../internal/domain/errors.go), the specific errors in [`internal/domain/accounts/errors.go`](../internal/domain/accounts/errors.go) and [`internal/domain/notifications/notification.go`](../internal/domain/notifications/notification.go), and `fail` in [`internal/controller/http.go`](../internal/controller/http.go).

## Kinds and specific errors

The `domain` package defines a few *kinds*, which all features share. Each feature defines its specific errors, and each of those wraps one kind:

```go
// package domain
var ErrConflict = errors.New("conflict")

// package accounts
var ErrEmailTaken = fmt.Errorf("%w: email is taken", domain.ErrConflict)
```

- Code that reacts to one case matches the specific error: `errors.Is(err, accounts.ErrEmailTaken)`. For example, `cmd/server` matches `accounts.ErrAlreadyConfirmed` to skip a mail, and Notifications matches `notifications.ErrRejected` to record a result.
- The controller matches the kind: `errors.Is(err, domain.ErrConflict)` becomes 409. A new specific error needs no change there. There is one exception: `POST /confirmation-mails` matches the specific errors that would show who is registered, and hides them. A request over the [limit](controller.md#limiting-requests) gives a 429. That error has no kind, because it belongs to the controller.

`errors.Is` takes the error first and the target second. Swapping them compiles, and then fails to match wrapped errors.

## Who translates what

| Layer | Turns | Into |
| --- | --- | --- |
| Adapter | `sql.ErrNoRows`, a constraint violation, an address that can never receive mail | `accounts.ErrUserNotFound`, `accounts.ErrEmailTaken`, `notifications.ErrRejected` |
| Use case | Nothing. It returns domain errors as they are, or handles them | |
| Controller | A domain error kind | A status code and message |
| Controller | Anything else | 500 with a generic message, and a log entry |

A constraint violation that can only be a bug stays a plain error, such as a [duplicate user ID](architecture.md#what-the-example-simplifies).

Unknown errors may contain connection strings or SQL, so never send them to a client.

Outside the domain, add context with `%w`: `fmt.Errorf("load user %s: %w", id, err)`. Do it where the extra detail helps, not at every return.

## Several errors at once

`errors.Join` keeps every error, and `errors.Is` checks each of them. There is no need for a custom aggregate error type. It also returns nil when every argument is nil, so it is safe to return directly.

Beware of returning a nil pointer of a concrete error type as an `error`: the result is not nil.

## Validation

There are two checks, and they answer different questions.

| | Input validation | Domain rules |
| --- | --- | --- |
| Question | Is this request complete and well formed? | Is this allowed? |
| Where | Controller | Domain constructors and methods |
| Examples | Required field, wrong type, page limit out of range, body too large | Email format and length, control characters in a name, minimum age, expired token |
| Reports | Every missing or malformed field, by name | A domain error |
| Status here | 400 | 422, 404, 409 or 410 |

A body that does not decode, because of a wrong type or its size, gets one general message without a field name. So does a query string that does not decode.

The domain never relies on the controller having checked first, because a CLI or consumer may call it too.

A third group can only be checked by another system, such as a unique email or an OTP. Attempt the operation and translate the failure. See [uniqueness](repository.md#uniqueness).

To share form rules with a frontend, publish a JSON Schema or accept a `validateOnly` flag.
