# ADR 065: `cmd/` connects features, and tokens are not stored

Status: accepted.

## Context

When a user registers in Accounts, Notifications sends a mail with a confirmation token. Features do not import each other. The raw token must not be stored, neither with the user nor in an event, because anyone who can read the database could use it. Events are delivered at least once.

## Decision

- `cmd/server` translates events. It takes an Accounts event from the outbox and calls Notifications with the event ID.
- `UserRegistered`, and `ConfirmationRequested` when a user asks for a new mail, carry only the user ID. The token is created when the mail is about to be sent. Only its SHA-256 hash is stored, and its five minutes start then.
- Notifications declares a function type, `IssueFunc`, for getting the token. `cmd/server` supplies a closure that calls `IssueToken` in Accounts. The token crosses as `domain.Secret`, which redacts itself.
- Notifications stores one result per event ID, `sent` or `rejected`. It checks for a result **before** it asks for a token. A new token replaces the old hash, so the other order would disable the token already in the user's inbox.
- A rejected address is a result, so the queue moves on. Any other failure stores nothing, and the event is delivered again.

`IssueFunc` is one use case calling another at run time, which [Use cases](../usecase.md#responsibilities) otherwise calls a sign of a leaked rule. The rule has one exception: a use case may call another feature through a function type that it declares itself and `cmd/` supplies. Use it only when an event cannot do the job, as here, where the event would have to store the token.

## Consequences

The compiler checks the translation, and a test keeps the imports apart. That test cannot see the call at run time.

A second mail is still sent when the result of a sent mail is lost. Only the token in the newest mail works. A mail that keeps failing blocks all later events. Each delivery gets 10 seconds, and each failure is logged with the event ID.

Details: [Use cases](../usecase.md#events-and-the-outbox), [Architecture](../architecture.md#packages-by-layer-or-by-feature)
