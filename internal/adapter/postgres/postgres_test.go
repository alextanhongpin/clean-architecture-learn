package postgres_test

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/alextanhongpin/clean-architecture-learn/internal/adapter/postgres"
	"github.com/alextanhongpin/clean-architecture-learn/internal/adapter/postgres/pgtest"
	"github.com/alextanhongpin/clean-architecture-learn/internal/adapter/storagetest"
	"github.com/alextanhongpin/clean-architecture-learn/internal/domain"
	"github.com/alextanhongpin/clean-architecture-learn/internal/domain/accounts"
	"github.com/alextanhongpin/clean-architecture-learn/internal/domain/notifications"
	accountsuc "github.com/alextanhongpin/clean-architecture-learn/internal/usecase/accounts"
)

func TestStorage(t *testing.T) {
	storagetest.Run(t, func(t *testing.T) storagetest.Storage {
		db, _ := open(t)
		return storagetest.Storage{InTx: unitOfWork(db), Users: db, Notifications: db, Relay: db.Relay}
	})
}

// C2: the callback runs again after a conflict, and only its last run counts.
func TestInTxRunsAgainOnVersionConflict(t *testing.T) {
	tests := map[string]bool{
		"loaded once": false,
		// The second load sees the new version. The first copy is still stale.
		"loaded again after the change": true,
	}
	for name, loadAgain := range tests {
		t.Run(name, func(t *testing.T) {
			db, raw := open(t)
			createAnn(t, db)

			runs := 0
			err := db.InTx(t.Context(), func(ctx context.Context, tx *postgres.Tx) error {
				runs++
				user, err := tx.UserByID(ctx, "1")
				if err != nil {
					return err
				}
				if runs == 1 {
					rename(t, db, "Anna")
				}
				if loadAgain {
					if _, err := tx.UserByID(ctx, "1"); err != nil {
						return err
					}
				}
				if err := user.ConfirmEmail(time.Now()); err != nil {
					return err
				}
				// Write the event first, so that the first run has one to undo.
				if err := tx.AppendEvents(ctx, user.TakeEvents()...); err != nil {
					return err
				}
				return tx.UpdateUser(ctx, user)
			})
			if err != nil {
				t.Fatal(err)
			}
			if runs != 2 {
				t.Errorf("the callback ran %d times, want 2", runs)
			}
			// Both changes are kept. The version counts them: create, rename, confirm.
			if name, confirmed, version := readAnn(t, raw); name != "Anna" || !confirmed || version != 3 {
				t.Errorf("stored name %q, confirmed %t, version %d, want Anna, true, 3", name, confirmed, version)
			}
			if n := count(t, raw, `SELECT count(*) FROM outbox`); n != 1 {
				t.Errorf("%d events are stored, want 1", n)
			}
		})
	}
}

func TestInTxGivesUp(t *testing.T) {
	db, raw := open(t)
	createAnn(t, db)

	runs := 0
	start := time.Now()
	err := db.InTx(t.Context(), func(ctx context.Context, tx *postgres.Tx) error {
		runs++
		user, err := tx.UserByID(ctx, "1")
		if err != nil {
			return err
		}
		rename(t, db, fmt.Sprintf("Ann %d", runs))
		if err := user.ConfirmEmail(time.Now()); err != nil {
			return err
		}
		if err := tx.AppendEvents(ctx, user.TakeEvents()...); err != nil {
			return err
		}
		return tx.UpdateUser(ctx, user)
	})
	if err == nil {
		t.Error("InTx() = nil, want an error")
	}
	for _, kind := range []error{domain.ErrInvalid, domain.ErrNotFound, domain.ErrConflict, domain.ErrExpired} {
		if errors.Is(err, kind) {
			t.Errorf("InTx() = %v, want an error without a domain kind, so that the API answers 500", err)
		}
	}
	if runs != 5 {
		t.Errorf("the callback ran %d times, want 5", runs)
	}
	if waited := time.Since(start); waited < 4*10*time.Millisecond {
		t.Errorf("five runs took %s, want a delay of at least 10ms between them", waited)
	}
	if name, confirmed, _ := readAnn(t, raw); name != "Ann 5" || confirmed {
		t.Errorf("stored name %q, confirmed %t, want Ann 5 and false", name, confirmed)
	}
	if n := count(t, raw, `SELECT count(*) FROM outbox`); n != 0 {
		t.Errorf("%d events are stored, want none", n)
	}
}

// C3: the unique constraint decides, whichever request comes first.
func TestConcurrentRegisterSameEmail(t *testing.T) {
	db, raw := open(t)
	account := accountsuc.NewAccount(unitOfWork(db), db)

	errs := together(20, func() error {
		_, err := account.Register(t.Context(), "Ann", "ann@example.com")
		return err
	})
	succeeded, taken := 0, 0
	for _, err := range errs {
		switch {
		case err == nil:
			succeeded++
		case errors.Is(err, accounts.ErrEmailTaken):
			taken++
		default:
			t.Error(err)
		}
	}
	if succeeded != 1 || taken != 19 {
		t.Errorf("%d succeeded and %d were told that the email is taken, want 1 and 19", succeeded, taken)
	}
	if users, events := count(t, raw, `SELECT count(*) FROM users`), count(t, raw, `SELECT count(*) FROM outbox`); users != 1 || events != 1 {
		t.Errorf("%d users and %d events are stored, want 1 and 1", users, events)
	}
}

// C4: the version check prevents a lost update, here a second confirmation.
func TestConcurrentConfirmSameToken(t *testing.T) {
	db, raw := open(t)
	account := accountsuc.NewAccount(unitOfWork(db), db)

	for i := range 20 {
		id, err := account.Register(t.Context(), "Ann", accounts.Email(fmt.Sprintf("ann%d@example.com", i)))
		if err != nil {
			t.Fatal(err)
		}
		issued, err := account.IssueToken(t.Context(), id)
		if err != nil {
			t.Fatal(err)
		}
		errs := together(2, func() error { return account.ConfirmEmail(t.Context(), issued.Token) })
		if errs[0] != nil {
			errs[0], errs[1] = errs[1], errs[0]
		}
		if errs[0] != nil || !errors.Is(errs[1], accounts.ErrUserNotFound) {
			t.Errorf("user %d: got %v and %v, want nil and %v", i, errs[0], errs[1], accounts.ErrUserNotFound)
		}
		if n := count(t, raw, `SELECT count(*) FROM outbox WHERE type = 'email_confirmed' AND payload->>'user_id' = $1`, id); n != 1 {
			t.Errorf("user %d: %d EmailConfirmed events are stored, want 1", i, n)
		}
	}
}

// C7: pages neither skip nor repeat a user while others register.
func TestPagesAreComplete(t *testing.T) {
	const users, limit = 10_000, 100
	db, raw := open(t)
	// Every name is shared by ten users, so that pages end between equal names.
	if _, err := raw.ExecContext(t.Context(), `
		INSERT INTO users (id, name, email)
		SELECT 'start' || n, 'user ' || n % 1000, n || '@start.example' FROM generate_series(1, $1) n`, users); err != nil {
		t.Fatal(err)
	}

	// Register users with names all over the list until the last page is read.
	account := accountsuc.NewAccount(unitOfWork(db), db)
	stop := make(chan struct{})
	registered := make(chan int, 1)
	go func() {
		n := 0
		defer func() { registered <- n }()
		for {
			select {
			case <-stop:
				return
			default:
			}
			name := fmt.Sprintf("user %d", n*7%1000)
			if _, err := account.Register(t.Context(), name, accounts.Email(fmt.Sprintf("%d@new.example", n))); err != nil {
				t.Error(err)
				return
			}
			n++
		}
	}()

	seen := make(map[accounts.UserID]int)
	var after accounts.UserID
	for pages := 1; ; pages++ {
		page, err := db.ListUsers(t.Context(), after, limit)
		if err != nil {
			t.Error(err)
			break
		}
		if len(page.Users) > limit {
			t.Errorf("a page holds %d users, want at most %d", len(page.Users), limit)
		}
		for _, user := range page.Users {
			seen[user.ID]++
		}
		if page.Next == "" {
			break
		}
		if pages == 10*users/limit {
			t.Error("no last page")
			break
		}
		after = page.Next
	}
	close(stop)
	if n := <-registered; n == 0 {
		t.Error("nobody registered while the pages were read, so the test shows nothing")
	}

	missing := 0
	for n := 1; n <= users; n++ {
		if seen[accounts.UserID(fmt.Sprintf("start%d", n))] == 0 {
			missing++
		}
	}
	repeated := 0
	for _, times := range seen {
		if times > 1 {
			repeated++
		}
	}
	if missing > 0 || repeated > 0 {
		t.Errorf("%d users are missing and %d appear more than once", missing, repeated)
	}
}

func TestRelaySkipsWhileLocked(t *testing.T) {
	db, raw, url := openURL(t)
	appendEvent(t, db)
	delivered := 0
	handle := func(context.Context, notifications.EventID, accounts.Event) error {
		delivered++
		return nil
	}

	release := pgtest.HoldRelayLock(t, url)
	if err := db.Relay(t.Context(), handle); err != nil {
		t.Errorf("Relay() = %v, want nil while another relay works", err)
	}
	if delivered != 0 || count(t, raw, `SELECT count(*) FROM outbox`) != 1 {
		t.Errorf("%d events were delivered while the lock was held, want none", delivered)
	}

	release()
	if err := db.Relay(t.Context(), handle); err != nil {
		t.Fatal(err)
	}
	if delivered != 1 {
		t.Errorf("%d events were delivered after the lock was released, want 1", delivered)
	}
}

// The lock belongs to a connection that goes back to the pool, so a relay that
// forgot to release it would stop every other process.
func TestRelayReleasesLock(t *testing.T) {
	boom := errors.New("boom")
	tests := map[string]struct {
		handle func(cancel func()) error
		want   error // Nil when Relay must succeed.
	}{
		"after success":     {func(func()) error { return nil }, nil},
		"after a failure":   {func(func()) error { return boom }, boom},
		"after a shut down": {func(cancel func()) error { cancel(); return context.Canceled }, context.Canceled},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			db, _, url := openURL(t)
			appendEvent(t, db)
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			err := db.Relay(ctx, func(context.Context, notifications.EventID, accounts.Event) error { return tt.handle(cancel) })
			if !errors.Is(err, tt.want) {
				t.Errorf("Relay() = %v, want %v", err, tt.want)
			}
			pgtest.HoldRelayLock(t, url) // Fails if the lock is still held.
		})
	}
}

// The driver has its own errors for a statement that was stopped. The server must
// be able to tell them apart from a failure when it shuts down.
func TestRelayReportsEndOfContext(t *testing.T) {
	boom := errors.New("boom")
	tests := map[string]struct {
		table     string // The relay waits for this table when its context ends.
		handleErr error  // What handle returns after the context has ended, if not nil.
		want      error
		wantNot   error
	}{
		"while the relay reads":    {table: "outbox", want: context.Canceled},
		"while the handler writes": {table: "notifications", want: context.Canceled},
		"but the handler failed":   {table: "notifications", handleErr: boom, want: boom, wantNot: context.Canceled},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			db, raw := open(t)
			appendEvent(t, db)
			lock, err := raw.BeginTx(t.Context(), nil)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = lock.Rollback() }()
			if _, err := lock.ExecContext(t.Context(), `LOCK TABLE `+tt.table); err != nil {
				t.Fatal(err)
			}

			ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
			defer cancel()
			done := make(chan error, 1)
			go func() {
				done <- db.Relay(ctx, func(ctx context.Context, id notifications.EventID, _ accounts.Event) error {
					err := db.SaveNotification(ctx, notifications.Notification{EventID: id, Result: notifications.Sent, RecordedAt: time.Now()})
					if tt.handleErr != nil {
						return tt.handleErr
					}
					return err
				})
			}()
			waiting := `SELECT count(*) FROM pg_locks WHERE NOT granted AND relation = '` + tt.table + `'::regclass`
			for count(t, raw, waiting) == 0 {
				if ctx.Err() != nil {
					t.Fatal("the relay never waited for the table")
				}
				time.Sleep(time.Millisecond)
			}
			cancel()

			err = <-done
			if !errors.Is(err, tt.want) || (tt.wantNot != nil && errors.Is(err, tt.wantNot)) {
				t.Errorf("Relay() = %v, want %v", err, tt.want)
			}
		})
	}
}

// A database may hold events from an earlier version of the server, so what is
// written and what is read must not change.
func TestStoredFormOfEvents(t *testing.T) {
	db, raw := open(t)
	stored := []struct {
		eventType string
		event     accounts.Event
	}{
		{"user_registered", accounts.UserRegistered{UserID: "1"}},
		{"confirmation_requested", accounts.ConfirmationRequested{UserID: "1"}},
		{"email_confirmed", accounts.EmailConfirmed{UserID: "1"}},
	}
	var want []accounts.Event
	for _, s := range stored {
		if _, err := raw.ExecContext(t.Context(), `INSERT INTO outbox (type, payload) VALUES ($1, '{"user_id": "1"}')`, s.eventType); err != nil {
			t.Fatal(err)
		}
		want = append(want, s.event)
	}
	var got []accounts.Event
	err := db.Relay(t.Context(), func(_ context.Context, _ notifications.EventID, event accounts.Event) error {
		got = append(got, event)
		return nil
	})
	if err != nil || !slices.Equal(got, want) {
		t.Errorf("read %+v, %v, want %+v", got, err, want)
	}

	err = db.InTx(t.Context(), func(ctx context.Context, tx *postgres.Tx) error { return tx.AppendEvents(ctx, want...) })
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range stored {
		if n := count(t, raw, `SELECT count(*) FROM outbox WHERE type = $1 AND payload = '{"user_id": "1"}'`, s.eventType); n != 1 {
			t.Errorf("%T is stored %d times as %s, want 1", s.event, n, s.eventType)
		}
	}
}

func TestRelayStopsAtUnknownEvent(t *testing.T) {
	db, raw := open(t)
	var id int64
	if err := raw.QueryRowContext(t.Context(), `INSERT INTO outbox (type, payload) VALUES ('user_renamed', '{}') RETURNING id`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	appendEvent(t, db)

	for range 2 { // It stays first, so the next run stops there too.
		err := db.Relay(t.Context(), func(_ context.Context, id notifications.EventID, event accounts.Event) error {
			t.Errorf("delivered event %d: %+v", id, event)
			return nil
		})
		if err == nil || !strings.Contains(err.Error(), fmt.Sprintf("event %d", id)) || !strings.Contains(err.Error(), "user_renamed") {
			t.Errorf("Relay() = %v, want an error that names event %d and its type", err, id)
		}
	}
	if n := count(t, raw, `SELECT count(*) FROM outbox`); n != 2 {
		t.Errorf("%d events are stored, want 2", n)
	}
}

func TestOpenAtTheSameTime(t *testing.T) {
	url := pgtest.Schema(t)
	for _, err := range together(10, func() error {
		db, err := postgres.Open(t.Context(), url)
		if err != nil {
			return err
		}
		return db.Close()
	}) {
		if err != nil {
			t.Error(err)
		}
	}
}

// This test needs no database.
func TestOpenFails(t *testing.T) {
	for name, url := range map[string]string{
		"unreachable": "postgres://ann:hunter2@127.0.0.1:1/example?sslmode=disable",
		"malformed":   "postgres://ann:hunter2@local host/example",
		// The driver would repeat a part of these URLs in its error.
		"slash in the password": "postgres://ann:hunter2/x@localhost/example",
		"no scheme":             "ann:hunter2@localhost/example",
	} {
		t.Run(name, func(t *testing.T) {
			db, err := postgres.Open(t.Context(), url)
			if err == nil {
				_ = db.Close()
				t.Fatal("Open() = nil, want an error")
			}
			if strings.Contains(err.Error(), "hunter2") {
				t.Errorf("the error contains the password: %v", err)
			}
		})
	}
}

// This test needs no database.
func TestOpenGivesUpOnSilentDatabase(t *testing.T) {
	// Connections succeed, but nothing ever answers.
	silent, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = silent.Close() }()

	done := make(chan error, 1)
	go func() {
		db, err := postgres.Open(t.Context(), "postgres://ann@"+silent.Addr().String()+"/example?sslmode=disable")
		if err == nil {
			_ = db.Close()
		}
		done <- err
	}()
	select {
	case err := <-done:
		if err == nil {
			t.Error("Open() = nil, want an error")
		}
	case <-time.After(8 * time.Second):
		t.Error("Open() still waits after 8 seconds")
	}
}

// open returns a database in its own schema, and a second connection to it for
// SQL that the adapter does not offer.
func open(t *testing.T) (*postgres.DB, *sql.DB) {
	t.Helper()
	db, raw, _ := openURL(t)
	return db, raw
}

func openURL(t *testing.T) (*postgres.DB, *sql.DB, string) {
	t.Helper()
	url := pgtest.Schema(t)
	db, err := postgres.Open(t.Context(), url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db, pgtest.Connect(t, url), url
}

func unitOfWork(db *postgres.DB) accountsuc.UnitOfWork {
	return func(ctx context.Context, fn func(context.Context, accountsuc.AccountStore) error) error {
		return db.InTx(ctx, func(ctx context.Context, tx *postgres.Tx) error { return fn(ctx, tx) })
	}
}

// together starts n calls of fn at the same time and returns their errors.
func together(n int, fn func() error) []error {
	errs := make([]error, n)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			errs[i] = fn()
		}()
	}
	close(start)
	wg.Wait()
	return errs
}

// createAnn stores a user with ID 1 and a token, and no event.
func createAnn(t *testing.T, db *postgres.DB) {
	t.Helper()
	err := db.InTx(t.Context(), func(ctx context.Context, tx *postgres.Tx) error {
		return tx.CreateUser(ctx, accounts.RestoreUser(accounts.UserState{
			ID: "1", Name: "Ann", Email: "ann@example.com", TokenHash: accounts.HashToken("secret"), TokenIssuedAt: time.Now(),
		}))
	})
	if err != nil {
		t.Fatal(err)
	}
}

// rename changes Ann in a transaction of its own. No use case does this, but the
// result is easy to tell apart from a confirmation.
func rename(t *testing.T, db *postgres.DB, name string) {
	t.Helper()
	err := db.InTx(t.Context(), func(ctx context.Context, tx *postgres.Tx) error {
		user, err := tx.UserByID(ctx, "1")
		if err != nil {
			return err
		}
		state := user.State()
		state.Name = name
		return tx.UpdateUser(ctx, accounts.RestoreUser(state))
	})
	if err != nil {
		t.Fatal(err)
	}
}

func readAnn(t *testing.T, raw *sql.DB) (name string, confirmed bool, version int) {
	t.Helper()
	err := raw.QueryRowContext(t.Context(), `SELECT name, confirmed_at IS NOT NULL, version FROM users WHERE id = '1'`).Scan(&name, &confirmed, &version)
	if err != nil {
		t.Fatal(err)
	}
	return name, confirmed, version
}

func appendEvent(t *testing.T, db *postgres.DB) {
	t.Helper()
	err := db.InTx(t.Context(), func(ctx context.Context, tx *postgres.Tx) error {
		return tx.AppendEvents(ctx, accounts.EmailConfirmed{UserID: "1"})
	})
	if err != nil {
		t.Fatal(err)
	}
}

func count(t *testing.T, raw *sql.DB, query string, args ...any) (n int) {
	t.Helper()
	if err := raw.QueryRowContext(t.Context(), query, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}
