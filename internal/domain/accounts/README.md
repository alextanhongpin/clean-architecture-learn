# accounts (domain)

## Overview
Business rules for users and email confirmation. It performs no I/O, reads no
clock and imports only the shared [`domain`](../README.md) package.
Callers pass in the current time, IDs and tokens.

## Interface
- `User`: aggregate root with unexported fields. `[user.go:User]`
  - `NewUser(id, name, email, token, now) (*User, error)`: registers an unconfirmed user. `[user.go:NewUser]`
  - `RestoreUser(UserState) *User`: rebuilds a user from storage. `[user.go:RestoreUser]`
  - `State() UserState`: returns a copy for persistence. `[user.go:User.State]`
  - `Confirmed() bool` `[user.go:User.Confirmed]`
  - `ConfirmEmail(now) error` `[user.go:User.ConfirmEmail]`
  - `TakeEvents() []Event`: returns the recorded events and clears them. `[user.go:User.TakeEvents]`
- `UserState`: persisted form of a `User`. `[user.go:UserState]`
- `ConfirmWithin`: how long a confirmation token is valid, 5 minutes. `[user.go:ConfirmWithin]`
- `UserID`, `Email` and `Token`: defined string types. `[value.go:UserID]` `[value.go:Email]` `[value.go:Token]`
  - `Email.Validate() error` `[value.go:Email.Validate]`
  - `Token` prints and logs as `[REDACTED]` and returns an error when marshalled; use `string(t)` for the raw value. `[value.go:Token.Format]` `[value.go:Token.LogValue]` `[value.go:Token.MarshalText]`
- `Event`: closed set of `UserRegistered` and `EmailConfirmed`. `[event.go:Event]` `[event.go:UserRegistered]` `[event.go:EmailConfirmed]`
- Specific errors, each with the [kind](../README.md) it wraps:
  - `ErrNameRequired`, `ErrEmailFormat`, `ErrTokenRequired`, `ErrCursorUnknown`: `domain.ErrInvalid`. `[errors.go:ErrNameRequired]` `[errors.go:ErrEmailFormat]` `[errors.go:ErrTokenRequired]` `[errors.go:ErrCursorUnknown]`
  - `ErrUserNotFound`: `domain.ErrNotFound`. `[errors.go:ErrUserNotFound]`
  - `ErrEmailTaken`: `domain.ErrConflict`. `[errors.go:ErrEmailTaken]`
  - `ErrTokenExpired`: `domain.ErrExpired`. `[errors.go:ErrTokenExpired]`

## Invariants
- `NewUser` requires a name, a bare email address and a token. It reports every broken rule at once with `errors.Join`. It does not check the ID. `[user.go:NewUser]`
- `RestoreUser` does not validate and records no events, because stored data may predate the current rules. `[user.go:RestoreUser]`
- `ConfirmEmail` fails with `ErrTokenExpired` when more than `ConfirmWithin` has passed since the token was sent; exactly `ConfirmWithin` is accepted. It does not compare tokens, so the caller must find the user by token first. `[user.go:User.ConfirmEmail]`
- Confirming clears `Token` and `TokenSentAt`. A second call therefore fails with `ErrTokenExpired`. `[user.go:User.ConfirmEmail]`
- Each specific error wraps exactly one kind, so outer layers can branch on kinds with `errors.Is`. `[errors.go:ErrNameRequired]`
- Only this package can add an `Event`, because its method is unexported. When you add one, update the type switches over `Event`. `[event.go:Event]`
- Printing a `User` shows only its ID. Any other struct that keeps a `Token` or `UserState` in an unexported field needs its own `Format`, or `fmt` prints the raw token. `[user.go:User.Format]`
- `encoding/json` fails on a `Token`, including inside `UserState` and `UserRegistered`. An adapter that stores them must copy the fields into its own type. `[value.go:Token.MarshalText]`
- `Email` is not normalized, so addresses that differ only in letter case are different values. `[value.go:Email.Validate]`
- `NewUser` and `ConfirmEmail` do not check `now`. Confirming with a zero time returns nil but leaves `Confirmed()` false. `[user.go:User.ConfirmEmail]` `[user.go:User.Confirmed]`

## Side Effects
- None outside memory. `NewUser` and `ConfirmEmail` record events on the `User`, and `TakeEvents` clears them. `[user.go:User.TakeEvents]`
- `User` has no locking, so do not share one between goroutines. `[user.go:User]`

## Verification
- Run: `go test ./internal/domain/accounts`
- Layer imports: `go test ./internal`
