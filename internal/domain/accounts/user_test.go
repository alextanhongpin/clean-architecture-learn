package accounts_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/alextanhongpin/clean-architecture-learn/internal/domain"
	"github.com/alextanhongpin/clean-architecture-learn/internal/domain/accounts"
)

var sentAt = time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

func TestNewUserReportsEveryBrokenRule(t *testing.T) {
	_, err := accounts.NewUser("1", "", "nope", "", sentAt)
	for _, want := range []error{accounts.ErrNameRequired, accounts.ErrEmailFormat, accounts.ErrTokenRequired, domain.ErrInvalid} {
		if !errors.Is(err, want) {
			t.Errorf("error %q does not match %q", err, want)
		}
	}
}

func TestEmailValidate(t *testing.T) {
	tests := map[accounts.Email]error{
		"ann@example.com":       nil,
		"":                      accounts.ErrEmailFormat,
		"ann":                   accounts.ErrEmailFormat,
		"Ann <ann@example.com>": accounts.ErrEmailFormat,
	}
	for email, want := range tests {
		if got := email.Validate(); !errors.Is(got, want) {
			t.Errorf("Email(%q).Validate() = %v, want %v", string(email), got, want)
		}
	}
}

func TestConfirmEmail(t *testing.T) {
	tests := map[string]struct {
		after time.Duration
		want  error
	}{
		"at the limit":   {accounts.ConfirmWithin, nil},
		"past the limit": {accounts.ConfirmWithin + 1, accounts.ErrTokenExpired},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			user, err := accounts.NewUser("1", "Ann", "ann@example.com", "secret", sentAt)
			if err != nil {
				t.Fatal(err)
			}
			user.TakeEvents()

			if err := user.ConfirmEmail(sentAt.Add(tt.after)); !errors.Is(err, tt.want) {
				t.Fatalf("ConfirmEmail() = %v, want %v", err, tt.want)
			}
			confirmed := tt.want == nil
			if user.Confirmed() != confirmed {
				t.Errorf("Confirmed() = %t, want %t", user.Confirmed(), confirmed)
			}
			if got := len(user.TakeEvents()) == 1; got != confirmed {
				t.Errorf("recorded an event = %t, want %t", got, confirmed)
			}
		})
	}
}

func TestTokenIsRedacted(t *testing.T) {
	user, err := accounts.NewUser("1", "Ann", "ann@example.com", "secret", sentAt)
	if err != nil {
		t.Fatal(err)
	}
	values := []any{accounts.Token("secret"), accounts.UserRegistered{Token: "secret"}, user, *user, user.State()}

	// The raw token must not appear, nor its hex form from %x.
	leaks := func(s string) bool {
		return strings.Contains(s, "secret") || strings.Contains(strings.ToLower(s), "736563726574")
	}
	for _, value := range values {
		for _, verb := range []string{"%v", "%+v", "%#v", "%s", "%q", "%d", "%x", "%X"} {
			if got := fmt.Sprintf(verb, value); leaks(got) {
				t.Errorf("%s of %T leaks the token: %s", verb, value, got)
			}
		}

		var logs bytes.Buffer
		slog.New(slog.NewTextHandler(&logs, nil)).Info("text", "value", value)
		slog.New(slog.NewJSONHandler(&logs, nil)).Info("json", "value", value)
		if leaks(logs.String()) {
			t.Errorf("logging %T leaks the token: %s", value, logs.String())
		}
	}
}

func TestTokenRefusesToMarshal(t *testing.T) {
	for _, value := range []any{accounts.Token("secret"), accounts.UserRegistered{Token: "secret"}, accounts.UserState{Token: "secret"}} {
		if got, err := json.Marshal(value); err == nil {
			t.Errorf("json.Marshal(%T) = %s, want an error", value, got)
		}
	}
}
