# controller

## Overview

The HTTP presentation layer. It decodes and validates requests, calls a use
case, and maps the result or error to a JSON response. Business rules belong in
`internal/usecase` and `internal/domain`, not here.

## Interface

- `Accounts`: the use case methods the handlers need: `Register`,
  `ConfirmEmail` and `ListUsers`. This package declares it as the consumer.
  `[http.go:Accounts]`
- `New(accounts Accounts, logger *slog.Logger) http.Handler`: builds the
  routes below. `[http.go:New]`

| Route | Request body | Success |
| --- | --- | --- |
| `POST /users` | `{"name", "email"}` | 201 `{"id"}` |
| `GET /users` | none | 200 `[{"id", "name", "confirmed"}]` |
| `POST /confirmations` | `{"token"}` | 200 `{"confirmed": true}` |

Errors are `{"error"}`, plus `"fields"` when required fields are empty.
`[http.go:errorResponse]`

| Cause | Status |
| --- | --- |
| Malformed or oversized body, or an empty required field | 400 |
| `domain.ErrInvalid` | 422 |
| `domain.ErrNotFound` | 404 |
| `domain.ErrConflict` | 409 |
| `domain.ErrExpired` | 410 |
| Any other error | 500 `internal error` |

## Invariants

- Request bodies are limited to 1 MiB. `[http.go:maxBodyBytes]`
- A use case runs only after the body decodes and `validate` reports no
  problems. `validate` checks only that fields are present; the domain checks
  their format. `[http.go:handle]`
- Errors are matched by kind with `errors.Is`. The client sees the full message
  of an error of a known kind, so do not wrap internal details in one. Unknown
  errors are logged and hidden. `[http.go:handler.fail]`
- `GET /users` collects every user before it responds, so an error midway
  returns an error response, not a partial list. An empty list is `[]`, not
  `null`. `[http.go:handler.listUsers]`
- Decoding is lenient: unknown fields, data after the first JSON value and the
  `Content-Type` header are ignored. `[http.go:handle]`
- A required field fails only when it is empty, so a name of spaces is accepted.
  `[http.go:registerRequest.validate]`
- `GET /users` has no limit or pagination. `[http.go:handler.listUsers]`
- Context errors, such as a cancelled request, are treated as unknown: they are
  logged and answered with 500. `[http.go:handler.fail]`

## Side Effects

- Changes state only through the `Accounts` implementation.
  `[http.go:handler.register]` `[http.go:handler.confirmEmail]`
- Handlers write responses as `application/json`. Unmatched routes and methods
  get the plain-text 404 and 405 of `http.ServeMux`.
  `[http.go:handler.respond]` `[http.go:New]`
- Logs unknown errors and failed response writes at error level.
  `[http.go:handler.fail]` `[http.go:handler.respond]`

## Verification

- Run from the repository root: `go test ./internal/controller/...`
