# ADR 055: Small aggregates with unexported state

Status: accepted. Replaces 001, 002, 010, 011, 013, 014, 024, 037, 041, 044.

## Context

Aggregates must protect their rules, but repositories must be able to load them. Setters, builders and long constructors solve the second at the cost of the first.

## Decision

Fields are unexported and change through intent-named methods. `New…` applies the rules. `Restore…` rebuilds from an exported state struct without validating. Other aggregates are referenced by ID, and one transaction changes one aggregate.

## Consequences

Outside code can only change an aggregate through its methods. Each aggregate needs a state struct as well.

Details: [Domain](../domain.md#entities)
