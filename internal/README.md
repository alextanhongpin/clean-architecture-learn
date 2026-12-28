# internal

## Overview
The application's layers. Go prevents other modules from importing them. This
directory holds only two tests of its own. One enforces which package may import which, the
other that use cases do not return aggregates.
The domain and use case layers have one sub-package per feature: accounts and
notifications. Features do not import each other. See [Architecture](../docs/architecture.md) for the reasoning.

## Subdirectories & Boundaries
- domain: [./domain/README.md](./domain/README.md) - Business rules, and the error kinds and `Secret` type that all features share. Imports no other layer.
- usecase: [./usecase/README.md](./usecase/README.md) - Runs one user goal in a transaction and declares the storage and mail interfaces. Imports domain.
- adapter: [./adapter/README.md](./adapter/README.md) - Implements those interfaces. Imports domain and usecase.
- controller: [./controller/README.md](./controller/README.md) - HTTP in and out. Imports domain and usecase.
- sync: [./sync/README.md](./sync/README.md) - Concurrency helpers with no business meaning.

## Verification
- Run: `go test ./internal/...`. Tests that need Postgres are skipped unless `TEST_DATABASE_URL` is set.
- Import rule only: `go test ./internal`. A new package, or a third-party import, must be added to `allowed`. `[dependency_test.go:allowed]`
- A use case returns a value or a view, never an aggregate or its state. `[boundary_test.go:TestUseCasesKeepAggregates]`
