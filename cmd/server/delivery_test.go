package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/alextanhongpin/clean-architecture-learn/internal/adapter/mail"
	"github.com/alextanhongpin/clean-architecture-learn/internal/adapter/memory"
	"github.com/alextanhongpin/clean-architecture-learn/internal/domain/accounts"
	"github.com/alextanhongpin/clean-architecture-learn/internal/domain/notifications"
	accountsuc "github.com/alextanhongpin/clean-architecture-learn/internal/usecase/accounts"
	notificationsuc "github.com/alextanhongpin/clean-architecture-learn/internal/usecase/notifications"
)

// app is what run builds, without HTTP and the timer.
type app struct {
	*accountsuc.Account
	db      *memory.DB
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

// newApp connects the features. A nil mailer prints to app.mail, as run does.
func newApp(mailer notificationsuc.Mailer) *app {
	a := &app{db: new(memory.DB)}
	if mailer == nil {
		mailer = mail.New(&a.mail)
	}
	a.logger = slog.New(slog.NewJSONHandler(&a.logs, nil))
	a.Account, a.deliver = connect(a.db, mailer, a.logger)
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
	err := a.db.Relay(t.Context(), func(ctx context.Context, id notifications.EventID, event accounts.Event) error {
		return errors.Join(a.deliver(ctx, id, event), a.deliver(ctx, id, event))
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := a.ConfirmEmail(t.Context(), a.onlyMail(t)); err != nil {
		t.Errorf("the token in the mail does not work: %v", err)
	}
}

func TestRejectedAddressDoesNotBlock(t *testing.T) {
	a := newApp(nil)
	a.register(t, "bob@invalid.example")
	a.register(t, "ann@example.com")
	if err := a.db.Relay(t.Context(), a.deliver); err != nil {
		t.Fatal(err)
	}
	if err := a.ConfirmEmail(t.Context(), a.onlyMail(t)); err != nil {
		t.Errorf("the token in the mail does not work: %v", err)
	}
	for id, want := range map[notifications.EventID]notifications.Result{1: notifications.Rejected, 2: notifications.Sent} {
		if got, _, err := a.db.FindNotification(t.Context(), id); err != nil || got.Result != want {
			t.Errorf("result of event %d = %q, %v, want %q", id, got.Result, err, want)
		}
	}
}

func TestConfirmedUserGetsNoMail(t *testing.T) {
	a := newApp(nil)
	id := a.register(t, "ann@example.com")
	issued, err := a.IssueToken(t.Context(), id)
	if err != nil {
		t.Fatal(err)
	}
	if err := a.ConfirmEmail(t.Context(), issued.Token); err != nil {
		t.Fatal(err)
	}
	// The outbox holds UserRegistered and EmailConfirmed. Both succeed.
	if err := a.db.Relay(t.Context(), a.deliver); err != nil {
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
		go relay(ctx, a.logger, a.db, a.deliver)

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

func TestRawTokenIsNotKept(t *testing.T) {
	a := newApp(nil)
	id := a.register(t, "ann@example.com")
	if err := a.db.Relay(t.Context(), a.deliver); err != nil {
		t.Fatal(err)
	}
	if want := fmt.Sprintf(`"msg":"event delivered","event_id":1,"user_id":%q`, string(id)); !strings.Contains(a.logs.String(), want) {
		t.Errorf("logs = %s, want %s", a.logs.String(), want)
	}
	token := a.onlyMail(t)
	// Proves that the dump below reaches the stored users.
	if dump := fmt.Sprintf("%+v", a.db); !strings.Contains(dump, string(accounts.HashToken(token))) {
		t.Fatalf("the stored state does not hold the hash: %s", dump)
	}
	a.checkNoSecret(t, token)

	if err := a.ConfirmEmail(t.Context(), token); err != nil {
		t.Fatal(err)
	}
	a.checkNoSecret(t, token) // The outbox now holds EmailConfirmed.
}

// checkNoSecret looks for a raw token in the logs and in all stored data. fmt
// cannot call methods on unexported fields, so a stored Token would show its raw
// value here instead of redacting itself.
func (a *app) checkNoSecret(t *testing.T, token accounts.Token) {
	t.Helper()
	if strings.Contains(a.logs.String(), string(token)) {
		t.Errorf("the logs hold the raw token: %s", a.logs.String())
	}
	if dump := fmt.Sprintf("%+v", a.db); strings.Contains(dump, string(token)) {
		t.Errorf("the stored state holds the raw token: %s", dump)
	}
}
