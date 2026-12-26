// Package storagetest holds the tests that every storage adapter must pass. They
// use only the interfaces that the use cases declare, so they show whether one
// adapter can replace another.
package storagetest

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/alextanhongpin/clean-architecture-learn/internal/domain"
	"github.com/alextanhongpin/clean-architecture-learn/internal/domain/accounts"
	"github.com/alextanhongpin/clean-architecture-learn/internal/domain/notifications"
	accountsuc "github.com/alextanhongpin/clean-architecture-learn/internal/usecase/accounts"
	notificationsuc "github.com/alextanhongpin/clean-architecture-learn/internal/usecase/notifications"
)

// Storage is one storage adapter, as cmd/ would connect it.
type Storage struct {
	InTx          accountsuc.UnitOfWork
	Users         accountsuc.UserLister
	Notifications notificationsuc.Store
	Relay         func(context.Context, func(context.Context, notifications.EventID, accounts.Event) error) error
}

// Run runs every test. open must return an empty storage each time.
func Run(t *testing.T, open func(*testing.T) Storage) {
	tests := []struct {
		name string
		run  func(*testing.T, Storage)
	}{
		{"callback error rolls back", testCallbackErrorRollsBack},
		{"duplicate email", testDuplicateEmail},
		{"duplicate ID", testDuplicateID},
		{"unknown user", testUnknownUser},
		{"find a user by email", testUserByEmail},
		{"update of a user from an earlier transaction", testUpdateFromEarlierTransaction},
		{"save and load a user", testSaveAndLoad},
		{"list is sorted by byte, then ID", testListOrder},
		{"last page", testLastPage},
		{"users added between pages", testUsersAddedBetweenPages},
		{"unknown cursor", testUnknownCursor},
		{"limit below 1", testLimitBelowOne},
		{"failed event is delivered again", testFailedEventIsDeliveredAgain},
		{"first result of an event stays", testFirstResultStays},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { tt.run(t, open(t)) })
	}
	t.Run("ignored store error rolls back", func(t *testing.T) { testIgnoredStoreError(t, open) })
}

var (
	errBoom = errors.New("boom")
	// Not a whole number of microseconds, because Postgres rounds to one.
	now = time.Date(2026, 1, 2, 3, 4, 5, 123456789, time.UTC)
)

func testCallbackErrorRollsBack(t *testing.T, s Storage) {
	err := s.InTx(t.Context(), func(ctx context.Context, store accountsuc.AccountStore) error {
		writeUserAndEvent(t, ctx, store)
		return errBoom
	})
	if !errors.Is(err, errBoom) {
		t.Errorf("InTx() = %v, want %v", err, errBoom)
	}
	wantEmpty(t, s)
}

func testIgnoredStoreError(t *testing.T, open func(*testing.T) Storage) {
	tests := map[string]struct {
		fail func(context.Context, accountsuc.AccountStore) error
		want error // Nil if any error will do.
	}{
		"email taken": {func(ctx context.Context, store accountsuc.AccountStore) error {
			return store.CreateUser(ctx, accounts.RestoreUser(accounts.UserState{ID: "2", Name: "Bob", Email: "1@example.com"}))
		}, accounts.ErrEmailTaken},
		"unknown ID": {func(ctx context.Context, store accountsuc.AccountStore) error {
			_, err := store.UserByID(ctx, "2")
			return err
		}, accounts.ErrUserNotFound},
		"unknown email": {func(ctx context.Context, store accountsuc.AccountStore) error {
			_, err := store.UserByEmail(ctx, "unknown@example.com")
			return err
		}, accounts.ErrUserNotFound},
		"unknown hash": {func(ctx context.Context, store accountsuc.AccountStore) error {
			_, err := store.UserByTokenHash(ctx, accounts.HashToken("unknown"))
			return err
		}, accounts.ErrUserNotFound},
		"user from another transaction": {func(ctx context.Context, store accountsuc.AccountStore) error {
			return store.UpdateUser(ctx, accounts.RestoreUser(accounts.UserState{ID: "2"}))
		}, nil},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			s := open(t)
			var first error
			err := s.InTx(t.Context(), func(ctx context.Context, store accountsuc.AccountStore) error {
				writeUserAndEvent(t, ctx, store)
				if first = tt.fail(ctx, store); first == nil {
					t.Error("the store returned no error")
				}
				// A second error must not replace the first.
				_ = store.UpdateUser(ctx, accounts.RestoreUser(accounts.UserState{ID: "3"}))
				return nil
			})
			if err == nil || !errors.Is(err, first) || (tt.want != nil && !errors.Is(err, tt.want)) {
				t.Errorf("InTx() = %v, want the first error of the store, %v", err, first)
			}
			wantEmpty(t, s)
		})
	}
}

func testDuplicateEmail(t *testing.T, s Storage) {
	createUsers(t, s, accounts.UserState{ID: "1", Name: "Ann"})
	err := create(t, s, accounts.UserState{ID: "2", Name: "Bob", Email: "1@example.com"})
	if !errors.Is(err, accounts.ErrEmailTaken) {
		t.Errorf("CreateUser() = %v, want %v", err, accounts.ErrEmailTaken)
	}
	if got, want := listIDs(t, s), []accounts.UserID{"1"}; !slices.Equal(got, want) {
		t.Errorf("stored users %v, want %v", got, want)
	}
}

func testDuplicateID(t *testing.T, s Storage) {
	createUsers(t, s, accounts.UserState{ID: "1", Name: "Ann"})
	wantPlainError(t, create(t, s, accounts.UserState{ID: "1", Name: "Bob", Email: "bob@example.com"}))
	if page := listPage(t, s, "", 10); len(page.Users) != 1 || page.Users[0].Name != "Ann" {
		t.Errorf("stored users %+v, want only Ann", page.Users)
	}
}

func testUnknownUser(t *testing.T, s Storage) {
	createUsers(t, s,
		accounts.UserState{ID: "1", Name: "Ann"}, // No token, so an empty hash must not find this user.
		accounts.UserState{ID: "2", Name: "Bob", TokenHash: accounts.HashToken("secret"), TokenIssuedAt: now},
	)
	tests := map[string]func(context.Context, accountsuc.AccountStore) (*accounts.User, error){
		"ID": func(ctx context.Context, store accountsuc.AccountStore) (*accounts.User, error) {
			return store.UserByID(ctx, "3")
		},
		"email": func(ctx context.Context, store accountsuc.AccountStore) (*accounts.User, error) {
			return store.UserByEmail(ctx, "3@example.com")
		},
		"hash": func(ctx context.Context, store accountsuc.AccountStore) (*accounts.User, error) {
			return store.UserByTokenHash(ctx, accounts.HashToken("unknown"))
		},
		"empty hash": func(ctx context.Context, store accountsuc.AccountStore) (*accounts.User, error) {
			return store.UserByTokenHash(ctx, "")
		},
	}
	for name, find := range tests {
		t.Run(name, func(t *testing.T) {
			err := s.InTx(t.Context(), func(ctx context.Context, store accountsuc.AccountStore) error {
				_, err := find(ctx, store)
				return err
			})
			if !errors.Is(err, accounts.ErrUserNotFound) {
				t.Errorf("got %v, want %v", err, accounts.ErrUserNotFound)
			}
		})
	}
}

// The user must be complete, and the same transaction may update it.
func testUserByEmail(t *testing.T, s Storage) {
	ann := accounts.UserState{ID: "1", Name: "Ann", Email: "1@example.com", TokenHash: accounts.HashToken("secret"), TokenIssuedAt: now}
	createUsers(t, s, ann, accounts.UserState{ID: "2", Name: "Bob"})
	err := s.InTx(t.Context(), func(ctx context.Context, store accountsuc.AccountStore) error {
		user, err := store.UserByEmail(ctx, "1@example.com")
		if err != nil {
			return err
		}
		compareState(t, user.State(), ann)
		return store.UpdateUser(ctx, user)
	})
	if err != nil {
		t.Error(err)
	}
}

func testUpdateFromEarlierTransaction(t *testing.T, s Storage) {
	before := accounts.UserState{ID: "1", Name: "Ann", Email: "1@example.com"}
	createUsers(t, s, before)

	var user *accounts.User
	err := s.InTx(t.Context(), func(ctx context.Context, store accountsuc.AccountStore) (err error) {
		user, err = store.UserByID(ctx, "1")
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := user.IssueToken(accounts.HashToken("secret"), now); err != nil {
		t.Fatal(err)
	}
	wantPlainError(t, s.InTx(t.Context(), func(ctx context.Context, store accountsuc.AccountStore) error {
		return store.UpdateUser(ctx, user)
	}))
	wantUser(t, s, before)
}

func testSaveAndLoad(t *testing.T, s Storage) {
	hash := accounts.HashToken("secret")
	waiting := accounts.UserState{ID: "1", Name: "Zoë", Email: "1@example.com", TokenHash: hash, TokenIssuedAt: now}
	confirmed := accounts.UserState{ID: "2", Name: "Bob", Email: "2@example.com", ConfirmedAt: now}
	fresh := accounts.UserState{ID: "3", Name: "Cat", Email: "3@example.com"}
	createUsers(t, s, waiting, confirmed, fresh)
	for _, want := range []accounts.UserState{waiting, confirmed, fresh} {
		wantUser(t, s, want)
	}

	// Find Zoë by hash and confirm them, which clears the token fields. Then update
	// them once more in the same transaction.
	err := s.InTx(t.Context(), func(ctx context.Context, store accountsuc.AccountStore) error {
		user, err := store.UserByTokenHash(ctx, hash)
		if err != nil {
			return err
		}
		compareState(t, user.State(), waiting)
		if err := user.ConfirmEmail(now.Add(time.Minute)); err != nil {
			return err
		}
		if err := store.UpdateUser(ctx, user); err != nil {
			return err
		}
		state := user.State()
		state.Name = "Zoé"
		return store.UpdateUser(ctx, accounts.RestoreUser(state))
	})
	if err != nil {
		t.Fatal(err)
	}
	wantUser(t, s, accounts.UserState{ID: "1", Name: "Zoé", Email: "1@example.com", ConfirmedAt: now.Add(time.Minute)})
	wantUser(t, s, confirmed) // The others did not change.

	// Load by ID and update.
	fresh.TokenHash, fresh.TokenIssuedAt = accounts.HashToken("other"), now
	err = s.InTx(t.Context(), func(ctx context.Context, store accountsuc.AccountStore) error {
		user, err := store.UserByID(ctx, "3")
		if err != nil {
			return err
		}
		if err := user.IssueToken(fresh.TokenHash, now); err != nil {
			return err
		}
		return store.UpdateUser(ctx, user)
	})
	if err != nil {
		t.Fatal(err)
	}
	wantUser(t, s, fresh)

	// A user that was created in the transaction can be updated in it.
	created := accounts.UserState{ID: "4", Name: "Dan", Email: "4@example.com"}
	updated := created
	updated.TokenHash, updated.TokenIssuedAt = hash, now
	err = s.InTx(t.Context(), func(ctx context.Context, store accountsuc.AccountStore) error {
		if err := store.CreateUser(ctx, accounts.RestoreUser(created)); err != nil {
			return err
		}
		return store.UpdateUser(ctx, accounts.RestoreUser(updated))
	})
	if err != nil {
		t.Fatal(err)
	}
	wantUser(t, s, updated)

	want := map[accounts.UserID]bool{"1": true, "2": true, "3": false, "4": false}
	for _, user := range listPage(t, s, "", 10).Users {
		if user.Confirmed != want[user.ID] {
			t.Errorf("listed user %s as confirmed = %t", user.ID, user.Confirmed)
		}
	}
}

func testListOrder(t *testing.T, s Storage) {
	createUsers(t, s,
		accounts.UserState{ID: "3", Name: "Bob"},
		accounts.UserState{ID: "a", Name: "Bob"},
		accounts.UserState{ID: "B", Name: "Bob"},
		accounts.UserState{ID: "7", Name: "Émile"},
		accounts.UserState{ID: "2", Name: "bob"},
		accounts.UserState{ID: "6", Name: "Cat"},
		accounts.UserState{ID: "1", Name: "Bob"},
	)
	// Byte by byte, upper case sorts before lower case, and É after both.
	want := []accounts.UserID{"1", "3", "B", "a", "6", "2", "7"}
	if got := listIDs(t, s); !slices.Equal(got, want) {
		t.Errorf("listed %v, want %v", got, want)
	}

	// The cursor must follow the same order.
	var got []accounts.UserID
	var after accounts.UserID
	for range want {
		page := listPage(t, s, after, 1)
		for _, user := range page.Users {
			got = append(got, user.ID)
		}
		after = page.Next
	}
	if !slices.Equal(got, want) || after != "" {
		t.Errorf("pages of one returned %v and next %q, want %v and no next", got, after, want)
	}
}

func testLastPage(t *testing.T, s Storage) {
	createUsers(t, s,
		accounts.UserState{ID: "1", Name: "Ann"},
		accounts.UserState{ID: "2", Name: "Bob"},
		accounts.UserState{ID: "3", Name: "Cat"},
	)
	tests := map[string]struct {
		after     accounts.UserID
		limit     int
		wantUsers int
		wantNext  accounts.UserID
	}{
		"more users than the limit": {"", 2, 2, "2"},
		"as many as the limit":      {"", 3, 3, ""},
		"fewer than the limit":      {"", 4, 3, ""},
		"second page, full":         {"1", 2, 2, ""},
		"second page, partly full":  {"2", 2, 1, ""},
		"after the last user":       {"3", 2, 0, ""},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			page := listPage(t, s, tt.after, tt.limit)
			if len(page.Users) != tt.wantUsers || page.Next != tt.wantNext {
				t.Errorf("got %+v, want %d users and next %q", page, tt.wantUsers, tt.wantNext)
			}
		})
	}
}

func testUsersAddedBetweenPages(t *testing.T, s Storage) {
	createUsers(t, s,
		accounts.UserState{ID: "10", Name: "Ann"},
		accounts.UserState{ID: "50", Name: "Bob"},
		accounts.UserState{ID: "20", Name: "Bob"},
		accounts.UserState{ID: "40", Name: "Bob"},
		accounts.UserState{ID: "30", Name: "Bob"},
		accounts.UserState{ID: "60", Name: "Cat"},
	)
	// After each page, one user is added that sorts before the cursor and, except
	// at the end, one that sorts after it.
	added := [][]accounts.UserState{
		{{ID: "11", Name: "Ann"}, {ID: "35", Name: "Bob"}},
		{{ID: "05", Name: "Bob"}, {ID: "70", Name: "Dan"}},
		{{ID: "12", Name: "Ann"}},
	}

	var got []accounts.UserID
	var after accounts.UserID
	for i := 0; ; i++ {
		page := listPage(t, s, after, 2)
		for _, user := range page.Users {
			got = append(got, user.ID)
		}
		if page.Next == "" {
			break
		}
		if i == 10 {
			t.Fatalf("no last page after %v", got)
		}
		if i < len(added) {
			createUsers(t, s, added[i]...)
		}
		after = page.Next
	}
	// 11, 05 and 12 were added behind the cursor, 35 and 70 ahead of it.
	if want := []accounts.UserID{"10", "20", "30", "35", "40", "50", "60", "70"}; !slices.Equal(got, want) {
		t.Errorf("pages returned %v, want %v", got, want)
	}
}

func testUnknownCursor(t *testing.T, s Storage) {
	createUsers(t, s, accounts.UserState{ID: "1", Name: "Ann"})
	if _, err := s.Users.ListUsers(t.Context(), "2", 10); !errors.Is(err, accounts.ErrCursorUnknown) {
		t.Errorf("ListUsers() = %v, want %v", err, accounts.ErrCursorUnknown)
	}
}

func testLimitBelowOne(t *testing.T, s Storage) {
	for _, limit := range []int{0, -1} {
		_, err := s.Users.ListUsers(t.Context(), "", limit)
		wantPlainError(t, err)
	}
}

func testFailedEventIsDeliveredAgain(t *testing.T, s Storage) {
	events := []accounts.Event{
		accounts.UserRegistered{UserID: "1"},
		accounts.EmailConfirmed{UserID: "2"},
		accounts.ConfirmationRequested{UserID: "3"},
	}
	err := s.InTx(t.Context(), func(ctx context.Context, store accountsuc.AccountStore) error {
		return store.AppendEvents(ctx, events...)
	})
	if err != nil {
		t.Fatal(err)
	}

	var ids []notifications.EventID
	var got []accounts.Event
	handle := func(_ context.Context, id notifications.EventID, event accounts.Event) error {
		ids, got = append(ids, id), append(got, event)
		if len(got) == 2 {
			return errBoom
		}
		return nil
	}
	if err := s.Relay(t.Context(), handle); !errors.Is(err, errBoom) {
		t.Fatalf("Relay() = %v, want %v", err, errBoom)
	}
	if want := events[:2]; !slices.Equal(got, want) {
		t.Fatalf("the first run delivered %+v, want %+v", got, want)
	}
	if err := s.Relay(t.Context(), handle); err != nil {
		t.Fatal(err)
	}
	if want := []accounts.Event{events[0], events[1], events[1], events[2]}; !slices.Equal(got, want) {
		t.Fatalf("both runs delivered %+v, want %+v", got, want)
	}
	// The failed event keeps its ID, and later events have higher ones.
	if ids[0] >= ids[1] || ids[1] != ids[2] || ids[2] >= ids[3] {
		t.Errorf("event IDs %v, want the second one twice and the others in order", ids)
	}
	wantNoEvents(t, s)
}

func testFirstResultStays(t *testing.T, s Storage) {
	for id, result := range map[notifications.EventID]notifications.Result{1: notifications.Sent, 2: notifications.Rejected} {
		first := notifications.Notification{EventID: id, Result: result, RecordedAt: now}
		if err := s.Notifications.SaveNotification(t.Context(), first); err != nil {
			t.Fatal(err)
		}
		second := notifications.Notification{EventID: id, Result: notifications.Sent, RecordedAt: now.Add(time.Hour)}
		wantPlainError(t, s.Notifications.SaveNotification(t.Context(), second))

		got, found, err := s.Notifications.FindNotification(t.Context(), id)
		if err != nil || !found || got.EventID != id || got.Result != result || !sameTime(got.RecordedAt, now) {
			t.Errorf("FindNotification(%d) = %+v, %t, %v, want %+v", id, got, found, err, first)
		}
	}
	if got, found, err := s.Notifications.FindNotification(t.Context(), 3); err != nil || found {
		t.Errorf("FindNotification(3) = %+v, %t, %v, want nothing", got, found, err)
	}
}

// writeUserAndEvent makes changes that the test expects to be rolled back.
func writeUserAndEvent(t *testing.T, ctx context.Context, store accountsuc.AccountStore) {
	t.Helper()
	user := accounts.RestoreUser(accounts.UserState{ID: "1", Name: "Ann", Email: "1@example.com"})
	if err := errors.Join(store.CreateUser(ctx, user), store.AppendEvents(ctx, accounts.UserRegistered{UserID: "1"})); err != nil {
		t.Error(err)
	}
}

func wantEmpty(t *testing.T, s Storage) {
	t.Helper()
	if ids := listIDs(t, s); len(ids) != 0 {
		t.Errorf("rolled back users are visible: %v", ids)
	}
	wantNoEvents(t, s)
}

func wantNoEvents(t *testing.T, s Storage) {
	t.Helper()
	err := s.Relay(t.Context(), func(_ context.Context, id notifications.EventID, event accounts.Event) error {
		t.Errorf("unexpected event %d: %+v", id, event)
		return nil
	})
	if err != nil {
		t.Error(err)
	}
}

// wantPlainError checks for an error that reports a bug, not a broken rule.
func wantPlainError(t *testing.T, err error) {
	t.Helper()
	if err == nil {
		t.Error("got no error")
	}
	for _, kind := range []error{domain.ErrInvalid, domain.ErrNotFound, domain.ErrConflict, domain.ErrExpired} {
		if errors.Is(err, kind) {
			t.Errorf("got %v, want an error without a domain kind", err)
		}
	}
}

// create stores one user in its own transaction.
func create(t *testing.T, s Storage, row accounts.UserState) error {
	t.Helper()
	return s.InTx(t.Context(), func(ctx context.Context, store accountsuc.AccountStore) error {
		return store.CreateUser(ctx, accounts.RestoreUser(row))
	})
}

// createUsers stores rows, each with an email made from its ID.
func createUsers(t *testing.T, s Storage, rows ...accounts.UserState) {
	t.Helper()
	for _, row := range rows {
		row.Email = accounts.Email(row.ID + "@example.com")
		if err := create(t, s, row); err != nil {
			t.Fatal(err)
		}
	}
}

func wantUser(t *testing.T, s Storage, want accounts.UserState) {
	t.Helper()
	err := s.InTx(t.Context(), func(ctx context.Context, store accountsuc.AccountStore) error {
		user, err := store.UserByID(ctx, want.ID)
		if err != nil {
			return err
		}
		compareState(t, user.State(), want)
		return nil
	})
	if err != nil {
		t.Errorf("load user %s: %v", want.ID, err)
	}
}

func compareState(t *testing.T, got, want accounts.UserState) {
	t.Helper()
	timesMatch := sameTime(got.TokenIssuedAt, want.TokenIssuedAt) && sameTime(got.ConfirmedAt, want.ConfirmedAt)
	printed := got
	got.TokenIssuedAt, got.ConfirmedAt = want.TokenIssuedAt, want.ConfirmedAt
	if got != want || !timesMatch {
		t.Errorf("loaded %+v, want %+v", printed, want)
	}
}

// sameTime compares to the microsecond, which is what Postgres stores. A zero
// time has a meaning of its own, so it equals only another zero time.
func sameTime(a, b time.Time) bool {
	return a.IsZero() == b.IsZero() && a.Sub(b).Abs() < time.Microsecond
}

func listPage(t *testing.T, s Storage, after accounts.UserID, limit int) accountsuc.UserPage {
	t.Helper()
	page, err := s.Users.ListUsers(t.Context(), after, limit)
	if err != nil {
		t.Fatal(err)
	}
	return page
}

// listIDs returns the IDs of all users, which must fit on one page of 100.
func listIDs(t *testing.T, s Storage) []accounts.UserID {
	t.Helper()
	page := listPage(t, s, "", 100)
	if page.Next != "" {
		t.Fatal("more than 100 users")
	}
	var ids []accounts.UserID
	for _, user := range page.Users {
		ids = append(ids, user.ID)
	}
	return ids
}
