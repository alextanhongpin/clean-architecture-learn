// Package accounts coordinates the accounts domain and storage. It declares the
// interfaces it needs; adapters satisfy them implicitly.
package accounts

import (
	"context"
	"crypto/rand"
	"time"

	"github.com/alextanhongpin/clean-architecture-learn/internal/domain/accounts"
)

// AccountStore is the storage Account needs inside a transaction. After a method
// returns an error, the callback of the UnitOfWork must return that error.
type AccountStore interface {
	// CreateUser returns accounts.ErrEmailTaken when the email is in use.
	CreateUser(context.Context, *accounts.User) error
	// UserByID returns accounts.ErrUserNotFound when no user has the ID.
	UserByID(context.Context, accounts.UserID) (*accounts.User, error)
	// UserByEmail returns accounts.ErrUserNotFound when no user has the email.
	UserByEmail(context.Context, accounts.Email) (*accounts.User, error)
	// UserByTokenHash returns accounts.ErrUserNotFound when no user has the hash.
	// An empty hash means that there is no token, so it matches nobody.
	UserByTokenHash(context.Context, accounts.TokenHash) (*accounts.User, error)
	// UpdateUser saves a user that was loaded or created in this transaction. Any
	// other user is a bug in the caller and gets an error without a domain kind.
	UpdateUser(context.Context, *accounts.User) error
	// AppendEvents writes events to the outbox.
	AppendEvents(context.Context, ...accounts.Event) error
}

// UnitOfWork runs fn in one transaction: it commits when fn returns nil and
// rolls back otherwise. It may roll back and run fn again, so fn must be safe to
// repeat. fn must only use the store it is given, and must return any error that
// the store returns.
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

// Issued is a new token and the address it must be sent to.
type Issued struct {
	Email accounts.Email
	Token accounts.Token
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
	user, err := accounts.NewUser(id, name, email)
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

// IssueToken creates a confirmation token for a user, which replaces any earlier
// one. Only its hash is stored, so this is the only time the raw value is
// available. It returns accounts.ErrAlreadyConfirmed or accounts.ErrUserNotFound.
func (a *Account) IssueToken(ctx context.Context, id accounts.UserID) (Issued, error) {
	token := accounts.Token(rand.Text()) // At least 128 random bits.
	var email accounts.Email
	err := a.inTx(ctx, func(ctx context.Context, store AccountStore) error {
		user, err := store.UserByID(ctx, id)
		if err != nil {
			return err
		}
		if err := user.IssueToken(accounts.HashToken(token), a.now()); err != nil {
			return err
		}
		email = user.State().Email
		return store.UpdateUser(ctx, user)
	})
	if err != nil {
		return Issued{}, err
	}
	return Issued{Email: email, Token: token}, nil
}

// RequestConfirmation asks for a new confirmation mail for the user with email. It
// returns accounts.ErrEmailFormat for a malformed one. The other domain errors say
// whether the email is registered, so do not show them to a stranger:
// accounts.ErrUserNotFound, ErrAlreadyConfirmed and ErrTokenStillValid.
func (a *Account) RequestConfirmation(ctx context.Context, email accounts.Email) error {
	if err := email.Validate(); err != nil {
		return err
	}
	return a.inTx(ctx, func(ctx context.Context, store AccountStore) error {
		user, err := store.UserByEmail(ctx, email)
		if err != nil {
			return err
		}
		if err := user.RequestConfirmation(a.now()); err != nil {
			return err
		}
		return store.AppendEvents(ctx, user.TakeEvents()...)
	})
}

// ConfirmEmail confirms the user that owns token.
func (a *Account) ConfirmEmail(ctx context.Context, token accounts.Token) error {
	if token == "" {
		return accounts.ErrTokenRequired
	}

	return a.inTx(ctx, func(ctx context.Context, store AccountStore) error {
		user, err := store.UserByTokenHash(ctx, accounts.HashToken(token))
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
