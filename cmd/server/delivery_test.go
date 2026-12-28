package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/alextanhongpin/clean-architecture-learn/internal/adapter/mail"
	"github.com/alextanhongpin/clean-architecture-learn/internal/adapter/memory"
	"github.com/alextanhongpin/clean-architecture-learn/internal/adapter/postgres/pgtest"
	"github.com/alextanhongpin/clean-architecture-learn/internal/controller"
	"github.com/alextanhongpin/clean-architecture-learn/internal/domain/accounts"
	"github.com/alextanhongpin/clean-architecture-learn/internal/domain/notifications"
	accountsuc "github.com/alextanhongpin/clean-architecture-learn/internal/usecase/accounts"
	notificationsuc "github.com/alextanhongpin/clean-architecture-learn/internal/usecase/notifications"
)

// app is what run builds, without HTTP and the timer.
type app struct {
	*accountsuc.Account
	store   storage
	raw     *sql.DB                 // The database, or nil in memory.
	dump    func(*testing.T) string // All stored data.
	deliver handler
	logger  *slog.Logger
	logs    buffer
	mail    strings.Builder
}

// buffer is a strings.Builder that the relay may write while a test reads.
type buffer struct {
	mu   sync.Mutex
	text strings.Builder
}

func (b *buffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.text.Write(p)
}

func (b *buffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.text.String()
}

// newApp connects the features in memory. A nil mailer prints to app.mail, as run
// does.
func newApp(mailer notificationsuc.Mailer) *app {
	db := new(memory.DB)
	// fmt cannot call methods on unexported fields, so a stored Token would show
	// its raw value here instead of redacting itself.
	return newAppOn(memoryStorage(db), func(*testing.T) string { return fmt.Sprintf("%+v", db) }, mailer)
}

// newPostgresApp does the same on Postgres.
func newPostgresApp(t *testing.T, mailer notificationsuc.Mailer) *app {
	url := pgtest.Schema(t)
	store, err := openStorage(t.Context(), url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.close() })
	raw := pgtest.Connect(t, url)
	a := newAppOn(store, func(t *testing.T) string { return dumpTables(t, raw) }, mailer)
	a.raw = raw
	return a
}

func newAppOn(store storage, dump func(*testing.T) string, mailer notificationsuc.Mailer) *app {
	a := &app{store: store, dump: dump}
	if mailer == nil {
		mailer = mail.New(&a.mail)
	}
	a.logger = slog.New(slog.NewJSONHandler(&a.logs, nil))
	a.Account, a.deliver = connect(a.store, mailer, a.logger)
	return a
}

func (a *app) register(t *testing.T, email accounts.Email) accounts.UserID {
	t.Helper()
	id, err := a.Register(t.Context(), "Ann", email)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

// onlyMail returns the token of the only mail, which must be for ann@example.com.
func (a *app) onlyMail(t *testing.T) accounts.Token {
	t.Helper()
	var token string
	if _, err := fmt.Sscanf(a.mail.String(), "to ann@example.com: your confirmation token is %s\n", &token); err != nil || strings.Count(a.mail.String(), "\n") != 1 {
		t.Fatalf("mail is %q, want one confirmation: %v", a.mail.String(), err)
	}
	return accounts.Token(token)
}

func TestTokenWorksAfterRedelivery(t *testing.T) {
	a := newApp(nil)
	a.register(t, "ann@example.com")
	err := a.store.relay(t.Context(), func(ctx context.Context, id notifications.EventID, event accounts.Event) error {
		return errors.Join(a.deliver(ctx, id, event), a.deliver(ctx, id, event))
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := a.ConfirmEmail(t.Context(), a.onlyMail(t)); err != nil {
		t.Errorf("the token in the mail does not work: %v", err)
	}
}

func TestNewMailAfterTokenExpired(t *testing.T) {
	t.Run("memory", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) { // Its clock jumps ahead, so nothing waits.
			testNewMail(t, newApp(nil), func() { time.Sleep(accounts.ConfirmWithin + time.Second) })
		})
	})
	t.Run("postgres", func(t *testing.T) {
		a := newPostgresApp(t, nil)
		testNewMail(t, a, func() {
			if _, err := a.raw.ExecContext(t.Context(), `UPDATE users SET token_issued_at = token_issued_at - interval '6 minutes'`); err != nil {
				t.Fatal(err)
			}
		})
	})
}

func testNewMail(t *testing.T, a *app, expireToken func()) {
	// ask checks that a stranger gets the same answer each time. Its limits start
	// from zero, because with Postgres the clock of the test is real.
	ask := func(email string) {
		t.Helper()
		api := controller.New(a.Account, a.store.ping, a.logger)
		w := httptest.NewRecorder()
		api.ServeHTTP(w, httptest.NewRequestWithContext(t.Context(), "POST", "/confirmation-mails", strings.NewReader(`{"email":"`+email+`"}`)))
		const want = `{"message":"if this address needs a new confirmation mail, it is on its way"}` + "\n"
		if w.Code != http.StatusAccepted || w.Body.String() != want {
			t.Errorf("asking for %s = %d %s, want 202 %s", email, w.Code, w.Body, want)
		}
	}
	// deliver delivers every event twice, which must not matter.
	deliver := func() {
		t.Helper()
		a.mail.Reset()
		err := a.store.relay(t.Context(), func(ctx context.Context, id notifications.EventID, event accounts.Event) error {
			return errors.Join(a.deliver(ctx, id, event), a.deliver(ctx, id, event))
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	noMail := func(who string) {
		t.Helper()
		if deliver(); a.mail.Len() != 0 {
			t.Errorf("%s got %q, want no mail", who, a.mail.String())
		}
	}
	confirm := func(which string, token accounts.Token, want error) {
		t.Helper()
		if err := a.ConfirmEmail(t.Context(), token); !errors.Is(err, want) {
			t.Errorf("ConfirmEmail(%s token) = %v, want %v", which, err, want)
		}
	}

	a.register(t, "ann@example.com")
	deliver()
	first := a.onlyMail(t)
	ask("ann@example.com")
	noMail("a user with a valid token")
	ask("unknown@example.com")
	noMail("an unknown address")

	expireToken()
	confirm("expired", first, accounts.ErrTokenExpired)
	ask("ann@example.com")
	deliver()
	second := a.onlyMail(t)
	confirm("replaced", first, accounts.ErrUserNotFound)
	confirm("new", second, nil)

	ask("ann@example.com")
	noMail("a confirmed user")
}

// Without the limit, each request that arrives before the relay runs sends a mail.
func TestRequestsAtOnceSendOneMail(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a := newApp(nil)
		a.register(t, "ann@example.com")
		if err := a.store.relay(t.Context(), a.deliver); err != nil {
			t.Fatal(err)
		}
		time.Sleep(accounts.ConfirmWithin + time.Second)
		a.mail.Reset()

		api := controller.New(a.Account, a.store.ping, a.logger)
		var accepted atomic.Int32
		var wg sync.WaitGroup
		for range 5 {
			wg.Go(func() {
				w := httptest.NewRecorder()
				api.ServeHTTP(w, httptest.NewRequestWithContext(t.Context(), "POST", "/confirmation-mails", strings.NewReader(`{"email":"ann@example.com"}`)))
				if w.Code == http.StatusAccepted {
					accepted.Add(1)
				}
			})
		}
		wg.Wait()
		if got := accepted.Load(); got != 1 {
			t.Errorf("%d of 5 requests were accepted, want 1", got)
		}
		if err := a.store.relay(t.Context(), a.deliver); err != nil {
			t.Fatal(err)
		}
		if err := a.ConfirmEmail(t.Context(), a.onlyMail(t)); err != nil {
			t.Errorf("the token in the mail does not work: %v", err)
		}
	})
}

func TestRejectedAddressDoesNotBlock(t *testing.T) {
	a := newApp(nil)
	a.register(t, "bob@invalid.example")
	a.register(t, "ann@example.com")
	if err := a.store.relay(t.Context(), a.deliver); err != nil {
		t.Fatal(err)
	}
	if err := a.ConfirmEmail(t.Context(), a.onlyMail(t)); err != nil {
		t.Errorf("the token in the mail does not work: %v", err)
	}
	for id, want := range map[notifications.EventID]notifications.Result{1: notifications.Rejected, 2: notifications.Sent} {
		if got, _, err := a.store.notifications.FindNotification(t.Context(), id); err != nil || got.Result != want {
			t.Errorf("result of event %d = %q, %v, want %q", id, got.Result, err, want)
		}
	}
}

func TestConfirmedUserGetsNoMail(t *testing.T) {
	a := newApp(nil)
	id := a.register(t, "ann@example.com")
	if err := a.RequestConfirmation(t.Context(), "ann@example.com"); err != nil {
		t.Fatal(err)
	}
	issued, err := a.IssueToken(t.Context(), id)
	if err != nil {
		t.Fatal(err)
	}
	if err := a.ConfirmEmail(t.Context(), issued.Token); err != nil {
		t.Fatal(err)
	}
	// The outbox holds UserRegistered, ConfirmationRequested and EmailConfirmed. All
	// succeed.
	if err := a.store.relay(t.Context(), a.deliver); err != nil {
		t.Fatal(err)
	}
	if a.mail.Len() != 0 {
		t.Errorf("sent %q to a confirmed user", a.mail.String())
	}
}

func TestDeliverRejectsWhatItCannotHandle(t *testing.T) {
	a := newApp(nil)
	type unknown struct{ accounts.Event }
	if err := a.deliver(t.Context(), 7, unknown{}); err == nil || !strings.Contains(err.Error(), "event 7") {
		t.Errorf("deliver(unknown event) = %v, want an error that names event 7", err)
	}
	if err := a.deliver(t.Context(), 8, accounts.UserRegistered{UserID: "unknown"}); !errors.Is(err, accounts.ErrUserNotFound) {
		t.Errorf("deliver(unknown user) = %v, want %v", err, accounts.ErrUserNotFound)
	}
	if a.logs.String() != "" {
		t.Errorf("a failed event is logged as delivered: %s", a.logs.String())
	}
}

// hangingMailer never answers. It keeps the messages it was given.
type hangingMailer struct{ got []notificationsuc.Message }

func (m *hangingMailer) SendConfirmation(ctx context.Context, msg notificationsuc.Message) error {
	m.got = append(m.got, msg)
	<-ctx.Done()
	return fmt.Errorf("send %v: %w", msg, ctx.Err())
}

func TestHungSendIsStoppedAndLogged(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		mailer := new(hangingMailer)
		a := newApp(mailer)
		a.register(t, "ann@example.com")
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		go relay(ctx, a.logger, a.store.relay, a.deliver)

		// The first delivery starts after a second and may take 10.
		time.Sleep(11*time.Second - 1)
		synctest.Wait()
		if a.logs.String() != "" {
			t.Fatalf("the delivery ended early: %s", a.logs.String())
		}
		time.Sleep(1)
		synctest.Wait()
		if logs := a.logs.String(); !strings.Contains(logs, "ERROR") || !strings.Contains(logs, "deliver event 1:") {
			t.Errorf("logs do not name the failed event: %s", logs)
		}

		time.Sleep(time.Second)
		synctest.Wait()
		if len(mailer.got) != 2 {
			t.Fatalf("sent %d times, want a second attempt", len(mailer.got))
		}
		for _, msg := range mailer.got {
			a.checkNoSecret(t, msg.Token)
		}
	})
}

// The relay must be quiet about a normal shutdown, but not about anything else.
func TestRelayLogsRealErrors(t *testing.T) {
	boom := errors.New("boom")
	tests := map[string]struct {
		shutdown bool // Shut down while the events are relayed.
		err      error
		wantLog  bool
	}{
		"stopped by shutdown":            {true, fmt.Errorf("deliver: %w", context.Canceled), false},
		"failed during shutdown":         {true, boom, true},
		"failed":                         {false, boom, true},
		"cancelled, but not by shutdown": {false, context.Canceled, true},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				ctx, cancel := context.WithCancel(t.Context())
				defer cancel()
				var logs buffer
				go relay(ctx, slog.New(slog.NewJSONHandler(&logs, nil)), func(context.Context, handler) error {
					if tt.shutdown {
						cancel()
					}
					return tt.err
				}, nil)
				time.Sleep(time.Second)
				synctest.Wait()
				if logged := strings.Contains(logs.String(), "ERROR"); logged != tt.wantLog {
					t.Errorf("logged an error = %t, want %t: %s", logged, tt.wantLog, logs.String())
				}
			})
		})
	}
}

func TestRawTokenIsNotStored(t *testing.T) {
	t.Run("memory", func(t *testing.T) { testRawTokenIsNotStored(t, newApp(nil)) })
	t.Run("postgres", func(t *testing.T) { testRawTokenIsNotStored(t, newPostgresApp(t, nil)) })
}

func testRawTokenIsNotStored(t *testing.T, a *app) {
	id := a.register(t, "ann@example.com")
	if err := a.store.relay(t.Context(), a.deliver); err != nil {
		t.Fatal(err)
	}
	if want := fmt.Sprintf(`"msg":"event delivered","event_id":1,"user_id":%q`, string(id)); !strings.Contains(a.logs.String(), want) {
		t.Errorf("logs = %s, want %s", a.logs.String(), want)
	}
	token := a.onlyMail(t)
	// Proves that the dump reaches the stored users.
	if dump := a.dump(t); !strings.Contains(dump, string(accounts.HashToken(token))) {
		t.Fatalf("the stored data does not hold the hash: %s", dump)
	}
	a.checkNoSecret(t, token)

	if err := a.ConfirmEmail(t.Context(), token); err != nil {
		t.Fatal(err)
	}
	a.checkNoSecret(t, token) // The outbox now holds EmailConfirmed.
}

// checkNoSecret looks for a raw token in the logs and in all stored data.
func (a *app) checkNoSecret(t *testing.T, token accounts.Token) {
	t.Helper()
	if strings.Contains(a.logs.String(), string(token)) {
		t.Errorf("the logs hold the raw token: %s", a.logs.String())
	}
	if dump := a.dump(t); strings.Contains(dump, string(token)) {
		t.Errorf("the stored data holds the raw token: %s", dump)
	}
}

// dumpTables returns every row of every table in the schema of db as text. It asks
// Postgres for the tables, so that a new one is included too.
func dumpTables(t *testing.T, db *sql.DB) string {
	t.Helper()
	var dump string
	err := db.QueryRowContext(t.Context(), `
		SELECT string_agg(query_to_xml(format('SELECT * FROM %I', tablename), true, false, '')::text, '')
		FROM pg_tables WHERE schemaname = current_schema()`).Scan(&dump)
	if err != nil {
		t.Fatal(err)
	}
	return dump
}
