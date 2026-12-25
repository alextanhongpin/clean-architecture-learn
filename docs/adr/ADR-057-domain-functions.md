# ADR 057: Domain services are pure functions

Status: accepted. Replaces 008, 015, 025.

## Context

Some rules span aggregates and belong to no single entity.

## Decision

Write them as functions that take entities and return a value or a domain error. They do no I/O. Time and randomness are arguments.

## Consequences

They need no fakes to test. The use case must load everything first.

Details: [Domain](../domain.md#domain-services)
