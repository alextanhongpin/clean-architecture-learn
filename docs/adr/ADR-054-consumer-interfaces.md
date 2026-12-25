# ADR 054: The consumer declares the interface

Status: accepted. Replaces 012 (part), 031, 047.

## Context

Earlier notes put repository interfaces in the domain. That creates wide interfaces that every caller and fake must carry.

## Decision

The package that calls a dependency declares the interface, with only the methods it uses. A single-method dependency is a function type when `cmd/` supplies a closure (`UnitOfWork`, `IssueFunc`), and an interface when an adapter already has the method (`UserLister`). Adapters assert that they satisfy it with `var _ Port = (*Impl)(nil)`.

## Consequences

Fakes stay small, and one adapter serves many use cases. There is no single place that lists every port.

Details: [Use cases](../usecase.md#interfaces-belong-here)
