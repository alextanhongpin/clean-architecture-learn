package mail_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/alextanhongpin/clean-architecture-learn/internal/adapter/mail"
	"github.com/alextanhongpin/clean-architecture-learn/internal/domain/notifications"
	notificationsuc "github.com/alextanhongpin/clean-architecture-learn/internal/usecase/notifications"
)

func TestSendConfirmation(t *testing.T) {
	const printed = "to %s: your confirmation token is secret\n"
	tests := map[string]error{
		"ann@example.com":         nil,
		"ann@invalid.example":     notifications.ErrRejected,
		"ann@invalid.example.com": nil,
		"ann@notinvalid.example":  nil,
	}
	for to, want := range tests {
		t.Run(to, func(t *testing.T) {
			var out strings.Builder
			err := mail.New(&out).SendConfirmation(t.Context(), notificationsuc.Message{To: to, Token: "secret"})
			if !errors.Is(err, want) {
				t.Fatalf("SendConfirmation() = %v, want %v", err, want)
			}
			text := strings.ReplaceAll(printed, "%s", to)
			if want != nil {
				text = ""
			}
			if out.String() != text {
				t.Errorf("printed %q, want %q", out.String(), text)
			}
		})
	}
}

func TestSendConfirmationReturnsWriteError(t *testing.T) {
	boom := errors.New("boom")
	err := mail.New(failingWriter{boom}).SendConfirmation(t.Context(), notificationsuc.Message{To: "ann@example.com", Token: "secret"})
	if !errors.Is(err, boom) || errors.Is(err, notifications.ErrRejected) {
		t.Errorf("SendConfirmation() = %v, want %v as a temporary error", err, boom)
	}
}

func TestSendConfirmationStopsWhenCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	var out strings.Builder
	err := mail.New(&out).SendConfirmation(ctx, notificationsuc.Message{To: "ann@example.com", Token: "secret"})
	if !errors.Is(err, context.Canceled) || out.Len() != 0 {
		t.Errorf("SendConfirmation() = %v and printed %q, want %v and nothing", err, out.String(), context.Canceled)
	}
}

type failingWriter struct{ err error }

func (w failingWriter) Write([]byte) (int, error) { return 0, w.err }
