package domain_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/alextanhongpin/clean-architecture-learn/internal/domain"
)

var sentAt = time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

func TestNewUserReportsEveryBrokenRule(t *testing.T) {
	_, err := domain.NewUser("1", "", "nope", "", sentAt)
	for _, want := range []error{domain.ErrNameRequired, domain.ErrEmailFormat, domain.ErrTokenRequired, domain.ErrInvalid} {
		if !errors.Is(err, want) {
			t.Errorf("error %q does not match %q", err, want)
		}
	}
}

func TestEmailValidate(t *testing.T) {
	tests := map[domain.Email]error{
		"ann@example.com":       nil,
		"":                      domain.ErrEmailFormat,
		"ann":                   domain.ErrEmailFormat,
		"Ann <ann@example.com>": domain.ErrEmailFormat,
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
		"at the limit":   {domain.ConfirmWithin, nil},
		"past the limit": {domain.ConfirmWithin + 1, domain.ErrTokenExpired},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			user, err := domain.NewUser("1", "Ann", "ann@example.com", "secret", sentAt)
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
	event := domain.UserRegistered{Token: "secret"}
	for _, verb := range []string{"%v", "%+v", "%#v", "%s"} {
		if got := fmt.Sprintf(verb, event); strings.Contains(got, "secret") {
			t.Errorf("%s leaks the token: %s", verb, got)
		}
	}
}
