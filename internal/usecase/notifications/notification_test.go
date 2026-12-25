package notifications_test

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/alextanhongpin/clean-architecture-learn/internal/adapter/memory"
	"github.com/alextanhongpin/clean-architecture-learn/internal/domain"
	"github.com/alextanhongpin/clean-architecture-learn/internal/domain/notifications"
	notificationsuc "github.com/alextanhongpin/clean-architecture-learn/internal/usecase/notifications"
)

const eventID notifications.EventID = 7

var (
	now     = time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	errBoom = errors.New("boom")
)

// fixture fakes the other feature and the mail system. Storage is real, except
// that saveErr can make saving fail.
type fixture struct {
	*notificationsuc.Notifier
	*memory.DB
	saveErr error

	issued    int  // Calls to issue.
	confirmed bool // The user needs no mail.
	issueErr  error

	inbox  []string     // The raw tokens that arrived, oldest first.
	before func() error // Runs before a mail arrives, and can stop it.
	after  func() error // Runs after a mail arrived.
}

func newFixture() *fixture {
	ok := func() error { return nil }
	f := &fixture{DB: new(memory.DB), before: ok, after: ok}
	f.Notifier = notificationsuc.NewNotifier(f, mailer{f}, notificationsuc.WithClock(func() time.Time { return now }))
	return f
}

func (f *fixture) SaveNotification(ctx context.Context, n notifications.Notification) error {
	if f.saveErr != nil {
		return f.saveErr
	}
	return f.DB.SaveNotification(ctx, n)
}

func (f *fixture) issue(context.Context) (notificationsuc.Message, bool, error) {
	f.issued++
	if f.issueErr != nil || f.confirmed {
		return notificationsuc.Message{}, false, f.issueErr
	}
	return notificationsuc.Message{To: "ann@example.com", Token: domain.Secret(fmt.Sprintf("token-%d", f.issued))}, true, nil
}

type mailer struct{ f *fixture }

func (m mailer) SendConfirmation(_ context.Context, msg notificationsuc.Message) error {
	if err := m.f.before(); err != nil {
		return err
	}
	if msg.To != "ann@example.com" {
		return fmt.Errorf("unexpected address %q", msg.To)
	}
	m.f.inbox = append(m.f.inbox, string(msg.Token))
	return m.f.after()
}

func (f *fixture) deliver(t *testing.T) error {
	t.Helper()
	return f.SendConfirmation(t.Context(), eventID, f.issue)
}

// check compares the inbox, the calls to issue and the stored result, which is
// empty when nothing may be stored.
func (f *fixture) check(t *testing.T, inbox []string, issued int, result notifications.Result) {
	t.Helper()
	if !slices.Equal(f.inbox, inbox) {
		t.Errorf("inbox = %v, want %v", f.inbox, inbox)
	}
	if f.issued != issued {
		t.Errorf("issue ran %d times, want %d", f.issued, issued)
	}
	got, found, err := f.FindNotification(t.Context(), eventID)
	if err != nil {
		t.Fatal(err)
	}
	want := notifications.Notification{EventID: eventID, Result: result, RecordedAt: now}
	if result == "" {
		want = notifications.Notification{}
	}
	if found != (result != "") || got != want {
		t.Errorf("stored result = %+v, %t, want %+v", got, found, want)
	}
}

// The result was recorded, and the event is delivered again.
func TestRedeliverySendsOneMail(t *testing.T) {
	f := newFixture()
	for range 2 {
		if err := f.deliver(t); err != nil {
			t.Fatal(err)
		}
	}
	f.check(t, []string{"token-1"}, 1, notifications.Sent)
}

// The token was issued, but the mail was not sent. This is also what a temporary
// failure of the mail system looks like.
func TestTemporaryFailureRecordsNothing(t *testing.T) {
	f := newFixture()
	f.before = func() error { return errBoom }
	if err := f.deliver(t); !errors.Is(err, errBoom) {
		t.Fatalf("SendConfirmation() = %v, want %v", err, errBoom)
	}
	f.check(t, nil, 1, "")

	f.before = func() error { return nil }
	if err := f.deliver(t); err != nil {
		t.Fatal(err)
	}
	f.check(t, []string{"token-2"}, 2, notifications.Sent)
}

// The mail was sent, but no result was recorded. A second mail cannot be
// avoided, and it must be the last one.
func TestSecondMailWhenResultIsLost(t *testing.T) {
	tests := map[string]func(*fixture){
		"process stops":  func(f *fixture) { f.after = func() error { panic(errBoom) } },
		"answer is lost": func(f *fixture) { f.after = func() error { return context.DeadlineExceeded } },
		"saving fails":   func(f *fixture) { f.saveErr = errBoom },
	}
	for name, interrupt := range tests {
		t.Run(name, func(t *testing.T) {
			f := newFixture()
			interrupt(f)
			err := func() (err error) {
				defer func() {
					if r := recover(); r != nil {
						err = r.(error)
					}
				}()
				return f.deliver(t)
			}()
			if err == nil {
				t.Fatal("SendConfirmation() = nil, so the event would not be delivered again")
			}
			f.check(t, []string{"token-1"}, 1, "")

			f.after, f.saveErr = func() error { return nil }, nil
			for range 2 {
				if err := f.deliver(t); err != nil {
					t.Fatal(err)
				}
			}
			f.check(t, []string{"token-1", "token-2"}, 2, notifications.Sent)
		})
	}
}

// The mail was sent and its result was lost, but the user has confirmed since.
func TestNoSecondMailAfterConfirmation(t *testing.T) {
	f := newFixture()
	f.saveErr = errBoom
	if err := f.deliver(t); !errors.Is(err, errBoom) {
		t.Fatalf("SendConfirmation() = %v, want %v", err, errBoom)
	}
	f.confirmed, f.saveErr = true, nil
	if err := f.deliver(t); err != nil {
		t.Fatal(err)
	}
	f.check(t, []string{"token-1"}, 2, "")
}

func TestRejectedAddressIsRecorded(t *testing.T) {
	f := newFixture()
	f.before = func() error { return fmt.Errorf("smtp 550: %w", notifications.ErrRejected) }
	for range 2 {
		if err := f.deliver(t); err != nil {
			t.Fatalf("SendConfirmation() = %v, want nil so that the queue moves on", err)
		}
	}
	f.check(t, nil, 1, notifications.Rejected)
}

func TestIssueErrorSendsNothing(t *testing.T) {
	f := newFixture()
	f.issueErr = errBoom
	if err := f.deliver(t); !errors.Is(err, errBoom) {
		t.Fatalf("SendConfirmation() = %v, want %v", err, errBoom)
	}
	f.check(t, nil, 1, "")
}

// Without an answer from storage, a new token could disable one in an inbox.
func TestLookupErrorIssuesNothing(t *testing.T) {
	f := newFixture()
	ctx, cancel := context.WithCancel(t.Context())
	cancel() // Makes the storage return an error.
	if err := f.SendConfirmation(ctx, eventID, f.issue); !errors.Is(err, context.Canceled) {
		t.Fatalf("SendConfirmation() = %v, want %v", err, context.Canceled)
	}
	f.check(t, nil, 0, "")
}
