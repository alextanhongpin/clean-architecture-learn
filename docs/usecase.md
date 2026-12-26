# Use cases

A use case runs one user goal from start to end. It loads, asks the domain, and saves. Code: [`internal/usecase/accounts`](../internal/usecase/accounts) and [`internal/usecase/notifications`](../internal/usecase/notifications).

```go
func (a *Account) ConfirmEmail(ctx context.Context, token accounts.Token) error {
	if token == "" {
		return accounts.ErrTokenRequired
	}

	return a.inTx(ctx, func(ctx context.Context, store AccountStore) error {
		user, err := store.UserByTokenHash(ctx, accounts.HashToken(token)) // load
		if err != nil {
			return err
		}
		if err := user.ConfirmEmail(a.now()); err != nil { // decide
			return err
		}
		if err := store.UpdateUser(ctx, user); err != nil { // save
			return err
		}
		return store.AppendEvents(ctx, user.TakeEvents()...)
	})
}
```

## Responsibilities

It owns the order of steps, the transaction, and calls to storage and other systems.

It does not hold business rules, parse requests, choose status codes or run SQL. Signs that a rule has leaked in: branches on entity state, or one use case calling another. Move the rule to the domain, or use an event.

There is one exception. A use case may call another feature through a function type that it declares itself and `cmd/` supplies, when an event cannot do the job. Notifications gets the confirmation token this way, through `IssueFunc`: an event would have to store the raw token. See [ADR 065](adr/ADR-065-events-between-features.md).

## Grouping

Group related operations in one struct: `Account` has `Register`, `IssueToken`, `RequestConfirmation`, `ConfirmEmail` and `ListUsers`. One struct per operation is noise, and a `UserUsecase` that does everything is the opposite problem. Split a struct when its methods stop sharing dependencies.

## Interfaces belong here

Declare the interface next to the code that calls it, with only the methods that code uses. Document the domain errors each method returns, because that is part of the contract.

```go
type AccountStore interface {
	// CreateUser returns accounts.ErrEmailTaken when the email is in use.
	CreateUser(context.Context, *accounts.User) error
	...
}
```

One storage struct can satisfy many such interfaces, so tests only fake what a use case needs.

For a dependency with a single method, choose by what `cmd/` passes in:

- A closure: use a function type, such as `UnitOfWork` or `IssueFunc`.
- An adapter that already has the method: use an interface, such as `UserLister` or `Mailer`. The adapter is passed as it is and can assert that it fits.

## Transactions

The use case decides where a transaction starts and ends, but does not know how it works:

```go
type UnitOfWork func(ctx context.Context, fn func(context.Context, AccountStore) error) error
```

- The callback receives a store bound to the transaction. This makes it visible in the signature, unlike a transaction hidden in `context.Context`.
- Returning an error rolls back. There is no `Commit` to forget.
- If the store returns an error, the callback must return it. Postgres refuses to commit after a failed statement. Both adapters remember the first error and do not commit, so a test on the in-memory adapter finds the mistake too.
- Update only a user that was loaded or created in the same callback. Both adapters reject any other.
- The callback must be safe to repeat, because the Postgres adapter runs it again when [another transaction changed the same user](adr/ADR-066-version-check.md). Load the aggregate inside the callback, or take the events of a new one before it starts.
- Do not call external APIs inside it. Record an event instead.

There is no need for a unit of work that tracks new, changed and deleted objects. That solves an ORM problem.

## Events and the outbox

Sending an email inside the transaction can send it for a user that is then rolled back. Sending it afterwards can lose it. So:

1. The aggregate records an event (`UserRegistered`).
2. The use case appends it to an outbox in the same transaction.
3. A relay reads the outbox, delivers each event, and then removes it.

Delivery is *at least once*, so handlers must be safe to repeat. Notifications does this by storing a result for each event ID:

1. Look for a result. If there is one, stop.
2. Ask for a token. This stores its hash, which replaces any earlier one.
3. Send the mail.
4. Store the result: `sent`, or `rejected` if the address can never receive mail.

The lookup must come first. Otherwise a repeated event would replace the hash, and the token already in the user's inbox would stop working. If the process stops between steps 3 and 4, the user gets [a second mail](architecture.md#when-a-second-mail-is-sent).

A temporary failure stores nothing, so the relay tries again a second later. Until it succeeds, all later events wait. Give each delivery a time limit, as `cmd/server` does, so that a call that hangs does not stop the relay forever.

No event is lost only if the outbox is stored as durably as the data. With Postgres, both are tables in one database, so an event that was not delivered when the server was killed is delivered after a restart. In memory, stopping the server loses undelivered events along with the users.

## Inputs and outputs

- Take a few typed arguments, or a request struct when there are many.
- Returning a domain type is fine if it is read-only for the caller. Otherwise return an ID or a view such as `UserView`.
- Include computed facts, such as "out of stock", so that clients do not repeat the rule.

## Transaction scripts

When there is no rule to protect, one query is better than load, change and save. For example, in a library:

```go
func (l *Library) BlockMember(ctx context.Context, by LibrarianID, member MemberID) error {
	return l.store.BlockMember(ctx, by, member)
}
```

Use this for bulk changes, fields without rules such as remarks, and most admin screens. Load the entity first when the change depends on its current state.

## Third-party services

The use case declares what it needs in domain terms, and an adapter translates. Give a payment provider its own interface rather than hiding it in the repository. If the provider's model is very different from yours, the adapter is also your anti-corruption layer. In the example, Notifications declares `Mailer`, and [`adapter/mail`](../internal/adapter/mail) implements it by [printing](architecture.md#what-the-example-simplifies). The adapter also decides which failures are permanent, and reports those as `notifications.ErrRejected`.

## From a feature to code

1. Name the feature: *Manage shipment*.
2. Write the user story: *As a buyer, I want the cheapest shipment, in order to reduce cost.*
3. Write a scenario with its rules: *Shipping is free when the order is above $100.*
4. The scenario becomes a use case method, and each rule becomes a domain function with its own test.
