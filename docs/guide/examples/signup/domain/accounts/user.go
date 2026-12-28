// Package accounts holds the business rules for users and email confirmation. It
// performs no I/O, reads no clock and imports only the shared domain package.
package accounts

import (
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode"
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
	ID            UserID
	Name          string
	Email         Email
	TokenHash     TokenHash // Empty until a token is issued, and once confirmed.
	TokenIssuedAt time.Time // Zero until a token is issued, and once confirmed.
	ConfirmedAt   time.Time // Zero until confirmed.
}

// NewUser registers a user whose email is not yet confirmed and who has no token
// yet. It reports every broken rule at once, joined with errors.Join.
func NewUser(id UserID, name string, email Email) (*User, error) {
	var errs []error
	if name == "" {
		errs = append(errs, ErrNameRequired)
	}
	if strings.ContainsFunc(name, unicode.IsControl) {
		errs = append(errs, ErrNameFormat)
	}
	if err := email.Validate(); err != nil {
		errs = append(errs, err)
	}
	if err := errors.Join(errs...); err != nil {
		return nil, err
	}

	return &User{
		state:  UserState{ID: id, Name: name, Email: email},
		events: []Event{UserRegistered{UserID: id}},
	}, nil
}

// RestoreUser rebuilds a User from storage. It does not validate, because
// stored data may predate the current rules, and it records no events.
func RestoreUser(s UserState) *User { return &User{state: s} }

// Format implements fmt.Formatter and prints only the ID. Without it, fmt would
// print the name, the email and the token hash too.
func (u User) Format(f fmt.State, _ rune) { _, _ = fmt.Fprintf(f, "User(%s)", u.state.ID) }

// State returns a copy of the user's state for persistence.
func (u *User) State() UserState { return u.state }

// Confirmed reports whether the email has been confirmed.
func (u *User) Confirmed() bool { return !u.state.ConfirmedAt.IsZero() }

// IssueToken stores the hash of a new token, which replaces any earlier one. The
// token is valid for ConfirmWithin from now. It returns ErrAlreadyConfirmed when
// there is nothing left to confirm.
func (u *User) IssueToken(hash TokenHash, now time.Time) error {
	if u.Confirmed() {
		return ErrAlreadyConfirmed
	}
	u.state.TokenHash = hash
	u.state.TokenIssuedAt = now
	return nil
}

// RequestConfirmation asks for a new confirmation mail. It returns
// ErrAlreadyConfirmed when there is nothing left to confirm, and
// ErrTokenStillValid while the token of the last mail works. That also limits how
// often a stranger can have mail sent to this address.
func (u *User) RequestConfirmation(now time.Time) error {
	if u.Confirmed() {
		return ErrAlreadyConfirmed
	}
	if !u.tokenExpired(now) {
		return ErrTokenStillValid
	}
	u.events = append(u.events, ConfirmationRequested{UserID: u.state.ID})
	return nil
}

func (u *User) tokenExpired(now time.Time) bool {
	return now.Sub(u.state.TokenIssuedAt) > ConfirmWithin
}

// ConfirmEmail confirms the email if the token was issued within ConfirmWithin.
func (u *User) ConfirmEmail(now time.Time) error {
	if u.tokenExpired(now) {
		return ErrTokenExpired
	}
	u.state.ConfirmedAt = now
	u.state.TokenHash = ""
	u.state.TokenIssuedAt = time.Time{}
	u.events = append(u.events, EmailConfirmed{UserID: u.state.ID})
	return nil
}

// TakeEvents returns the recorded events and clears them.
func (u *User) TakeEvents() []Event {
	events := u.events
	u.events = nil
	return events
}
