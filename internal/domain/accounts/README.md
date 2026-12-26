# accounts (domain)

## Overview
Business rules for users and email confirmation. It performs no I/O, reads no
clock and imports only the shared [`domain`](../README.md) package.
Callers pass in the current time, IDs and token hashes.

## Interface
- `User`: aggregate root with unexported fields. `[user.go:User]`
  - `NewUser(id, name, email) (*User, error)`: registers an unconfirmed user without a token. `[user.go:NewUser]`
  - `RestoreUser(UserState) *User`: rebuilds a user from storage. `[user.go:RestoreUser]`
  - `State() UserState`: returns a copy for persistence. `[user.go:User.State]`
  - `Confirmed() bool` `[user.go:User.Confirmed]`
  - `IssueToken(hash, now) error`: stores the hash of a new token and when it was issued. `[user.go:User.IssueToken]`
  - `RequestConfirmation(now) error`: asks for a new confirmation mail. `[user.go:User.RequestConfirmation]`
  - `ConfirmEmail(now) error` `[user.go:User.ConfirmEmail]`
  - `TakeEvents() []Event`: returns the recorded events and clears them. `[user.go:User.TakeEvents]`
- `UserState`: persisted form of a `User`. `[user.go:UserState]`
- `ConfirmWithin`: how long a confirmation token is valid, 5 minutes. `[user.go:ConfirmWithin]`
- `UserID`, `Email` and `TokenHash`: defined string types. `[value.go:UserID]` `[value.go:Email]` `[value.go:TokenHash]`
  - `Email.Validate() error` `[value.go:Email.Validate]`
- `Token`: an alias for [`domain.Secret`](../README.md), which redacts itself. `[value.go:Token]`
- `HashToken(Token) TokenHash`: the hex SHA-256 of a token. `[value.go:HashToken]`
- `Event`: closed set of `UserRegistered`, `ConfirmationRequested` and `EmailConfirmed`. `[event.go:Event]` `[event.go:UserRegistered]` `[event.go:ConfirmationRequested]` `[event.go:EmailConfirmed]`
- Specific errors, each with the [kind](../README.md) it wraps:
  - `ErrNameRequired`, `ErrNameFormat`, `ErrEmailFormat`, `ErrTokenRequired`, `ErrCursorUnknown`: `domain.ErrInvalid`. `[errors.go:ErrNameRequired]` `[errors.go:ErrNameFormat]` `[errors.go:ErrEmailFormat]` `[errors.go:ErrTokenRequired]` `[errors.go:ErrCursorUnknown]`
  - `ErrUserNotFound`: `domain.ErrNotFound`. `[errors.go:ErrUserNotFound]`
  - `ErrEmailTaken`, `ErrAlreadyConfirmed`, `ErrTokenStillValid`: `domain.ErrConflict`. `[errors.go:ErrEmailTaken]` `[errors.go:ErrAlreadyConfirmed]` `[errors.go:ErrTokenStillValid]`
  - `ErrTokenExpired`: `domain.ErrExpired`. `[errors.go:ErrTokenExpired]`

## Invariants
- `NewUser` requires a name without control characters, such as a line break, and a bare email address of at most 254 bytes. It reports every broken rule at once with `errors.Join`. It does not check the ID. `[user.go:NewUser]`
- `RestoreUser` does not validate and records no events, because stored data may predate the current rules. `[user.go:RestoreUser]`
- `ConfirmEmail` fails with `ErrTokenExpired` when more than `ConfirmWithin` has passed since the token was issued, or when none was issued; exactly `ConfirmWithin` is accepted. It does not compare tokens, so the caller must find the user by token hash first. `[user.go:User.ConfirmEmail]`
- `IssueToken` replaces an earlier token and restarts its lifetime. It records no event. A confirmed user gets `ErrAlreadyConfirmed` and does not change. `[user.go:User.IssueToken]`
- `RequestConfirmation` records `ConfirmationRequested` and changes nothing else, so a second call succeeds too until a token is issued. It fails with `ErrAlreadyConfirmed` for a confirmed user, and with `ErrTokenStillValid` while `ConfirmEmail` would accept the last token. A user who never had a token may ask. `[user.go:User.RequestConfirmation]`
- A user never holds a raw token. `HashToken` is safe without a salt only because tokens are random and have at least 128 bits. `[value.go:HashToken]`
- Events carry only the user ID, so the outbox holds no address and no token. `[event.go:UserRegistered]` `[event.go:ConfirmationRequested]`
- Confirming clears `TokenHash` and `TokenIssuedAt`. A second call therefore fails with `ErrTokenExpired`. `[user.go:User.ConfirmEmail]`
- Each specific error wraps exactly one kind, so outer layers can branch on kinds with `errors.Is`. `[errors.go:ErrNameRequired]`
- Only this package can add an `Event`, because its method is unexported. When you add one, update the type switches over `Event`. `[event.go:Event]`
- Printing a `User` shows only its ID, not the name, email or token hash. Printing a `UserState` shows them all. `[user.go:User.Format]`
- `Email` is not normalized, so addresses that differ only in letter case are different values. `[value.go:Email.Validate]`
- `IssueToken`, `RequestConfirmation` and `ConfirmEmail` do not check `now`, and `IssueToken` does not check the hash. Confirming with a zero time returns nil but leaves `Confirmed()` false. `[user.go:User.ConfirmEmail]` `[user.go:User.Confirmed]`

## Side Effects
- None outside memory. `NewUser`, `RequestConfirmation` and `ConfirmEmail` record events on the `User`, and `TakeEvents` clears them. `[user.go:User.TakeEvents]`
- `User` has no locking, so do not share one between goroutines. `[user.go:User]`

## Verification
- Run: `go test ./internal/domain/accounts`
- Layer imports: `go test ./internal`
