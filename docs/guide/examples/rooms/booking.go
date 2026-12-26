// Package rooms holds the rules for booking a room that need no database. That
// two bookings must not overlap is a rule too, but only the database can decide
// it: see the postgres package.
package rooms

import (
	"fmt"
	"time"

	"github.com/alextanhongpin/clean-architecture-learn/internal/domain"
)

var (
	ErrStayTooShort = fmt.Errorf("%w: a stay needs at least one night", domain.ErrInvalid)
	ErrRoomTaken    = fmt.Errorf("%w: room is taken on one of these nights", domain.ErrConflict)
)

// Room is the number on the door.
type Room int32

// Booking reserves a room from the day of arrival up to, but not including, the
// day of departure. So one guest can leave on the day that the next arrives.
type Booking struct {
	state BookingState
}

// BookingState is the stored form of a Booking. Arrive and Leave are dates, kept
// as midnight in UTC.
type BookingState struct {
	ID            string
	Room          Room
	Arrive, Leave time.Time
}

// NewBooking uses only the dates of arrive and leave.
func NewBooking(id string, room Room, arrive, leave time.Time) (*Booking, error) {
	arrive, leave = date(arrive), date(leave)
	if !leave.After(arrive) {
		return nil, ErrStayTooShort
	}
	return &Booking{BookingState{ID: id, Room: room, Arrive: arrive, Leave: leave}}, nil
}

// State returns a copy of the state for storage.
func (b *Booking) State() BookingState { return b.state }

func date(t time.Time) time.Time {
	year, month, day := t.Date()
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}
