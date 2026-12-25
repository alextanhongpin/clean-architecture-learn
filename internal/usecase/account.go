// Package usecase coordinates domain objects and storage. It declares the
// interfaces it needs; adapters satisfy them implicitly.
package usecase

import (
	"context"
	"crypto/rand"
	"iter"
	"time"

	"github.com/alextanhongpin/clean-architecture-learn/internal/domain"
)

// AccountStore is the storage Account needs inside a transaction.
type AccountStore interface {
	// CreateUser returns domain.ErrEmailTaken when the email is in use.
	CreateUser(context.Context, *domain.User) error
	// UserByToken returns domain.ErrUserNotFound when no user has the token.
	UserByToken(context.Context, domain.Token) (*domain.User, error)
	// UpdateUser returns domain.ErrUserNotFound when the user does not exist.
	UpdateUser(context.Context, *domain.User) error
	// AppendEvents writes events to the outbox.
	AppendEvents(context.Context, ...domain.Event) error
}

// UnitOfWork runs fn in one transaction: it commits when fn returns nil and
// rolls back otherwise. It may roll back and run fn again, so fn must be safe to
// repeat. fn must only use the store it is given.
type UnitOfWork func(ctx context.Context, fn func(context.Context, AccountStore) error) error

// UserView is a read model. It carries only what readers may see.
type UserView struct {
	ID        domain.UserID
	Name      string
	Confirmed bool
}

// UserLister reads users without loading aggregates. Iteration stops after the
// first non-nil error.
type UserLister interface {
	ListUsers(context.Context) iter.Seq2[UserView, error]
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
func (a *Account) Register(ctx context.Context, name string, email domain.Email) (domain.UserID, error) {
	id := domain.UserID(rand.Text())
	user, err := domain.NewUser(id, name, email, domain.Token(rand.Text()), a.now())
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
func (a *Account) ConfirmEmail(ctx context.Context, token domain.Token) error {
	// A confirmed user is stored with an empty token, so never look one up.
	if token == "" {
		return domain.ErrTokenRequired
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
func (a *Account) ListUsers(ctx context.Context) iter.Seq2[UserView, error] {
	return a.users.ListUsers(ctx)
}
