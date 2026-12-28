package domain

import (
	"errors"
	"fmt"
	"io"
	"log/slog"
)

// Secret is a value that must not reach a log or a store, such as a
// confirmation token. It redacts itself when printed or logged, and refuses to
// be marshalled. Convert with string(s) to get the raw value.
type Secret string

const redacted = "[REDACTED]"

func (Secret) String() string { return redacted }

// Format implements fmt.Formatter. It covers every verb; String is ignored by
// some, such as %#v and %d.
func (Secret) Format(f fmt.State, _ rune) { _, _ = io.WriteString(f, redacted) }

// LogValue implements slog.LogValuer.
func (Secret) LogValue() slog.Value { return slog.StringValue(redacted) }

// MarshalText makes encoding/json fail. Writing the raw value would leak it,
// and writing a redacted one would silently store a useless value. An adapter
// that needs the raw value copies it with string(s).
func (Secret) MarshalText() ([]byte, error) {
	return nil, errors.New("domain: refusing to marshal a Secret")
}
