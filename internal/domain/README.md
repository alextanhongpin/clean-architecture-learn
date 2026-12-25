# domain

## Overview
The innermost layer: business rules, with one sub-package per feature. This
directory holds only what the features share, which is the error kinds. It
imports no other package of this module.

## Subdirectories & Boundaries
- accounts: [./accounts/README.md](./accounts/README.md) - Rules for users and email confirmation. Imports only this package.

## Interface
- Error kinds: `ErrInvalid`, `ErrNotFound`, `ErrConflict`, `ErrExpired`. `[errors.go:ErrInvalid]` `[errors.go:ErrNotFound]` `[errors.go:ErrConflict]` `[errors.go:ErrExpired]`

## Invariants
- A feature defines its specific errors in its own package, and each wraps exactly one kind. Outer layers branch on kinds with `errors.Is`. `[errors.go:ErrInvalid]`
- Only put something here if every feature may need it. `[errors.go:ErrInvalid]`

## Side Effects
- None.

## Verification
- Run: `go test ./internal/domain/...`
- Layer imports: `go test ./internal`
