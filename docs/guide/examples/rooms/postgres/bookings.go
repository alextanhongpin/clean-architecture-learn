// Package postgres keeps bookings in Postgres, which refuses overlapping ones.
package postgres

import (
	"context"
	"database/sql"
	_ "embed"
	"fmt"
	"time"

	"github.com/alextanhongpin/clean-architecture-learn/docs/guide/examples/rooms"
	"github.com/alextanhongpin/clean-architecture-learn/docs/guide/examples/rooms/usecase"
)

var _ usecase.Store = (*DB)(nil)

// Schema creates the table.
//
//go:embed schema.sql
var Schema string

// DB stores bookings in a database that has the Schema.
type DB struct{ pool *sql.DB }

// New returns a DB that uses pool.
func New(pool *sql.DB) *DB { return &DB{pool: pool} }

// CreateBooking inserts the booking. The database decides whether the room is
// free, and this method translates its answer.
func (db *DB) CreateBooking(ctx context.Context, booking *rooms.Booking) error {
	row := booking.State()
	result, err := db.pool.ExecContext(ctx, `
		INSERT INTO bookings (id, room, nights)
		VALUES ($1, $2, daterange($3, $4, '[)'))
		ON CONFLICT ON CONSTRAINT bookings_no_overlap DO NOTHING`,
		row.ID, row.Room, row.Arrive.Format(time.DateOnly), row.Leave.Format(time.DateOnly))
	if err != nil {
		return fmt.Errorf("postgres: create booking %q: %w", row.ID, err)
	}
	inserted, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("postgres: create booking %q: %w", row.ID, err)
	}
	if inserted == 0 {
		return rooms.ErrRoomTaken
	}
	return nil
}
