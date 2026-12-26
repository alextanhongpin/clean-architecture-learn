# accounts (use cases)

## Overview

Registers, confirms and lists users, issues confirmation tokens, and takes requests for a new confirmation mail. Each use case runs one user goal from start to end: load, ask the domain, save. This package owns the order of steps and the transaction boundary. Business rules live in [`domain/accounts`](../../domain/accounts/README.md). The package declares the interfaces it needs, and adapters satisfy them. Both packages are named `accounts`, so code that imports the two calls this one `accountsuc`. See [Use cases](../../../docs/usecase.md) for the reasoning.

## Interface

Use cases:

- `NewAccount(inTx UnitOfWork, users UserLister, opts ...Option) *Account` builds the use cases. The clock defaults to `time.Now`. `[account.go:NewAccount]`
- `(*Account).Register(ctx, name string, email accounts.Email) (accounts.UserID, error)` creates an unconfirmed user. `[account.go:Account.Register]`
- `(*Account).IssueToken(ctx, id accounts.UserID) (Issued, error)` creates a confirmation token and returns it with the user's address. `[account.go:Account.IssueToken]` `[account.go:Issued]`
- `(*Account).RequestConfirmation(ctx, email accounts.Email) error` asks for a new confirmation mail. `[account.go:Account.RequestConfirmation]`
- `(*Account).ConfirmEmail(ctx, token accounts.Token) error` confirms the user that owns the token. `[account.go:Account.ConfirmEmail]`
- `(*Account).ListUsers(ctx, after accounts.UserID, limit int) (UserPage, error)` passes a page of the read model through unchanged. `[account.go:Account.ListUsers]`
- `Option` configures an `Account`; `WithClock(now func() time.Time) Option` replaces the clock. `[account.go:Option]` `[account.go:WithClock]`

Needed from adapters:

- `AccountStore` is the storage used inside a transaction: `CreateUser`, `UserByID`, `UserByEmail`, `UserByTokenHash`, `UpdateUser`, `AppendEvents`. `[account.go:AccountStore]`
- `UnitOfWork` is a function type that runs a callback in one transaction. `[account.go:UnitOfWork]`
- `UserLister` reads users without loading aggregates. `[account.go:UserLister]`

Read model:

- `UserView` has only `ID`, `Name` and `Confirmed`. `[account.go:UserView]`
- `UserPage` has the `Users` of one page and `Next`, the cursor for the next page. `Next` is empty on the last page. `[account.go:UserPage]`

## Invariants

Kept by this package:

- User changes and their events are written in the same `UnitOfWork` call. `[account.go:Account.Register]` `[account.go:Account.ConfirmEmail]`
- An empty token returns `accounts.ErrTokenRequired` before any lookup. `[account.go:Account.ConfirmEmail]`
- `IssueToken` stores only the hash, so the raw token cannot be read again. A new token replaces the earlier one, and its lifetime starts when it is issued. `[account.go:Account.IssueToken]`
- `IssueToken` returns `accounts.ErrAlreadyConfirmed` for a confirmed user and `accounts.ErrUserNotFound` for an unknown one, with an empty `Issued`. It records no event. `[account.go:Account.IssueToken]`
- `RequestConfirmation` only appends an event. It returns `accounts.ErrEmailFormat` before any lookup, and otherwise `accounts.ErrUserNotFound`, `ErrAlreadyConfirmed` or `ErrTokenStillValid`. Those three show whether an email is registered, so a caller must not pass them on to a stranger. `[account.go:Account.RequestConfirmation]`
- `Register` validates through `accounts.NewUser` before it opens a transaction, and returns an empty ID on any error. `[account.go:Account.Register]`
- Domain and store errors are returned unwrapped. `[account.go:Account.Register]` `[account.go:Account.ConfirmEmail]`

Required of adapters (documented contracts, not checked by the compiler, but tested on every storage adapter by [`storagetest`](../../adapter/storagetest/README.md)):

- `UnitOfWork` commits when the callback returns nil and rolls back otherwise. The callback uses only the store it is given, and returns any error that the store returns. `[account.go:UnitOfWork]`
- `CreateUser` returns `accounts.ErrEmailTaken` when the email is in use. `UserByID`, `UserByEmail` and `UserByTokenHash` return `accounts.ErrUserNotFound` when there is no match. An empty hash matches nobody. `[account.go:AccountStore]`
- `ListUsers` returns at most `limit` users, sorted by name, byte by byte, then ID. It starts after the user with ID `after`, or at the first user when `after` is empty. `[account.go:UserLister]`
- `ListUsers` returns `accounts.ErrCursorUnknown` when no user has the ID `after`. `[account.go:UserLister]`
- Callers of `ListUsers` pass a `limit` of at least 1. The use case does not check it. `[account.go:UserLister]`
- `UnitOfWork` may roll back and run the callback again. Callbacks here are safe to repeat: `Register` takes the events before the transaction, and `IssueToken`, `RequestConfirmation` and `ConfirmEmail` reload the user each time. `[account.go:UnitOfWork]` `[account.go:Account.Register]` `[account.go:Account.IssueToken]` `[account.go:Account.RequestConfirmation]` `[account.go:Account.ConfirmEmail]`
- The transaction must stop two `ConfirmEmail` calls from using one token at the same time, for example with a [version check](../../../docs/adr/ADR-066-version-check.md). Otherwise both can succeed and record `EmailConfirmed` twice. `[account.go:Account.ConfirmEmail]`
- `UpdateUser` must save empty fields too, because confirming clears the token hash. It returns an error without a domain kind for a user that was not loaded or created in the same transaction. `[account.go:AccountStore]`

## Side Effects

- `Register` creates a user and appends its events to the outbox, through the injected store. `[account.go:Account.Register]`
- `IssueToken` reads and updates a user through the injected store. `[account.go:Account.IssueToken]`
- `RequestConfirmation` reads a user and appends its event to the outbox, through the injected store. `[account.go:Account.RequestConfirmation]`
- `ConfirmEmail` reads and updates a user and appends its events to the outbox, through the injected store. `[account.go:Account.ConfirmEmail]`
- `ListUsers` reads through the injected `UserLister`. `[account.go:Account.ListUsers]`
- `Register` generates the user ID and `IssueToken` the token, with `crypto/rand`. `IssueToken`, `RequestConfirmation` and `ConfirmEmail` read the injected clock. `[account.go:Account.Register]` `[account.go:Account.IssueToken]` `[account.go:Account.RequestConfirmation]` `[account.go:Account.ConfirmEmail]`

## Verification

- Run from the repository root: `go test ./internal/usecase/accounts`
