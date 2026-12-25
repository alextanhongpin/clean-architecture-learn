package accounts_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/alextanhongpin/clean-architecture-learn/internal/adapter/memory"
	"github.com/alextanhongpin/clean-architecture-learn/internal/domain/accounts"
	accountsuc "github.com/alextanhongpin/clean-architecture-learn/internal/usecase/accounts"
)

type fixture struct {
	*accountsuc.Account
	db  *memory.DB
	now time.Time
}

func newFixture() *fixture {
	f := &fixture{db: new(memory.DB), now: time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)}
	inTx := func(ctx context.Context, fn func(context.Context, accountsuc.AccountStore) error) error {
		return f.db.InTx(ctx, func(ctx context.Context, tx *memory.Tx) error { return fn(ctx, tx) })
	}
	f.Account = accountsuc.NewAccount(inTx, f.db, accountsuc.WithClock(func() time.Time { return f.now }))
	return f
}

func (f *fixture) events(t *testing.T) []accounts.Event {
	t.Helper()
	var events []accounts.Event
	err := f.db.Relay(t.Context(), func(_ context.Context, e accounts.Event) error {
		events = append(events, e)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return events
}

func (f *fixture) register(t *testing.T) accounts.Token {
	t.Helper()
	if _, err := f.Register(t.Context(), "Ann", "ann@example.com"); err != nil {
		t.Fatal(err)
	}
	events := f.events(t)
	if len(events) != 1 {
		t.Fatalf("got %d events, want 1", len(events))
	}
	return events[0].(accounts.UserRegistered).Token
}

func TestRegisterThenConfirm(t *testing.T) {
	f := newFixture()
	token := f.register(t)

	if err := f.ConfirmEmail(t.Context(), token); err != nil {
		t.Fatal(err)
	}
	page, err := f.ListUsers(t.Context(), "", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Users) != 1 || !page.Users[0].Confirmed || page.Next != "" {
		t.Errorf("got %+v, want one confirmed user on the last page", page)
	}
	if err := f.ConfirmEmail(t.Context(), token); !errors.Is(err, accounts.ErrUserNotFound) {
		t.Errorf("reusing a token = %v, want %v", err, accounts.ErrUserNotFound)
	}
}

func TestListUsersPassesCursorAndLimit(t *testing.T) {
	f := newFixture()
	for _, name := range []string{"Ann", "Bob", "Cat"} {
		if _, err := f.Register(t.Context(), name, accounts.Email(name+"@example.com")); err != nil {
			t.Fatal(err)
		}
	}
	first, err := f.ListUsers(t.Context(), "", 1)
	if err != nil {
		t.Fatal(err)
	}
	second, err := f.ListUsers(t.Context(), first.Next, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(second.Users) != 1 || second.Users[0].Name != "Bob" {
		t.Errorf("second page = %+v, want only Bob", second)
	}
	if _, err := f.ListUsers(t.Context(), "unknown", 1); !errors.Is(err, accounts.ErrCursorUnknown) {
		t.Errorf("ListUsers() = %v, want %v", err, accounts.ErrCursorUnknown)
	}
}

func TestRegisterDuplicateEmailLeavesNoEvent(t *testing.T) {
	f := newFixture()
	f.register(t)

	if _, err := f.Register(t.Context(), "Bob", "ann@example.com"); !errors.Is(err, accounts.ErrEmailTaken) {
		t.Fatalf("Register() = %v, want %v", err, accounts.ErrEmailTaken)
	}
	if events := f.events(t); len(events) != 0 {
		t.Errorf("rolled back transaction published %d events", len(events))
	}
}

func TestConfirmEmailExpired(t *testing.T) {
	f := newFixture()
	token := f.register(t)
	f.now = f.now.Add(accounts.ConfirmWithin + time.Second)

	if err := f.ConfirmEmail(t.Context(), token); !errors.Is(err, accounts.ErrTokenExpired) {
		t.Errorf("ConfirmEmail() = %v, want %v", err, accounts.ErrTokenExpired)
	}
}

func TestConfirmEmailRejectsEmptyToken(t *testing.T) {
	f := newFixture()
	if err := f.ConfirmEmail(t.Context(), f.register(t)); err != nil {
		t.Fatal(err)
	}
	if err := f.ConfirmEmail(t.Context(), ""); !errors.Is(err, accounts.ErrTokenRequired) {
		t.Errorf("ConfirmEmail() = %v, want %v", err, accounts.ErrTokenRequired)
	}
}

// A database adapter may roll back and run the callback again, for example
// after a serialization failure.
func TestRetriedTransactionKeepsEvents(t *testing.T) {
	db := new(memory.DB)
	errRetry := errors.New("serialization failure")
	inTx := func(ctx context.Context, fn func(context.Context, accountsuc.AccountStore) error) error {
		attempt := func(commit error) error {
			return db.InTx(ctx, func(ctx context.Context, tx *memory.Tx) error {
				if err := fn(ctx, tx); err != nil {
					return err
				}
				return commit
			})
		}
		if err := attempt(errRetry); !errors.Is(err, errRetry) {
			return err
		}
		return attempt(nil)
	}
	f := &fixture{Account: accountsuc.NewAccount(inTx, db), db: db}

	token := f.register(t) // Fails unless exactly one event was recorded.
	if err := f.ConfirmEmail(t.Context(), token); err != nil {
		t.Fatal(err)
	}
	if events := f.events(t); len(events) != 1 {
		t.Errorf("ConfirmEmail recorded %d events, want 1", len(events))
	}
}
