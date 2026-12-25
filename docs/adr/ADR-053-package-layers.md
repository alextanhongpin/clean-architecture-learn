# ADR 053: Packages are the layers

Status: accepted, corrected on 2026-12-25. Replaces 017, 032, 034, 035, 045, 049.

## Context

Go separates code by package. Files in one package can use each other's unexported names, so folders or file names alone do not create a layer.

## Decision

Each layer is a package under `internal/`: `domain`, `usecase`, `controller` and `adapter/*`. `cmd/` connects them. A test checks which packages import which.

A small application keeps the layers at the top, and splits `domain` and `usecase` by feature: `domain/accounts`, `usecase/accounts`. Group by feature first when most changes touch one feature in every layer, or when different teams own the features.

**Correction, 2026-12-25:** this record used to say "group by feature first once there is more than one feature". Two small features do not justify that: every file would move, there would be many small packages, and each feature would need its own storage struct, against [ADR 059](ADR-059-storage-adapter.md).

## Consequences

The compiler and one test keep the boundaries. Types that cross them must be exported. The domain and use case packages of a feature share a name, so code that imports both gives the use case one an alias, such as `accountsuc`.

Details: [Architecture](../architecture.md)
