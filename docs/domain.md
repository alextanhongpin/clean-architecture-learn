# Domain

The domain holds rules that would survive a rewrite in another language with another database. It does no I/O and reads no clock. Code: [`internal/domain/accounts`](../internal/domain/accounts), [`internal/domain/notifications`](../internal/domain/notifications), and [`internal/domain`](../internal/domain) for the error kinds and the `Secret` type that all features share.

## Where to put a rule

| The rule needs | Put it in |
| --- | --- |
| One value | A [value object](#value-objects) |
| One entity's own state | A method on the entity |
| Several entities that must stay consistent | The [aggregate](#aggregates) root |
| Several aggregates | A [domain service](#domain-services): a pure function |
| Data that only the database knows, such as uniqueness | A constraint, reported as a [domain error](errors.md) by the [repository](repository.md) |

Two kinds of rules are easy to confuse:

| Domain rule (general) | Business rule (specific) |
| --- | --- |
| A phone number is in E.164 format | We support Malaysia and Singapore only |
| An OTP has at least 4 digits | A payout OTP has 6 digits, a login OTP has 4 |

Write both as code. A business rule is a named constant, such as `ConfirmWithin`, not a constructor parameter. Making it configurable "for tests" means the tests no longer check the real rule. Move the clock instead.

## Entities

An entity has an identity and a lifecycle.

- Keep fields unexported when the entity protects a rule. Use exported fields when it is only data.
- Change state through methods named after what happens, such as `ConfirmEmail`. Avoid a setter per field.
- Do not add getters by reflex. If you do return a slice or map, return a copy (`slices.Clone`, `maps.Clone`).
- Keep `sql.Null*`, ORM tags and JSON tags out.
- Do not load an entity to answer a query. See [read models](repository.md#reads).

### Creating and restoring

Creating and loading are different operations, so they have different functions:

- `NewUser` applies the rules and records an event. It returns `(*User, error)`.
- `RestoreUser` rebuilds the entity from a `UserState`. It does not validate, because old rows may predate today's rules.

`UserState` has exported fields, so a repository can fill it by name. This avoids both the very long constructor and the chained builder. A builder in Go also hides missing fields: the compiler reports a missing argument, but not a missing `SetAge` call. Builders are fine for [test data](testing.md#test-data).

Use a separate factory only when construction needs a dependency.

### Time and randomness

Pass them in as values: `user.ConfirmEmail(now)`. The use case holds the clock. A query such as `IsExpired()` that calls `time.Now()` cannot be tested at its boundary.

## Aggregates

An aggregate is a group of objects that must change together. Its root is the only way in.

- Keep it small. Load what the rule needs, and refer to other aggregates by ID.
- The root creates and removes its children. Children do not outlive it.
- Change one aggregate per transaction. Tell others with an [event](usecase.md#events-and-the-outbox).
- A post and its comments are usually two aggregates, because commenting does not need the post's rules.

When a rule needs a computed value, give that value a name instead of passing a raw map or integer around. For example, in a shop:

```go
// The repository returns OrderQuota, not map[string]int64.
type OrderQuota struct{ placed, limit int }

func (q OrderQuota) Allow() error {
	if q.placed >= q.limit {
		return ErrOrderLimit
	}
	return nil
}
```

A *collection* is only a list of entities, possibly with a rule such as "unique" or "at most 5". Use a named slice type when it earns its own methods. An expense tracker could have `type Expenses []Expense` with a `Total` method.

## Value objects

A value object has no identity. Two with the same value are equal, and it does not change.

```go
type Email string

func (e Email) Validate() error { ... }
```

Go cannot make an invalid value impossible: `var e Email` and `Email("junk")` always compile, and wrapping the string in a struct does not stop the zero value. So:

- Use a defined type with value receivers. It works with `==`, map keys, JSON and SQL without extra code. A secret is the exception: `domain.Secret` refuses to be marshalled, so an adapter that needs the raw value copies it with `string(s)`.
- Add a `Validate` method when the value has a format to check, as `Email` does. The entity that owns the value calls it, so rules are checked in one place.
- `UserID` and `Token` have no `Validate`, because the use case generates them.
- Use a struct with unexported fields when a value has several parts, such as `Money`, or must not be built elsewhere.
- Redact secrets in the type itself, as `domain.Secret` does. `accounts.Token` is an alias for it, so a token can cross to another feature. A struct that keeps a secret in an unexported field needs its own `Format`, because `fmt` cannot call methods on unexported fields. `accounts.User` has one to keep names and emails out of logs.
- Do not store a secret that you only need to compare. `User` keeps a `TokenHash`, the SHA-256 of its token. A plain hash is enough because the token is random and long. A password needs a slow hash instead.

Group fields that change together into one value object. This is also a good first step for a table that has grown too wide.

## Optional values

- Prefer a zero value with a meaning: `ConfirmedAt.IsZero()`.
- Use a pointer, or `sql.Null[T]` inside an adapter, when zero and absent differ.
- For an optional dependency, use a do-nothing implementation instead of nil checks. Name it `NullRetry`, not `NoopRetry`.

## Domain services

Use a function when a rule spans several entities or belongs to none of them. For example, in a shop:

```go
func CanCheckout(o *Order, c *Customer) error
```

- Name it after the rule, not `OrderService`. A name that states a fact reads best, such as `PaymentMethodMustBeActive` in the same shop.
- Pass in the entities. The use case loads and saves them.
- Use a struct only to hold a dependency such as a clock.
- If most rules end up here, the entities have become plain data. Move the rules back.

Return a `bool` for a question the caller interprets, such as `Confirmed()`. Return an `error` when there are several reasons to refuse.

## Polymorphism

For a closed set of variants, use an interface with an unexported method and a type switch, as `accounts.Event` does. Go does not check that the switch is complete, so make `default` return an error. In JSON, add a discriminator field such as `"type"`.

## Which domains deserve this

- **Core**: how the business makes money. Model it carefully.
- **Supporting**: needed, but not what sets you apart. Keep it simple.
- **Generic**: login, payments, email. Buy it or use a library.
