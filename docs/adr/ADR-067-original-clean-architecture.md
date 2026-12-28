# ADR 067: Where we differ from the original clean architecture

Status: accepted.

## Context

Robert C. Martin described clean architecture in [an article](https://blog.cleancoder.com/uncle-bob/2012/08/13/the-clean-architecture.html) in 2012 and a book in 2017. We keep its main rule: imports point inwards, and `internal/dependency_test.go` checks that. In other places we chose something else, or had to decide what the original leaves open. A reader who knows the original should find those places in one list.

## Decision

We reviewed each difference and kept the current design.

| Topic | The original | Here | Why | Reconsider when |
| --- | --- | --- | --- | --- |
| Results | A use case calls a presenter through an output port | A use case returns a value or an error, and the controller builds the response | It is ordinary Go, and easier to follow and test | One use case needs several complex outputs |
| Data that crosses a boundary | Simple data, never entities | Values, IDs and errors of the domain may cross, such as `accounts.Email`. Aggregates such as `User` never reach a controller | It avoids types that only repeat others | Changes in the domain keep breaking controllers |
| Top folders | They show what the application does | They are layers, and `domain` and `usecase` are split by feature | With two small features, the layers are easier to see ([ADR 053](ADR-053-package-layers.md)) | Most changes touch one feature in every layer, or different teams own the features |
| Use cases | One class each | One struct for related operations, such as `Account` | There is less to connect in `cmd/` | The methods stop sharing dependencies |
| Uniqueness | Business rules belong in the inner circles. It does not discuss rules that need all stored data | The database decides that an email is unique. The domain only names the error | Checking first leaves a gap between two requests ([ADR 059](ADR-059-storage-adapter.md)) | The rule cannot be written as a constraint |
| Reads | Not discussed | Lists skip the aggregates, but still go through a use case, even if it only passes the call on | The controller has one place to call ([ADR 060](ADR-060-read-models.md)) | Many use cases do nothing else |
| Calls between features | Not discussed | Features share events. One function, `IssueFunc`, is passed in by `cmd/` | An event would have to store the raw token ([ADR 065](ADR-065-events-between-features.md)) | A second feature needs such a call |

Declaring storage interfaces next to the use case is not a difference. The original does that too. Domain-driven design often puts them in the domain ([ADR 054](ADR-054-consumer-interfaces.md)).

Not chosen:

- **Presenters and output ports**: more types, and a flow that is harder to follow.
- **A controller that may not import the domain**: the use case layer would need its own copy of each value and error.
- **A check for a free email before the insert**: one more query, and the constraint is still needed.

## Consequences

`TestUseCasesKeepAggregates` in `internal` fails if a use case returns an aggregate or its state. It recognises an aggregate by its `State` method ([ADR 055](ADR-055-aggregates.md)), and does not look at interfaces or `any`.

No test checks two of these choices. A list could skip the use case, and a feature could call another through a function from `cmd/`. Reviews have to catch that.

A change to a domain value or error can reach the controller.

Details: [Architecture](../architecture.md#layers)
