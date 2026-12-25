package accounts

import (
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/mail"
)

// UserID is a defined type so that it cannot be swapped with another string
// argument by accident.
type UserID string

// Email is a value object. Go cannot forbid Email("junk") or a zero value, so
// the type exposes Validate and the entity that owns it calls Validate.
type Email string

// Validate reports ErrEmailFormat unless e is a bare address.
func (e Email) Validate() error {
	addr, err := mail.ParseAddress(string(e))
	if err != nil || addr.Address != string(e) {
		return ErrEmailFormat
	}
	return nil
}

// Token is a secret that proves ownership of an email address. It redacts
// itself when printed or logged, and refuses to be marshalled. Convert with
// string(t) to get the raw value.
type Token string

const redacted = "[REDACTED]"

func (Token) String() string { return redacted }

// Format implements fmt.Formatter. It covers every verb; String is ignored by
// some, such as %#v and %d.
func (Token) Format(f fmt.State, _ rune) { _, _ = io.WriteString(f, redacted) }

// LogValue implements slog.LogValuer.
func (Token) LogValue() slog.Value { return slog.StringValue(redacted) }

// MarshalText makes encoding/json fail. Writing the raw value would leak it,
// and writing a redacted one would silently store a useless token. Adapters
// that need the raw value copy it into their own type with string(t).
func (Token) MarshalText() ([]byte, error) {
	return nil, errors.New("domain: refusing to marshal a Token")
}
