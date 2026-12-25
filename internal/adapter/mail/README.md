# Mail

## Overview

Takes the place of a mail provider by printing each mail. It implements `Mailer`, declared in [`internal/usecase/notifications`](../../usecase/notifications/README.md), which is imported as `notificationsuc`.

## Interface

- `New(w io.Writer) *Mailer`: returns a mailer that prints to `w`. `[mail.go:New]`
- `(*Mailer).SendConfirmation(ctx, msg) error`: prints the address and the raw token on one line. `[mail.go:Mailer.SendConfirmation]`

## Invariants

- An address that ends in `@invalid.example` is never printed and returns `notifications.ErrRejected`. Register one to try the rejected path. The comparison is case-sensitive. `[mail.go:rejectedDomain]`
- A failed write is returned as it is, so it counts as temporary. `[mail.go:Mailer.SendConfirmation]`
- The context is checked once, before printing. A write that hangs is not interrupted, for example when nobody reads a pipe on stdout. A real provider's client must stop when the context ends. `[mail.go:Mailer.SendConfirmation]`

## Side Effects

- Writes the raw token to `w` in plain text. Replace this adapter before real use. `[mail.go:Mailer.SendConfirmation]`

## Verification

From the repository root:

- Run: `go test ./internal/adapter/mail`
