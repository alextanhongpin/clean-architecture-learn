// Package notifications coordinates the notifications domain, storage and mail.
// It declares the interfaces it needs; adapters satisfy them implicitly.
package notifications

import (
	"context"
	"errors"
	"time"

	"github.com/alextanhongpin/clean-architecture-learn/internal/domain"
	"github.com/alextanhongpin/clean-architecture-learn/internal/domain/notifications"
)

// Message is a confirmation mail.
type Message struct {
	To    string
	Token domain.Secret
}

// IssueFunc creates a token and returns the mail that carries it. needed is
// false when no mail has to be sent. Each call makes the token of an earlier
// call useless. Another feature does this work, and cmd/ supplies the function.
type IssueFunc func(context.Context) (msg Message, needed bool, err error)

// Mailer sends mail.
type Mailer interface {
	// SendConfirmation returns notifications.ErrRejected when the address can
	// never receive mail. Any other error counts as temporary. It must return
	// when the context ends, and its errors must not contain the token.
	SendConfirmation(context.Context, Message) error
}

// Store keeps the result for each event. Each method is a transaction of its own.
type Store interface {
	// FindNotification reports whether the event has a result, and returns it.
	FindNotification(context.Context, notifications.EventID) (n notifications.Notification, found bool, err error)
	// SaveNotification returns an error if the event already has a result.
	SaveNotification(context.Context, notifications.Notification) error
}

// Notifier groups the use cases that notify users.
type Notifier struct {
	store  Store
	mailer Mailer
	now    func() time.Time
}

// Option configures a Notifier.
type Option func(*Notifier)

// WithClock replaces time.Now.
func WithClock(now func() time.Time) Option {
	return func(n *Notifier) { n.now = now }
}

// NewNotifier takes required dependencies as arguments and tunables as options.
func NewNotifier(store Store, mailer Mailer, opts ...Option) *Notifier {
	n := &Notifier{store: store, mailer: mailer, now: time.Now}
	for _, opt := range opts {
		opt(n)
	}
	return n
}

// SendConfirmation sends the confirmation mail for an event and records the
// result. It does nothing if the event already has one, so the same event can be
// delivered again. After any error, nothing is recorded and the caller must
// deliver the event again.
//
// A second mail is still possible: when the result of a sent mail could not be
// recorded, or when the mail system accepted the mail but its answer was lost.
func (n *Notifier) SendConfirmation(ctx context.Context, id notifications.EventID, issue IssueFunc) error {
	// Check before issuing: a new token would disable the one already in the
	// user's inbox.
	if _, found, err := n.store.FindNotification(ctx, id); err != nil || found {
		return err
	}

	msg, needed, err := issue(ctx)
	if err != nil || !needed {
		return err // Nothing to record: a second delivery gets the same answer.
	}

	result := notifications.Sent
	if err := n.mailer.SendConfirmation(ctx, msg); errors.Is(err, notifications.ErrRejected) {
		result = notifications.Rejected
	} else if err != nil {
		return err
	}
	return n.store.SaveNotification(ctx, notifications.Notification{EventID: id, Result: result, RecordedAt: n.now()})
}
