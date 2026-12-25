# notifications (use cases)

## Overview

Sends the confirmation mail for an event and remembers the result, so that an event can be delivered twice. It does not know the Accounts feature: `cmd/server` passes in a function that supplies the address and the token. Both this package and [`domain/notifications`](../../domain/notifications/README.md) are named `notifications`, so code that imports the two calls this one `notificationsuc`. See [ADR 065](../../../docs/adr/ADR-065-events-between-features.md) for the reasoning.

## Interface

Use cases:

- `NewNotifier(store Store, mailer Mailer, opts ...Option) *Notifier` builds the use case. The clock defaults to `time.Now`. `[notification.go:NewNotifier]`
- `(*Notifier).SendConfirmation(ctx, id notifications.EventID, issue IssueFunc) error` sends one mail for the event. `[notification.go:Notifier.SendConfirmation]`
- `Option` configures a `Notifier`; `WithClock(now func() time.Time) Option` replaces the clock. `[notification.go:Option]` `[notification.go:WithClock]`

Needed from `cmd/` and adapters:

- `IssueFunc` creates a token and returns the `Message` that carries it, or says that no mail is needed. `[notification.go:IssueFunc]` `[notification.go:Message]`
- `Mailer` sends the mail. `[notification.go:Mailer]`
- `Store` finds and saves the result for an event. `[notification.go:Store]`

## Invariants

Kept by this package:

- The order is: look for a result, issue, send, record. The lookup comes first because a new token disables the one already in the user's inbox. `[notification.go:Notifier.SendConfirmation]`
- An event with a result does nothing more and returns nil. `[notification.go:Notifier.SendConfirmation]`
- `notifications.ErrRejected` from the mailer is recorded and returns nil, so the queue moves on. Any other error is returned and nothing is recorded, so the event must be delivered again. `[notification.go:Notifier.SendConfirmation]`
- Nothing is recorded when no mail is needed. `[notification.go:Notifier.SendConfirmation]`
- A second mail is possible when a mail was sent but its result was not recorded. Only the token in the newest mail works. `[notification.go:Notifier.SendConfirmation]`
- Two calls for the same event at the same time can both send. The caller delivers one event at a time. `[notification.go:Notifier.SendConfirmation]`

Required of adapters (documented contracts, not checked by the compiler):

- A `Mailer` returns when the context ends, and its errors do not contain the token, because `cmd/server` logs them. `[notification.go:Mailer]`
- `SaveNotification` returns an error if the event already has a result. `[notification.go:Store]`

## Side Effects

- Calls `issue`, which changes the user's token in the other feature. `[notification.go:IssueFunc]`
- Sends mail and stores a result, through the injected `Mailer` and `Store`. `[notification.go:Notifier.SendConfirmation]`
- Reads the injected clock. `[notification.go:Notifier.SendConfirmation]`

## Verification

- Run from the repository root: `go test ./internal/usecase/notifications`
