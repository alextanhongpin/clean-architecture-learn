// Package accounts holds the business rules for users and email confirmation. It
// performs no I/O, reads no clock and imports only the shared domain package.
package accounts

import (
	"errors"
	"fmt"
	"time"
)

// ConfirmWithin is a business rule, so it is a constant rather than config.
const ConfirmWithin = 5 * time.Minute

// User is an aggregate root. Its fields are unexported, so other packages can
// only change it through methods that keep it valid.
type User struct {
	state  UserState
	events []Event
}

// UserState is the persisted form of a User. Repositories use it to save and
// restore a User without a setter per field or a very long constructor.
type UserState struct {
	ID          UserID
	Name        string
	Email       Email
	Token       Token     // Empty once confirmed.
	TokenSentAt time.Time // Zero once confirmed.
	ConfirmedAt time.Time // Zero until confirmed.
}

// NewUser registers a user whose email is not yet confirmed. It reports every
// broken rule at once, joined with errors.Join.
func NewUser(id UserID, name string, email Email, token Token, now time.Time) (*User, error) {
	var errs []error
	if name == "" {
		errs = append(errs, ErrNameRequired)
	}
	if err := email.Validate(); err != nil {
		errs = append(errs, err)
	}
	if token == "" {
		errs = append(errs, ErrTokenRequired)
	}
	if err := errors.Join(errs...); err != nil {
		return nil, err
	}

	return &User{
		state:  UserState{ID: id, Name: name, Email: email, Token: token, TokenSentAt: now},
		events: []Event{UserRegistered{UserID: id, Email: email, Token: token}},
	}, nil
}

// RestoreUser rebuilds a User from storage. It does not validate, because
// stored data may predate the current rules, and it records no events.
func RestoreUser(s UserState) *User { return &User{state: s} }

// Format implements fmt.Formatter and prints only the ID. Without it, fmt would
// print the raw Token, because it cannot call methods on unexported fields.
func (u User) Format(f fmt.State, _ rune) { _, _ = fmt.Fprintf(f, "User(%s)", u.state.ID) }

// State returns a copy of the user's state for persistence.
func (u *User) State() UserState { return u.state }

// Confirmed reports whether the email has been confirmed.
func (u *User) Confirmed() bool { return !u.state.ConfirmedAt.IsZero() }

// ConfirmEmail confirms the email if the token was sent within ConfirmWithin.
func (u *User) ConfirmEmail(now time.Time) error {
	if now.Sub(u.state.TokenSentAt) > ConfirmWithin {
		return ErrTokenExpired
	}
	u.state.ConfirmedAt = now
	u.state.Token = ""
	u.state.TokenSentAt = time.Time{}
	u.events = append(u.events, EmailConfirmed{UserID: u.state.ID})
	return nil
}

// TakeEvents returns the recorded events and clears them.
func (u *User) TakeEvents() []Event {
	events := u.events
	u.events = nil
	return events
}
