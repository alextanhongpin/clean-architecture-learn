// Package memory is an in-process storage adapter. Like adapter/postgres, it
// maps stored rows to domain types and storage failures to domain errors, and it
// passes the same tests, in adapter/storagetest.
package memory

import (
	"cmp"
	"context"
	"fmt"
	"maps"
	"slices"
	"sync"

	"github.com/alextanhongpin/clean-architecture-learn/internal/domain/accounts"
	"github.com/alextanhongpin/clean-architecture-learn/internal/domain/notifications"
	accountsuc "github.com/alextanhongpin/clean-architecture-learn/internal/usecase/accounts"
	notificationsuc "github.com/alextanhongpin/clean-architecture-learn/internal/usecase/notifications"
)

// Compile-time checks that the adapter still satisfies its ports.
var (
	_ accountsuc.AccountStore = (*Tx)(nil)
	_ accountsuc.UserLister   = (*DB)(nil)
	_ notificationsuc.Store   = (*DB)(nil)
)

// DB is an in-memory database. The zero value is ready to use, and all methods
// are safe for concurrent use.
type DB struct {
	mu            sync.Mutex
	users         map[accounts.UserID]accounts.UserState
	outbox        []outboxRow
	lastEventID   notifications.EventID
	notifications map[notifications.EventID]notifications.Notification

	relayMu sync.Mutex // Held by Relay so that events are delivered in order.
}

type outboxRow struct {
	id    notifications.EventID
	event accounts.Event
}

// Tx is the view of a DB inside a transaction.
type Tx struct {
	users  map[accounts.UserID]accounts.UserState
	events []accounts.Event
	seen   map[accounts.UserID]bool // Users loaded or created in this transaction.
	err    error                    // The first error that a method returned.
}

// remember keeps the first error, so that InTx can refuse to commit after it.
func (tx *Tx) remember(err *error) {
	if tx.err == nil {
		tx.err = *err
	}
}

// InTx runs fn against a copy of the data and publishes the copy only if fn
// returns nil. If fn returns nil although a method of Tx returned an error, InTx
// returns that error and publishes nothing, as Postgres would. Transactions run
// one at a time, so fn must not call db's methods.
func (db *DB) InTx(ctx context.Context, fn func(context.Context, *Tx) error) error {
	db.mu.Lock()
	defer db.mu.Unlock()

	if err := ctx.Err(); err != nil {
		return err
	}
	tx := &Tx{users: maps.Clone(db.users), seen: make(map[accounts.UserID]bool)}
	if tx.users == nil {
		tx.users = make(map[accounts.UserID]accounts.UserState)
	}
	if err := fn(ctx, tx); err != nil {
		return err
	}
	if tx.err != nil {
		return tx.err
	}
	db.users = tx.users
	for _, event := range tx.events {
		db.lastEventID++
		db.outbox = append(db.outbox, outboxRow{db.lastEventID, event})
	}
	return nil
}

// ListUsers returns up to limit users that come after the user with ID after,
// ordered by name, then ID. The position is found by looking up that user, so
// users added before it do not shift later pages.
func (db *DB) ListUsers(ctx context.Context, after accounts.UserID, limit int) (accountsuc.UserPage, error) {
	if err := ctx.Err(); err != nil {
		return accountsuc.UserPage{}, err
	}
	if limit < 1 {
		return accountsuc.UserPage{}, fmt.Errorf("memory: page limit %d is less than 1", limit)
	}

	db.mu.Lock()
	last, found := db.users[after]
	rows := slices.Collect(maps.Values(db.users))
	db.mu.Unlock()

	if after != "" {
		if !found {
			return accountsuc.UserPage{}, accounts.ErrCursorUnknown
		}
		rows = slices.DeleteFunc(rows, func(row accounts.UserState) bool {
			return compareUsers(row, last) <= 0
		})
	}
	slices.SortFunc(rows, compareUsers)

	var page accountsuc.UserPage
	if len(rows) > limit {
		rows = rows[:limit]
		page.Next = rows[limit-1].ID
	}
	for _, row := range rows {
		page.Users = append(page.Users, accountsuc.UserView{ID: row.ID, Name: row.Name, Confirmed: !row.ConfirmedAt.IsZero()})
	}
	return page, nil
}

// compareUsers orders users by name, then ID, both byte by byte.
func compareUsers(a, b accounts.UserState) int {
	return cmp.Or(cmp.Compare(a.Name, b.Name), cmp.Compare(a.ID, b.ID))
}

// Relay hands each outbox event and its ID to handle, in order, and removes it
// once handle succeeds. It stops at the first error, leaving that event for the
// next call, so delivery is at least once and handle must be idempotent.
func (db *DB) Relay(ctx context.Context, handle func(context.Context, notifications.EventID, accounts.Event) error) error {
	db.relayMu.Lock()
	defer db.relayMu.Unlock()

	for {
		db.mu.Lock()
		if len(db.outbox) == 0 {
			db.mu.Unlock()
			return nil
		}
		row := db.outbox[0]
		db.mu.Unlock()

		if err := handle(ctx, row.id, row.event); err != nil {
			return err
		}

		db.mu.Lock()
		db.outbox = db.outbox[1:]
		db.mu.Unlock()
	}
}

// FindNotification returns the result for an event, if there is one.
func (db *DB) FindNotification(ctx context.Context, id notifications.EventID) (n notifications.Notification, found bool, err error) {
	if err := ctx.Err(); err != nil {
		return notifications.Notification{}, false, err
	}
	db.mu.Lock()
	defer db.mu.Unlock()
	n, found = db.notifications[id]
	return n, found, nil
}

// SaveNotification stores the result for an event. A second result for the same
// event is a bug in the caller, so it is not a domain error.
func (db *DB) SaveNotification(ctx context.Context, n notifications.Notification) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	db.mu.Lock()
	defer db.mu.Unlock()
	if _, ok := db.notifications[n.EventID]; ok {
		return fmt.Errorf("memory: event %d already has a result", n.EventID)
	}
	if db.notifications == nil {
		db.notifications = make(map[notifications.EventID]notifications.Notification)
	}
	db.notifications[n.EventID] = n
	return nil
}

// CreateUser inserts a user, enforcing a unique email and ID. A duplicate ID is
// a bug in the caller, not a business rule, so it is not a domain error.
func (tx *Tx) CreateUser(_ context.Context, user *accounts.User) (err error) {
	defer tx.remember(&err)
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
	tx.seen[row.ID] = true
	return nil
}

// UserByID finds the user with an ID.
func (tx *Tx) UserByID(_ context.Context, id accounts.UserID) (_ *accounts.User, err error) {
	defer tx.remember(&err)
	row, ok := tx.users[id]
	if !ok {
		return nil, accounts.ErrUserNotFound
	}
	tx.seen[id] = true
	return accounts.RestoreUser(row), nil
}

// UserByEmail finds the user with an email.
func (tx *Tx) UserByEmail(_ context.Context, email accounts.Email) (_ *accounts.User, err error) {
	defer tx.remember(&err)
	for row := range maps.Values(tx.users) {
		if row.Email == email {
			tx.seen[row.ID] = true
			return accounts.RestoreUser(row), nil
		}
	}
	return nil, accounts.ErrUserNotFound
}

// UserByTokenHash finds the user whose token has the hash. Users without a token
// have an empty hash, so an empty hash finds nobody.
func (tx *Tx) UserByTokenHash(_ context.Context, hash accounts.TokenHash) (_ *accounts.User, err error) {
	defer tx.remember(&err)
	if hash == "" {
		return nil, accounts.ErrUserNotFound
	}
	for row := range maps.Values(tx.users) {
		if row.TokenHash == hash {
			tx.seen[row.ID] = true
			return accounts.RestoreUser(row), nil
		}
	}
	return nil, accounts.ErrUserNotFound
}

// UpdateUser replaces the stored user, which must have been loaded or created in
// this transaction. Anything else is a bug in the caller, so it is not a domain
// error.
func (tx *Tx) UpdateUser(_ context.Context, user *accounts.User) (err error) {
	defer tx.remember(&err)
	row := user.State()
	if !tx.seen[row.ID] {
		return fmt.Errorf("memory: user %q was not loaded or created in this transaction", row.ID)
	}
	tx.users[row.ID] = row
	return nil
}

// AppendEvents adds events to the outbox when the transaction commits.
func (tx *Tx) AppendEvents(_ context.Context, events ...accounts.Event) error {
	tx.events = append(tx.events, events...)
	return nil
}
