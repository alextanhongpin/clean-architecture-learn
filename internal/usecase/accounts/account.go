// Package accounts coordinates the accounts domain and storage. It declares the
// interfaces it needs; adapters satisfy them implicitly.
package accounts

import (
	"context"
	"crypto/rand"
	"time"

	"github.com/alextanhongpin/clean-architecture-learn/internal/domain/accounts"
)

// AccountStore is the storage Account needs inside a transaction.
type AccountStore interface {
	// CreateUser returns accounts.ErrEmailTaken when the email is in use.
	CreateUser(context.Context, *accounts.User) error
	// UserByToken returns accounts.ErrUserNotFound when no user has the token.
	UserByToken(context.Context, accounts.Token) (*accounts.User, error)
	// UpdateUser returns accounts.ErrUserNotFound when the user does not exist.
	UpdateUser(context.Context, *accounts.User) error
	// AppendEvents writes events to the outbox.
	AppendEvents(context.Context, ...accounts.Event) error
}

// UnitOfWork runs fn in one transaction: it commits when fn returns nil and
// rolls back otherwise. It may roll back and run fn again, so fn must be safe to
// repeat. fn must only use the store it is given.
type UnitOfWork func(ctx context.Context, fn func(context.Context, AccountStore) error) error

// UserView is a read model. It carries only what readers may see.
type UserView struct {
	ID        accounts.UserID
	Name      string
	Confirmed bool
}

// UserPage is one page of a list of users.
type UserPage struct {
	Users []UserView
	Next  accounts.UserID // The cursor for the next page, empty on the last one.
}

// UserLister reads users without loading aggregates.
type UserLister interface {
	// ListUsers returns at most limit users, sorted by name, byte by byte, then
	// ID. It starts after the user with ID after, or at the first user when after
	// is empty. It returns accounts.ErrCursorUnknown when no user has that ID.
	// limit must be at least 1.
	ListUsers(ctx context.Context, after accounts.UserID, limit int) (UserPage, error)
}

// Account groups the use cases around registering and confirming a user.
type Account struct {
	inTx  UnitOfWork
	users UserLister
	now   func() time.Time
}

// Option configures an Account.
type Option func(*Account)

// WithClock replaces time.Now.
func WithClock(now func() time.Time) Option {
	return func(a *Account) { a.now = now }
}

// NewAccount takes required dependencies as arguments and tunables as options.
func NewAccount(inTx UnitOfWork, users UserLister, opts ...Option) *Account {
	a := &Account{inTx: inTx, users: users, now: time.Now}
	for _, opt := range opts {
		opt(a)
	}
	return a
}

// Register creates an unconfirmed user and records UserRegistered in the same
// transaction.
func (a *Account) Register(ctx context.Context, name string, email accounts.Email) (accounts.UserID, error) {
	id := accounts.UserID(rand.Text())
	user, err := accounts.NewUser(id, name, email, accounts.Token(rand.Text()), a.now())
	if err != nil {
		return "", err
	}
	// Take the events once, outside the callback: a second run would find none.
	events := user.TakeEvents()

	err = a.inTx(ctx, func(ctx context.Context, store AccountStore) error {
		if err := store.CreateUser(ctx, user); err != nil {
			return err
		}
		return store.AppendEvents(ctx, events...)
	})
	if err != nil {
		return "", err
	}
	return id, nil
}

// ConfirmEmail confirms the user that owns token.
func (a *Account) ConfirmEmail(ctx context.Context, token accounts.Token) error {
	// A confirmed user is stored with an empty token, so never look one up.
	if token == "" {
		return accounts.ErrTokenRequired
	}

	return a.inTx(ctx, func(ctx context.Context, store AccountStore) error {
		user, err := store.UserByToken(ctx, token)
		if err != nil {
			return err
		}
		if err := user.ConfirmEmail(a.now()); err != nil {
			return err
		}
		if err := store.UpdateUser(ctx, user); err != nil {
			return err
		}
		return store.AppendEvents(ctx, user.TakeEvents()...)
	})
}

// ListUsers returns the read model directly; there is no rule to apply.
func (a *Account) ListUsers(ctx context.Context, after accounts.UserID, limit int) (UserPage, error) {
	return a.users.ListUsers(ctx, after, limit)
}
