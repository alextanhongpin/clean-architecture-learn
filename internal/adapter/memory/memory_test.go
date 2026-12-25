package memory_test

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/alextanhongpin/clean-architecture-learn/internal/adapter/memory"
	"github.com/alextanhongpin/clean-architecture-learn/internal/domain"
)

func TestInTxRollsBack(t *testing.T) {
	db := new(memory.DB)
	boom := errors.New("boom")
	err := db.InTx(t.Context(), func(ctx context.Context, tx *memory.Tx) error {
		user := domain.RestoreUser(domain.UserState{ID: "1", Email: "ann@example.com"})
		if err := tx.CreateUser(ctx, user); err != nil {
			t.Fatal(err)
		}
		return boom
	})
	if !errors.Is(err, boom) {
		t.Fatalf("InTx() = %v, want %v", err, boom)
	}
	for user := range db.ListUsers(t.Context()) {
		t.Errorf("rolled back user is visible: %+v", user)
	}
}

func TestRelayRetriesFailedEvent(t *testing.T) {
	db := new(memory.DB)
	err := db.InTx(t.Context(), func(ctx context.Context, tx *memory.Tx) error {
		return tx.AppendEvents(ctx, domain.EmailConfirmed{UserID: "1"}, domain.EmailConfirmed{UserID: "2"})
	})
	if err != nil {
		t.Fatal(err)
	}

	boom := errors.New("boom")
	var got []domain.UserID
	fail := true
	handle := func(_ context.Context, e domain.Event) error {
		id := e.(domain.EmailConfirmed).UserID
		if id == "2" && fail {
			fail = false
			return boom
		}
		got = append(got, id)
		return nil
	}
	if err := db.Relay(t.Context(), handle); !errors.Is(err, boom) {
		t.Fatalf("Relay() = %v, want %v", err, boom)
	}
	if err := db.Relay(t.Context(), handle); err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0] != "1" || got[1] != "2" {
		t.Errorf("delivered %v, want [1 2]", got)
	}
}

func TestCreateUserKeepsExistingID(t *testing.T) {
	db := new(memory.DB)
	create := func(name string, email domain.Email) error {
		return db.InTx(t.Context(), func(ctx context.Context, tx *memory.Tx) error {
			return tx.CreateUser(ctx, domain.RestoreUser(domain.UserState{ID: "1", Name: name, Email: email}))
		})
	}
	if err := create("Ann", "ann@example.com"); err != nil {
		t.Fatal(err)
	}
	if err := create("Bob", "bob@example.com"); err == nil {
		t.Error("CreateUser() accepted an ID that is already stored")
	}
	for user := range db.ListUsers(t.Context()) {
		if user.Name != "Ann" {
			t.Errorf("stored user was overwritten by %q", user.Name)
		}
	}
}

func TestCreateUserRejectsDuplicateEmail(t *testing.T) {
	db := new(memory.DB)
	err := db.InTx(t.Context(), func(ctx context.Context, tx *memory.Tx) error {
		ann := domain.RestoreUser(domain.UserState{ID: "1", Name: "Ann", Email: "ann@example.com"})
		if err := tx.CreateUser(ctx, ann); err != nil {
			return err
		}
		bob := domain.RestoreUser(domain.UserState{ID: "2", Name: "Bob", Email: "ann@example.com"})
		if err := tx.CreateUser(ctx, bob); !errors.Is(err, domain.ErrEmailTaken) {
			t.Errorf("CreateUser() = %v, want %v", err, domain.ErrEmailTaken)
		}
		return nil // Commit, so that a rollback cannot hide a bad write.
	})
	if err != nil {
		t.Fatal(err)
	}
	if got, want := listIDs(t, db), []domain.UserID{"1"}; !slices.Equal(got, want) {
		t.Errorf("stored users %v, want %v", got, want)
	}
}

func TestUpdateUserRejectsUnknownUser(t *testing.T) {
	db := new(memory.DB)
	err := db.InTx(t.Context(), func(ctx context.Context, tx *memory.Tx) error {
		return tx.UpdateUser(ctx, domain.RestoreUser(domain.UserState{ID: "1"}))
	})
	if !errors.Is(err, domain.ErrUserNotFound) {
		t.Errorf("UpdateUser() = %v, want %v", err, domain.ErrUserNotFound)
	}
}

func TestListUsersOrdersByNameThenID(t *testing.T) {
	db := new(memory.DB)
	err := db.InTx(t.Context(), func(ctx context.Context, tx *memory.Tx) error {
		for _, row := range []domain.UserState{
			{ID: "3", Name: "Bob"},
			{ID: "5", Name: "Bob"},
			{ID: "1", Name: "Bob"},
			{ID: "6", Name: "Ann"},
			{ID: "4", Name: "Bob"},
			{ID: "2", Name: "Bob"},
		} {
			row.Email = domain.Email(row.ID + "@example.com")
			if err := tx.CreateUser(ctx, domain.RestoreUser(row)); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if got, want := listIDs(t, db), []domain.UserID{"6", "1", "2", "3", "4", "5"}; !slices.Equal(got, want) {
		t.Errorf("listed %v, want %v", got, want)
	}
}

func listIDs(t *testing.T, db *memory.DB) []domain.UserID {
	t.Helper()
	var ids []domain.UserID
	for user, err := range db.ListUsers(t.Context()) {
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, user.ID)
	}
	return ids
}
