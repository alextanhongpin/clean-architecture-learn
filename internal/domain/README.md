# domain

## Overview
The innermost layer: business rules, with one sub-package per feature. This
directory holds only what the features share: the error kinds and `Secret`. It
imports no other package of this module.

## Subdirectories & Boundaries
- accounts: [./accounts/README.md](./accounts/README.md) - Rules for users and email confirmation. Imports only this package.
- notifications: [./notifications/README.md](./notifications/README.md) - The result of telling a user about an event. Imports only this package.

## Interface
- Error kinds: `ErrInvalid`, `ErrNotFound`, `ErrConflict`, `ErrExpired`. `[errors.go:ErrInvalid]` `[errors.go:ErrNotFound]` `[errors.go:ErrConflict]` `[errors.go:ErrExpired]`
- `Secret`: a string that prints and logs as `[REDACTED]` and returns an error when marshalled; use `string(s)` for the raw value. `[secret.go:Secret]` `[secret.go:Secret.Format]` `[secret.go:Secret.LogValue]` `[secret.go:Secret.MarshalText]`

## Invariants
- A feature defines its specific errors in its own package, and each wraps exactly one kind. Outer layers branch on kinds with `errors.Is`. `[errors.go:ErrInvalid]`
- A struct that keeps a `Secret` in an unexported field needs its own `Format`, or `fmt` prints the raw value. `[secret.go:Secret.Format]`
- Only put something here if every feature may need it. `[errors.go:ErrInvalid]`

## Side Effects
- None.

## Verification
- Run: `go test ./internal/domain/...`
- Layer imports: `go test ./internal`
