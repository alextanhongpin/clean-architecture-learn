# Architecture decision records

| ADR | Decision | Replaces |
| --- | --- | --- |
| [053](ADR-053-package-layers.md) | Packages are the layers | 017, 032, 034, 035, 045, 049 |
| [054](ADR-054-consumer-interfaces.md) | The consumer declares the interface | 012 (part), 031, 047 |
| [055](ADR-055-aggregates.md) | Small aggregates with unexported state | 001, 002, 010, 011, 013, 014, 024, 037, 041, 044 |
| [056](ADR-056-value-objects.md) | Value objects are defined types that validate | 016, 038, 052 (part) |
| [057](ADR-057-domain-functions.md) | Domain services are pure functions | 008, 015, 025 |
| [058](ADR-058-use-cases.md) | Use cases own the transaction | 003, 004, 005, 048 |
| [059](ADR-059-storage-adapter.md) | One storage adapter per data source | 012, 026, 033 |
| [060](ADR-060-read-models.md) | Reads bypass aggregates | 006, 020, 051 |
| [061](ADR-061-error-kinds.md) | Errors have a kind and a specific value | 033 (part), 052 (part) |
| [062](ADR-062-outbox.md) | Events go through an outbox | 028, 039 |
| [063](ADR-063-authorization.md) | Authorize at the edge, check ownership with the data | 018, 021, 029, 050 |
| [064](ADR-064-testing.md) | Test through real code, fake only the edges | 043, 046 |
| [065](ADR-065-events-between-features.md) | `cmd/` connects features, and tokens are not stored | |
| [066](ADR-066-version-check.md) | A version check prevents lost updates | |
| [067](ADR-067-original-clean-architecture.md) | Where we differ from the original clean architecture | |

ADRs 001–052 were merged into 053–064, because many repeated each other and all shared one placeholder example. Numbers are not reused. The originals are in git history: `git show df235a7:docs/adr/`.

These old ADRs became guidance instead of decisions:

| Old ADR | Now in |
| --- | --- |
| 007 DDD references | [References](../references.md) |
| 009 Domain strategy, 022 Business rules, 023 Collection | [Domain](../domain.md) |
| 027 DTO, 042 Props drilling | [Architecture](../architecture.md#mapping-between-layers) |
| 030 Healthcheck, 040 Presentation layer | [Controllers](../controller.md) |
| 036 Maintainable code | [Configuration and maintenance](../operations.md) |

019 (AI agents and tools) was dropped, because it decided nothing.

To add one, copy the headings of an existing ADR and take the next number.
