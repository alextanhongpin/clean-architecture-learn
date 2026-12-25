# ADR 056: Value objects are defined types that validate

Status: accepted. Replaces 016, 038, 052 (part).

## Context

Go always allows a zero value and a conversion from the underlying type, so no design makes an invalid value impossible.

## Decision

Use a defined type. When the value has a format to check, add a `Validate` method, called by the entity that owns the value. Values that the use case generates, such as `UserID` and `Token`, have none. Use a struct when there are several parts. A secret has the type `domain.Secret`, which redacts itself; `Token` is an alias for it.

## Consequences

Values work with JSON, SQL, `==` and map keys without extra code, except secrets, which refuse to be marshalled. A value outside an entity may be invalid.

Details: [Domain](../domain.md#value-objects)
