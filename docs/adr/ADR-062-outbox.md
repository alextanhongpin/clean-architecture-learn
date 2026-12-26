# ADR 062: Events go through an outbox

Status: accepted. Replaces 028, 039.

## Context

Side effects during a transaction may outlive a rollback, and side effects after it may be lost.

## Decision

Aggregates record events, which form a closed set through an unexported interface method. The use case stores them in the same transaction, and a relay delivers them.

## Consequences

No event is lost or invented, provided the outbox is as durable as the data. With Postgres, an undelivered event survives when the server is killed, which `TestEventSurvivesKill` in `cmd/server` shows. The in-memory adapter loses both when the process stops. Handlers run at least once and must be idempotent, and there is a delay. [ADR 065](ADR-065-events-between-features.md) says how an event reaches another feature.

Details: [Use cases](../usecase.md#events-and-the-outbox)
