# ADR 053: Packages are the layers

Status: accepted. Replaces 017, 032, 034, 035, 045, 049.

## Context

Go separates code by package. Files in one package can use each other's unexported names, so folders or file names alone do not create a layer.

## Decision

Each layer is a package under `internal/`: `domain`, `usecase`, `controller` and `adapter/*`. `cmd/` connects them. A test checks which layers import which. Group by feature first once there is more than one feature.

## Consequences

The compiler and one test keep the boundaries. Types that cross them must be exported.

Details: [Architecture](../architecture.md)
