// Package memory is an in-process storage adapter. It plays the role a
// Postgres adapter would: it maps stored rows to domain types and storage
// failures to domain errors.
package memory

import (
	"cmp"
	"context"
	"fmt"
	"iter"
	"maps"
	"slices"
	"sync"

	"github.com/alextanhongpin/clean-architecture-learn/internal/domain/accounts"
	accountsuc "github.com/alextanhongpin/clean-architecture-learn/internal/usecase/accounts"
)

// Compile-time checks that the adapter still satisfies its ports.
var (
	_ accountsuc.AccountStore = (*Tx)(nil)
	_ accountsuc.UserLister   = (*DB)(nil)
)

// DB is an in-memory database. The zero value is ready to use, and all methods
// are safe for concurrent use.
type DB struct {
	mu     sync.Mutex
	users  map[accounts.UserID]accounts.UserState
	outbox []accounts.Event

	relayMu sync.Mutex // Held by Relay so that events are delivered in order.
}

// Tx is the view of a DB inside a transaction.
type Tx struct {
	users  map[accounts.UserID]accounts.UserState
	events []accounts.Event
}

// InTx runs fn against a copy of the data and publishes the copy only if fn
// returns nil. Transactions run one at a time, so fn must not call db's methods.
func (db *DB) InTx(ctx context.Context, fn func(context.Context, *Tx) error) error {
	db.mu.Lock()
	defer db.mu.Unlock()

	if err := ctx.Err(); err != nil {
		return err
	}
	tx := &Tx{users: maps.Clone(db.users)}
	if tx.users == nil {
		tx.users = make(map[accounts.UserID]accounts.UserState)
	}
	if err := fn(ctx, tx); err != nil {
		return err
	}
	db.users = tx.users
	db.outbox = append(db.outbox, tx.events...)
	return nil
}

// ListUsers yields a snapshot of all users ordered by name, then ID.
func (db *DB) ListUsers(ctx context.Context) iter.Seq2[accountsuc.UserView, error] {
	return func(yield func(accountsuc.UserView, error) bool) {
		db.mu.Lock()
		rows := slices.Collect(maps.Values(db.users))
		db.mu.Unlock()

		slices.SortFunc(rows, func(a, b accounts.UserState) int {
			return cmp.Or(cmp.Compare(a.Name, b.Name), cmp.Compare(a.ID, b.ID))
		})
		for _, row := range rows {
			if err := ctx.Err(); err != nil {
				yield(accountsuc.UserView{}, err)
				return
			}
			view := accountsuc.UserView{ID: row.ID, Name: row.Name, Confirmed: !row.ConfirmedAt.IsZero()}
			if !yield(view, nil) {
				return
			}
		}
	}
}

// Relay hands each outbox event to handle in order and removes it once handle
// succeeds. It stops at the first error, leaving that event for the next call,
// so delivery is at least once and handle must be idempotent.
func (db *DB) Relay(ctx context.Context, handle func(context.Context, accounts.Event) error) error {
	db.relayMu.Lock()
	defer db.relayMu.Unlock()

	for {
		db.mu.Lock()
		if len(db.outbox) == 0 {
			db.mu.Unlock()
			return nil
		}
		event := db.outbox[0]
		db.mu.Unlock()

		if err := handle(ctx, event); err != nil {
			return err
		}

		db.mu.Lock()
		db.outbox = db.outbox[1:]
		db.mu.Unlock()
	}
}

// CreateUser inserts a user, enforcing a unique email and ID. A duplicate ID is
// a bug in the caller, not a business rule, so it is not a domain error.
func (tx *Tx) CreateUser(_ context.Context, user *accounts.User) error {
	row := user.State()
	if _, ok := tx.users[row.ID]; ok {
		return fmt.Errorf("memory: user ID %q already exists", row.ID)
	}
	for other := range maps.Values(tx.users) {
		if other.Email == row.Email {
			return accounts.ErrEmailTaken
		}
	}
	tx.users[row.ID] = row
	return nil
}

// UserByToken finds the user holding token.
func (tx *Tx) UserByToken(_ context.Context, token accounts.Token) (*accounts.User, error) {
	for row := range maps.Values(tx.users) {
		if row.Token == token {
			return accounts.RestoreUser(row), nil
		}
	}
	return nil, accounts.ErrUserNotFound
}

// UpdateUser replaces the stored user.
func (tx *Tx) UpdateUser(_ context.Context, user *accounts.User) error {
	row := user.State()
	if _, ok := tx.users[row.ID]; !ok {
		return accounts.ErrUserNotFound
	}
	tx.users[row.ID] = row
	return nil
}

// AppendEvents adds events to the outbox when the transaction commits.
func (tx *Tx) AppendEvents(_ context.Context, events ...accounts.Event) error {
	tx.events = append(tx.events, events...)
	return nil
}
