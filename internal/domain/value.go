package domain

import (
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
// itself when printed or logged; convert with string(t) to get the raw value.
type Token string

func (Token) String() string { return "[REDACTED]" }

// GoString covers the %#v verb, which ignores String.
func (Token) GoString() string { return "[REDACTED]" }

// LogValue implements slog.LogValuer.
func (t Token) LogValue() slog.Value { return slog.StringValue(t.String()) }
