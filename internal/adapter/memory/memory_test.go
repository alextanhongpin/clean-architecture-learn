package memory_test

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/alextanhongpin/clean-architecture-learn/internal/adapter/memory"
	"github.com/alextanhongpin/clean-architecture-learn/internal/domain/accounts"
	"github.com/alextanhongpin/clean-architecture-learn/internal/domain/notifications"
	accountsuc "github.com/alextanhongpin/clean-architecture-learn/internal/usecase/accounts"
)

func TestInTxRollsBack(t *testing.T) {
	db := new(memory.DB)
	boom := errors.New("boom")
	err := db.InTx(t.Context(), func(ctx context.Context, tx *memory.Tx) error {
		user := accounts.RestoreUser(accounts.UserState{ID: "1", Email: "ann@example.com"})
		if err := tx.CreateUser(ctx, user); err != nil {
			t.Fatal(err)
		}
		return boom
	})
	if !errors.Is(err, boom) {
		t.Fatalf("InTx() = %v, want %v", err, boom)
	}
	if ids := listIDs(t, db); len(ids) != 0 {
		t.Errorf("rolled back users are visible: %v", ids)
	}
}

func TestRelayRetriesFailedEvent(t *testing.T) {
	db := new(memory.DB)
	err := db.InTx(t.Context(), func(ctx context.Context, tx *memory.Tx) error {
		return tx.AppendEvents(ctx, accounts.EmailConfirmed{UserID: "1"}, accounts.EmailConfirmed{UserID: "2"})
	})
	if err != nil {
		t.Fatal(err)
	}

	boom := errors.New("boom")
	type delivery struct {
		id   notifications.EventID
		user accounts.UserID
	}
	var got []delivery
	fail := true
	handle := func(_ context.Context, id notifications.EventID, e accounts.Event) error {
		user := e.(accounts.EmailConfirmed).UserID
		got = append(got, delivery{id, user})
		if user == "2" && fail {
			fail = false
			return boom
		}
		return nil
	}
	if err := db.Relay(t.Context(), handle); !errors.Is(err, boom) {
		t.Fatalf("Relay() = %v, want %v", err, boom)
	}
	if err := db.Relay(t.Context(), handle); err != nil {
		t.Fatal(err)
	}
	// The failed event keeps its ID.
	if want := []delivery{{1, "1"}, {2, "2"}, {2, "2"}}; !slices.Equal(got, want) {
		t.Errorf("delivered %v, want %v", got, want)
	}
}

func TestEventIDsAreNotReused(t *testing.T) {
	db := new(memory.DB)
	var got []notifications.EventID
	for range 3 {
		err := db.InTx(t.Context(), func(ctx context.Context, tx *memory.Tx) error {
			return tx.AppendEvents(ctx, accounts.EmailConfirmed{UserID: "1"})
		})
		if err != nil {
			t.Fatal(err)
		}
		// Empty the outbox each time.
		err = db.Relay(t.Context(), func(_ context.Context, id notifications.EventID, _ accounts.Event) error {
			got = append(got, id)
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if want := []notifications.EventID{1, 2, 3}; !slices.Equal(got, want) {
		t.Errorf("event IDs %v, want %v", got, want)
	}
}

func TestFindUser(t *testing.T) {
	db := new(memory.DB)
	hash := accounts.HashToken("secret")
	createUsers(t, db,
		accounts.UserState{ID: "1", Name: "Ann"}, // No token yet.
		accounts.UserState{ID: "2", Name: "Bob", TokenHash: hash},
		accounts.UserState{ID: "3", Name: "Cat", TokenHash: accounts.HashToken("other")},
	)
	byID := func(id accounts.UserID) func(context.Context, *memory.Tx) (*accounts.User, error) {
		return func(ctx context.Context, tx *memory.Tx) (*accounts.User, error) { return tx.UserByID(ctx, id) }
	}
	byHash := func(hash accounts.TokenHash) func(context.Context, *memory.Tx) (*accounts.User, error) {
		return func(ctx context.Context, tx *memory.Tx) (*accounts.User, error) { return tx.UserByTokenHash(ctx, hash) }
	}
	tests := map[string]struct {
		find func(context.Context, *memory.Tx) (*accounts.User, error)
		want accounts.UserID // Empty when nobody is found.
	}{
		"by ID":           {byID("2"), "2"},
		"by unknown ID":   {byID("4"), ""},
		"by hash":         {byHash(hash), "2"},
		"by unknown hash": {byHash(accounts.HashToken("unknown")), ""},
		"by empty hash":   {byHash(""), ""},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			var got *accounts.User
			err := db.InTx(t.Context(), func(ctx context.Context, tx *memory.Tx) (err error) {
				got, err = tt.find(ctx, tx)
				return err
			})
			if tt.want == "" {
				if !errors.Is(err, accounts.ErrUserNotFound) {
					t.Errorf("got %v, %v, want %v", got, err, accounts.ErrUserNotFound)
				}
				return
			}
			if err != nil || got.State().ID != tt.want {
				t.Errorf("got %v, %v, want user %s", got, err, tt.want)
			}
		})
	}
}

func TestNotificationsKeepFirstResult(t *testing.T) {
	db := new(memory.DB)
	first := notifications.Notification{EventID: 1, Result: notifications.Sent, RecordedAt: time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)}
	if err := db.SaveNotification(t.Context(), first); err != nil {
		t.Fatal(err)
	}
	if err := db.SaveNotification(t.Context(), notifications.Notification{EventID: 1, Result: notifications.Rejected}); err == nil {
		t.Error("SaveNotification() accepted a second result for one event")
	}
	if got, found, err := db.FindNotification(t.Context(), 1); err != nil || !found || got != first {
		t.Errorf("FindNotification(1) = %+v, %t, %v, want %+v", got, found, err, first)
	}
	if got, found, err := db.FindNotification(t.Context(), 2); err != nil || found {
		t.Errorf("FindNotification(2) = %+v, %t, %v, want nothing", got, found, err)
	}
}

func TestNotificationsStopWhenCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	db := new(memory.DB)
	if err := db.SaveNotification(ctx, notifications.Notification{EventID: 1}); !errors.Is(err, context.Canceled) {
		t.Errorf("SaveNotification() = %v, want %v", err, context.Canceled)
	}
	if _, _, err := db.FindNotification(ctx, 1); !errors.Is(err, context.Canceled) {
		t.Errorf("FindNotification() = %v, want %v", err, context.Canceled)
	}
}

func TestCreateUserKeepsExistingID(t *testing.T) {
	db := new(memory.DB)
	create := func(name string, email accounts.Email) error {
		return db.InTx(t.Context(), func(ctx context.Context, tx *memory.Tx) error {
			return tx.CreateUser(ctx, accounts.RestoreUser(accounts.UserState{ID: "1", Name: name, Email: email}))
		})
	}
	if err := create("Ann", "ann@example.com"); err != nil {
		t.Fatal(err)
	}
	if err := create("Bob", "bob@example.com"); err == nil {
		t.Error("CreateUser() accepted an ID that is already stored")
	}
	page, err := db.ListUsers(t.Context(), "", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Users) != 1 || page.Users[0].Name != "Ann" {
		t.Errorf("stored users %+v, want only Ann", page.Users)
	}
}

func TestCreateUserRejectsDuplicateEmail(t *testing.T) {
	db := new(memory.DB)
	err := db.InTx(t.Context(), func(ctx context.Context, tx *memory.Tx) error {
		ann := accounts.RestoreUser(accounts.UserState{ID: "1", Name: "Ann", Email: "ann@example.com"})
		if err := tx.CreateUser(ctx, ann); err != nil {
			return err
		}
		bob := accounts.RestoreUser(accounts.UserState{ID: "2", Name: "Bob", Email: "ann@example.com"})
		if err := tx.CreateUser(ctx, bob); !errors.Is(err, accounts.ErrEmailTaken) {
			t.Errorf("CreateUser() = %v, want %v", err, accounts.ErrEmailTaken)
		}
		return nil // Commit, so that a rollback cannot hide a bad write.
	})
	if err != nil {
		t.Fatal(err)
	}
	if got, want := listIDs(t, db), []accounts.UserID{"1"}; !slices.Equal(got, want) {
		t.Errorf("stored users %v, want %v", got, want)
	}
}

func TestUpdateUserRejectsUnknownUser(t *testing.T) {
	db := new(memory.DB)
	err := db.InTx(t.Context(), func(ctx context.Context, tx *memory.Tx) error {
		return tx.UpdateUser(ctx, accounts.RestoreUser(accounts.UserState{ID: "1"}))
	})
	if !errors.Is(err, accounts.ErrUserNotFound) {
		t.Errorf("UpdateUser() = %v, want %v", err, accounts.ErrUserNotFound)
	}
}

func TestListUsersOrdersByNameThenID(t *testing.T) {
	db := new(memory.DB)
	createUsers(t, db,
		accounts.UserState{ID: "3", Name: "Bob"},
		accounts.UserState{ID: "a", Name: "Bob"},
		accounts.UserState{ID: "B", Name: "Bob"},
		accounts.UserState{ID: "7", Name: "Émile"},
		accounts.UserState{ID: "2", Name: "ann"},
		accounts.UserState{ID: "6", Name: "Cat"},
		accounts.UserState{ID: "1", Name: "Bob"},
	)
	// Byte by byte, upper case sorts before lower case, and É after both.
	if got, want := listIDs(t, db), []accounts.UserID{"1", "3", "B", "a", "6", "2", "7"}; !slices.Equal(got, want) {
		t.Errorf("listed %v, want %v", got, want)
	}
}

func TestListUsersPagesReturnEachUserOnce(t *testing.T) {
	db := new(memory.DB)
	createUsers(t, db,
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
		page := listPage(t, db, after, 2)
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
			createUsers(t, db, added[i]...)
		}
		after = page.Next
	}
	// 11, 05 and 12 were added behind the cursor, 35 and 70 ahead of it.
	if want := []accounts.UserID{"10", "20", "30", "35", "40", "50", "60", "70"}; !slices.Equal(got, want) {
		t.Errorf("pages returned %v, want %v", got, want)
	}
}

func TestListUsersLastPage(t *testing.T) {
	db := new(memory.DB)
	createUsers(t, db,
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
			page := listPage(t, db, tt.after, tt.limit)
			if len(page.Users) != tt.wantUsers || page.Next != tt.wantNext {
				t.Errorf("got %+v, want %d users and next %q", page, tt.wantUsers, tt.wantNext)
			}
		})
	}
}

func TestListUsersRejectsUnknownCursor(t *testing.T) {
	db := new(memory.DB)
	createUsers(t, db, accounts.UserState{ID: "1", Name: "Ann"})
	if _, err := db.ListUsers(t.Context(), "2", 10); !errors.Is(err, accounts.ErrCursorUnknown) {
		t.Errorf("ListUsers() = %v, want %v", err, accounts.ErrCursorUnknown)
	}
}

func TestListUsersRejectsLimitBelowOne(t *testing.T) {
	for _, limit := range []int{0, -1} {
		if _, err := new(memory.DB).ListUsers(t.Context(), "", limit); err == nil {
			t.Errorf("ListUsers() accepted limit %d", limit)
		}
	}
}

func TestListUsersStopsWhenCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := new(memory.DB).ListUsers(ctx, "", 10); !errors.Is(err, context.Canceled) {
		t.Errorf("ListUsers() = %v, want %v", err, context.Canceled)
	}
}

// createUsers stores rows in one transaction, each with an email made from its ID.
func createUsers(t *testing.T, db *memory.DB, rows ...accounts.UserState) {
	t.Helper()
	err := db.InTx(t.Context(), func(ctx context.Context, tx *memory.Tx) error {
		for _, row := range rows {
			row.Email = accounts.Email(row.ID + "@example.com")
			if err := tx.CreateUser(ctx, accounts.RestoreUser(row)); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func listPage(t *testing.T, db *memory.DB, after accounts.UserID, limit int) accountsuc.UserPage {
	t.Helper()
	page, err := db.ListUsers(t.Context(), after, limit)
	if err != nil {
		t.Fatal(err)
	}
	return page
}

// listIDs returns the IDs of all users, which must fit on one page of 100.
func listIDs(t *testing.T, db *memory.DB) []accounts.UserID {
	t.Helper()
	page := listPage(t, db, "", 100)
	if page.Next != "" {
		t.Fatal("more than 100 users")
	}
	var ids []accounts.UserID
	for _, user := range page.Users {
		ids = append(ids, user.ID)
	}
	return ids
}
