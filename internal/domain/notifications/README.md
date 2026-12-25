# notifications (domain)

## Overview
Business rules for telling users about events. There are few, so this package
holds only types and one error. It performs no I/O, reads no clock and imports
only the shared [`domain`](../README.md) package.

## Interface
- `EventID`: the event that a notification answers. `[notification.go:EventID]`
- `Result`: `Sent` or `Rejected`. `[notification.go:Result]` `[notification.go:Sent]` `[notification.go:Rejected]`
- `Notification`: the result for one event and when it was recorded. `[notification.go:Notification]`
- `ErrRejected`: the address can never receive mail. Its [kind](../README.md) is `domain.ErrInvalid`. `[notification.go:ErrRejected]`

## Invariants
- A temporary failure is not a `Result`, because the event is delivered again. `[notification.go:Result]`
- A `Notification` holds no address, token or user ID. `[notification.go:Notification]`

## Side Effects
- None.

## Verification
- There are no rules to test here. The results are tested in the use case: `go test ./internal/usecase/notifications`
- Layer imports: `go test ./internal`
