# usecase

## Overview
Groups the use cases, with one sub-package per feature. This directory holds no
Go files of its own. See [Use cases](../../docs/usecase.md) for the reasoning.

## Subdirectories & Boundaries
- accounts: [./accounts/README.md](./accounts/README.md) - Registers, confirms and lists users, issues confirmation tokens, and takes requests for a new confirmation mail. Declares the storage interfaces it needs. Imports `domain/accounts`.
- notifications: [./notifications/README.md](./notifications/README.md) - Sends the confirmation mail once per event. Declares the storage, mail and token interfaces it needs. Imports `domain` and `domain/notifications`.

## Verification
- Run: `go test ./internal/usecase/...`
