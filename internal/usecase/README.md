# usecase

## Overview
Groups the use cases, with one sub-package per feature. This directory holds no
Go files of its own. See [Use cases](../../docs/usecase.md) for the reasoning.

## Subdirectories & Boundaries
- accounts: [./accounts/README.md](./accounts/README.md) - Registers, confirms and lists users. Declares the storage interfaces it needs. Imports `domain/accounts`.

## Verification
- Run: `go test ./internal/usecase/...`
