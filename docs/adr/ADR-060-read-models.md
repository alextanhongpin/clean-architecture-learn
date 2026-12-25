# ADR 060: Reads bypass aggregates

Status: accepted. Replaces 006, 020, 051.

## Context

Lists and searches rarely apply rules, and loading aggregates for them is slow and risks exposing private fields.

## Decision

Reads return a view type, streamed with `iter.Seq2`. Sorting, filtering and ranking happen in the query. Endpoints serve a specific need instead of offering every filter.

## Consequences

Reads are simple and fast. A changed field may need an edit in both models. The example [collects the list](../architecture.md#what-the-example-simplifies) instead of streaming it.

Details: [Repositories](../repository.md#reads)
