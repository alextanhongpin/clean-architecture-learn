package memory_test

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/alextanhongpin/clean-architecture-learn/internal/adapter/memory"
	"github.com/alextanhongpin/clean-architecture-learn/internal/adapter/storagetest"
	"github.com/alextanhongpin/clean-architecture-learn/internal/domain/accounts"
	"github.com/alextanhongpin/clean-architecture-learn/internal/domain/notifications"
	accountsuc "github.com/alextanhongpin/clean-architecture-learn/internal/usecase/accounts"
)

func TestStorage(t *testing.T) {
	storagetest.Run(t, func(*testing.T) storagetest.Storage {
		db := new(memory.DB)
		return storagetest.Storage{
			InTx: func(ctx context.Context, fn func(context.Context, accountsuc.AccountStore) error) error {
				return db.InTx(ctx, func(ctx context.Context, tx *memory.Tx) error { return fn(ctx, tx) })
			},
			Users:         db,
			Notifications: db,
			Relay:         db.Relay,
		}
	})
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

func TestListUsersStopsWhenCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := new(memory.DB).ListUsers(ctx, "", 10); !errors.Is(err, context.Canceled) {
		t.Errorf("ListUsers() = %v, want %v", err, context.Canceled)
	}
}
