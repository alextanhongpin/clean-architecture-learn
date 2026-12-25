# ADR 060: Reads bypass aggregates

Status: accepted, corrected on 2026-12-25. Replaces 006, 020, 051.

## Context

Lists and searches rarely apply rules, and loading aggregates for them is slow and risks exposing private fields.

## Decision

Reads return a view type. A list served in pages returns a slice and the cursor for the next page. Sorting, filtering, ranking and paging happen in the query. Endpoints serve a specific need instead of offering every filter.

**Correction, 2026-12-25:** this record used to say that all reads are streamed with `iter.Seq2`. Streaming one page gains nothing, because the controller collects it into a slice anyway. Streaming stays an option for a full export, which the example does not have.

## Consequences

Reads are simple and fast. A changed field may need an edit in both models. A client that wants the whole list must send several requests.

Details: [Repositories](../repository.md#reads)
