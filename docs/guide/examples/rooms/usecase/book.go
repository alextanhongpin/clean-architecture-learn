// Package usecase books rooms.
package usecase

import (
	"context"
	"crypto/rand"
	"time"

	"github.com/alextanhongpin/clean-architecture-learn/docs/guide/examples/rooms"
)

// Store keeps bookings.
type Store interface {
	// CreateBooking returns rooms.ErrRoomTaken when the room has another booking
	// for one of the nights, also when both are made at the same time.
	CreateBooking(context.Context, *rooms.Booking) error
}

// Desk groups the use cases of the front desk.
type Desk struct{ store Store }

// NewDesk returns a Desk that keeps its bookings in store.
func NewDesk(store Store) *Desk { return &Desk{store: store} }

// Book reserves a room and returns the ID of the booking. It does not look for
// other bookings first: the answer could be out of date a moment later.
func (d *Desk) Book(ctx context.Context, room rooms.Room, arrive, leave time.Time) (string, error) {
	id := rand.Text()
	booking, err := rooms.NewBooking(id, room, arrive, leave)
	if err != nil {
		return "", err
	}
	if err := d.store.CreateBooking(ctx, booking); err != nil {
		return "", err
	}
	return id, nil
}
