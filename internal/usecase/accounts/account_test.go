package accounts_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/alextanhongpin/clean-architecture-learn/internal/adapter/memory"
	"github.com/alextanhongpin/clean-architecture-learn/internal/domain/accounts"
	"github.com/alextanhongpin/clean-architecture-learn/internal/domain/notifications"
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
	err := f.db.Relay(t.Context(), func(_ context.Context, _ notifications.EventID, e accounts.Event) error {
		events = append(events, e)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return events
}

// register adds Ann and removes her event from the outbox.
func (f *fixture) register(t *testing.T) accounts.UserID {
	t.Helper()
	id, err := f.Register(t.Context(), "Ann", "ann@example.com")
	if err != nil {
		t.Fatal(err)
	}
	if got, want := f.events(t), []accounts.Event{accounts.UserRegistered{UserID: id}}; !slices.Equal(got, want) {
		t.Fatalf("Register recorded %+v, want %+v", got, want)
	}
	return id
}

func (f *fixture) issue(t *testing.T, id accounts.UserID) accounts.Token {
	t.Helper()
	issued, err := f.IssueToken(t.Context(), id)
	if err != nil {
		t.Fatal(err)
	}
	if issued.Email != "ann@example.com" {
		t.Errorf("issued for %q, want ann@example.com", string(issued.Email))
	}
	return issued.Token
}

func TestRegisterThenConfirm(t *testing.T) {
	f := newFixture()
	token := f.issue(t, f.register(t))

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

// The time that an event waits in the outbox does not use up the token.
func TestTokenExpiresAfterIssue(t *testing.T) {
	tests := map[string]struct {
		after time.Duration
		want  error
	}{
		"in time":  {accounts.ConfirmWithin, nil},
		"too late": {accounts.ConfirmWithin + time.Second, accounts.ErrTokenExpired},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			f := newFixture()
			id := f.register(t)
			f.now = f.now.Add(time.Hour)
			token := f.issue(t, id)
			f.now = f.now.Add(tt.after)

			if err := f.ConfirmEmail(t.Context(), token); !errors.Is(err, tt.want) {
				t.Errorf("ConfirmEmail() = %v, want %v", err, tt.want)
			}
		})
	}
}

func TestIssueTokenReplacesEarlierToken(t *testing.T) {
	f := newFixture()
	id := f.register(t)
	first, second := f.issue(t, id), f.issue(t, id)

	if err := f.ConfirmEmail(t.Context(), first); !errors.Is(err, accounts.ErrUserNotFound) {
		t.Errorf("ConfirmEmail(first token) = %v, want %v", err, accounts.ErrUserNotFound)
	}
	if err := f.ConfirmEmail(t.Context(), second); err != nil {
		t.Errorf("ConfirmEmail(second token) = %v, want nil", err)
	}
}

func TestIssueTokenErrors(t *testing.T) {
	f := newFixture()
	id := f.register(t)
	if err := f.ConfirmEmail(t.Context(), f.issue(t, id)); err != nil {
		t.Fatal(err)
	}
	for id, want := range map[accounts.UserID]error{id: accounts.ErrAlreadyConfirmed, "unknown": accounts.ErrUserNotFound} {
		issued, err := f.IssueToken(t.Context(), id)
		if !errors.Is(err, want) {
			t.Errorf("IssueToken(%s) = %v, want %v", id, err, want)
		}
		if issued != (accountsuc.Issued{}) {
			t.Errorf("IssueToken(%s) returned a token with its error", id)
		}
	}
}

func TestRequestConfirmation(t *testing.T) {
	f := newFixture()
	id := f.register(t)
	f.issue(t, id)

	refused := func(email accounts.Email, want error) {
		t.Helper()
		if err := f.RequestConfirmation(t.Context(), email); !errors.Is(err, want) {
			t.Errorf("RequestConfirmation(%q) = %v, want %v", email, err, want)
		}
		if events := f.events(t); len(events) != 0 {
			t.Errorf("RequestConfirmation(%q) recorded %+v", email, events)
		}
	}
	refused("ann@example.com", accounts.ErrTokenStillValid)
	refused("bob@example.com", accounts.ErrUserNotFound)
	refused("bob", accounts.ErrEmailFormat)

	f.now = f.now.Add(accounts.ConfirmWithin + time.Second)
	if err := f.RequestConfirmation(t.Context(), "ann@example.com"); err != nil {
		t.Fatal(err)
	}
	if got, want := f.events(t), []accounts.Event{accounts.ConfirmationRequested{UserID: id}}; !slices.Equal(got, want) {
		t.Errorf("events = %+v, want %+v", got, want)
	}
}

func TestIssuedIsRedacted(t *testing.T) {
	issued := accountsuc.Issued{Email: "ann@example.com", Token: "secret"}
	if got := fmt.Sprintf("%v %+v %#v", issued, issued, issued); strings.Contains(got, "secret") {
		t.Errorf("printing leaks the token: %s", got)
	}
	if got, err := json.Marshal(issued); err == nil {
		t.Errorf("json.Marshal() = %s, want an error", got)
	}
}

func TestConfirmEmailRejectsEmptyToken(t *testing.T) {
	f := newFixture()
	if err := f.ConfirmEmail(t.Context(), f.issue(t, f.register(t))); err != nil {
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

	id := f.register(t) // Fails unless exactly one event was recorded.
	token := f.issue(t, id)
	if err := f.ConfirmEmail(t.Context(), token); err != nil {
		t.Fatal(err)
	}
	if events := f.events(t); len(events) != 1 {
		t.Errorf("ConfirmEmail recorded %d events, want 1", len(events))
	}
}
