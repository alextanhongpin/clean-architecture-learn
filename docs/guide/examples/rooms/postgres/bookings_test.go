package postgres_test

import (
	"database/sql"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/alextanhongpin/clean-architecture-learn/docs/guide/examples/rooms"
	"github.com/alextanhongpin/clean-architecture-learn/docs/guide/examples/rooms/postgres"
	"github.com/alextanhongpin/clean-architecture-learn/docs/guide/examples/rooms/usecase"
	"github.com/alextanhongpin/clean-architecture-learn/internal/adapter/postgres/pgtest"
)

func TestBookingsMustNotOverlap(t *testing.T) {
	desk := usecase.NewDesk(postgres.New(open(t)))
	if _, err := desk.Book(t.Context(), 7, march(10), march(13)); err != nil {
		t.Fatal(err)
	}
	tests := map[string]struct {
		room          rooms.Room
		arrive, leave int
		want          error
	}{
		"same nights":           {7, 10, 13, rooms.ErrRoomTaken},
		"one shared night":      {7, 12, 15, rooms.ErrRoomTaken},
		"around it":             {7, 9, 14, rooms.ErrRoomTaken},
		"arrives as one leaves": {7, 13, 14, nil},
		"leaves as one arrives": {7, 8, 10, nil},
		"another room":          {8, 10, 13, nil},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			if _, err := desk.Book(t.Context(), tt.room, march(tt.arrive), march(tt.leave)); !errors.Is(err, tt.want) {
				t.Errorf("Book() = %v, want %v", err, tt.want)
			}
		})
	}
}

// Twenty guests want one room for the same nights, twenty times over.
func TestConcurrentBookings(t *testing.T) {
	desk := usecase.NewDesk(postgres.New(open(t)))
	for room := range rooms.Room(20) {
		errs := make([]error, 20)
		start := make(chan struct{})
		var wg sync.WaitGroup
		for i := range errs {
			wg.Go(func() {
				<-start
				_, errs[i] = desk.Book(t.Context(), room, march(10), march(13))
			})
		}
		close(start)
		wg.Wait()

		booked := 0
		for _, err := range errs {
			if err == nil {
				booked++
			} else if !errors.Is(err, rooms.ErrRoomTaken) {
				t.Errorf("room %d: %v", room, err)
			}
		}
		if booked != 1 {
			t.Errorf("room %d was booked %d times, want 1", room, booked)
		}
		if t.Failed() {
			return // The other rooms would fail in the same way.
		}
	}
}

// Without the constraint, two transactions can both find the room free. This is
// plain SQL, because the adapter never does it.
func TestCheckingFirstBooksTwice(t *testing.T) {
	db := open(t)
	if _, err := db.ExecContext(t.Context(), `ALTER TABLE bookings DROP CONSTRAINT bookings_no_overlap`); err != nil {
		t.Fatal(err)
	}
	const overlaps = `SELECT count(*) FROM bookings WHERE room = 7 AND nights && '[2026-03-10,2026-03-13)'`
	begin := func() *sql.Tx {
		tx, err := db.BeginTx(t.Context(), nil)
		if err != nil {
			t.Fatal(err)
		}
		return tx
	}
	ann, bob := begin(), begin()
	for _, tx := range []*sql.Tx{ann, bob} { // Both check before either inserts.
		var n int
		if err := tx.QueryRowContext(t.Context(), overlaps).Scan(&n); err != nil || n != 0 {
			t.Fatalf("found %d bookings, %v, want a free room", n, err)
		}
	}
	for id, tx := range map[string]*sql.Tx{"ann": ann, "bob": bob} {
		if _, err := tx.ExecContext(t.Context(), `INSERT INTO bookings VALUES ($1, 7, '[2026-03-10,2026-03-13)')`, id); err != nil {
			t.Fatal(err)
		}
		if err := tx.Commit(); err != nil {
			t.Fatal(err)
		}
	}
	var n int
	if err := db.QueryRowContext(t.Context(), overlaps).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 2 {
		t.Errorf("room 7 has %d bookings, want the 2 that this test shows", n)
	}
}

func march(day int) time.Time { return time.Date(2026, 3, day, 0, 0, 0, 0, time.UTC) }

func open(t *testing.T) *sql.DB {
	t.Helper()
	db := pgtest.Connect(t, pgtest.Schema(t))
	if _, err := db.ExecContext(t.Context(), postgres.Schema); err != nil {
		t.Fatal(err)
	}
	return db
}
