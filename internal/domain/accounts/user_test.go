package accounts_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/alextanhongpin/clean-architecture-learn/internal/domain"
	"github.com/alextanhongpin/clean-architecture-learn/internal/domain/accounts"
)

var issuedAt = time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

func TestNewUserReportsEveryBrokenRule(t *testing.T) {
	_, err := accounts.NewUser("1", "", "nope")
	for _, want := range []error{accounts.ErrNameRequired, accounts.ErrEmailFormat, domain.ErrInvalid} {
		if !errors.Is(err, want) {
			t.Errorf("error %q does not match %q", err, want)
		}
	}
}

func TestNewUserRejectsControlCharacters(t *testing.T) {
	tests := map[string]error{
		"Ann":          nil,
		"Zoë O'Neil 李": nil,
		"Ann\nBob":     accounts.ErrNameFormat,
		"Ann\x00":      accounts.ErrNameFormat,
		"\x1b[31mAnn":  accounts.ErrNameFormat,
		"Ann\u0085":    accounts.ErrNameFormat,
	}
	for name, want := range tests {
		_, err := accounts.NewUser("1", name, "ann@example.com")
		if !errors.Is(err, want) {
			t.Errorf("NewUser(name %q) = %v, want %v", name, err, want)
		}
		if want != nil && !errors.Is(err, domain.ErrInvalid) {
			t.Errorf("error %q does not match %q", err, domain.ErrInvalid)
		}
	}
}

// Whoever handles the event asks for a token, so none exists before that.
func TestNewUserRecordsOnlyTheID(t *testing.T) {
	user := newUser(t)
	if got, want := user.TakeEvents(), []accounts.Event{accounts.UserRegistered{UserID: "1"}}; !slices.Equal(got, want) {
		t.Errorf("events = %+v, want %+v", got, want)
	}
	if state := user.State(); state.TokenHash != "" || !state.TokenIssuedAt.IsZero() {
		t.Errorf("a new user has a token: %+v", state)
	}
}

func TestEmailValidate(t *testing.T) {
	const at = "@example.com"
	tests := map[accounts.Email]error{
		"ann@example.com":       nil,
		"":                      accounts.ErrEmailFormat,
		"ann":                   accounts.ErrEmailFormat,
		"Ann <ann@example.com>": accounts.ErrEmailFormat,
		accounts.Email(strings.Repeat("a", 254-len(at)) + at): nil,
		accounts.Email(strings.Repeat("a", 255-len(at)) + at): accounts.ErrEmailFormat,
	}
	for email, want := range tests {
		if got := email.Validate(); !errors.Is(got, want) {
			t.Errorf("Email(%q).Validate() = %v, want %v", string(email), got, want)
		}
	}
}

func TestIssueToken(t *testing.T) {
	user := newUser(t)
	user.TakeEvents()

	for i, token := range []accounts.Token{"first", "second"} {
		at := issuedAt.Add(time.Duration(i) * time.Hour)
		if err := user.IssueToken(accounts.HashToken(token), at); err != nil {
			t.Fatal(err)
		}
		if state := user.State(); state.TokenHash != accounts.HashToken(token) || !state.TokenIssuedAt.Equal(at) {
			t.Errorf("after the %s token, state = %+v", string(token), state)
		}
	}
	if events := user.TakeEvents(); len(events) != 0 {
		t.Errorf("IssueToken recorded %v, want no events", events)
	}
}

func TestIssueTokenAfterConfirmation(t *testing.T) {
	user := newUser(t)
	if err := user.IssueToken(accounts.HashToken("secret"), issuedAt); err != nil {
		t.Fatal(err)
	}
	if err := user.ConfirmEmail(issuedAt); err != nil {
		t.Fatal(err)
	}
	before := user.State()
	if before.TokenHash != "" || !before.TokenIssuedAt.IsZero() {
		t.Errorf("a confirmed user keeps its token: %+v", before)
	}
	err := user.IssueToken(accounts.HashToken("another"), issuedAt)
	if !errors.Is(err, accounts.ErrAlreadyConfirmed) || !errors.Is(err, domain.ErrConflict) {
		t.Errorf("IssueToken() = %v, want %v", err, accounts.ErrAlreadyConfirmed)
	}
	if user.State() != before {
		t.Errorf("a refused token changed the user to %+v", user.State())
	}
}

func TestRequestConfirmation(t *testing.T) {
	tests := map[string]struct {
		issue, confirm bool
		after          time.Duration // Since the token was issued.
		want           error
	}{
		"token expired":       {true, false, accounts.ConfirmWithin + 1, nil},
		"token still valid":   {true, false, accounts.ConfirmWithin, accounts.ErrTokenStillValid},
		"already confirmed":   {true, true, accounts.ConfirmWithin + 1, accounts.ErrAlreadyConfirmed},
		"never had any token": {false, false, 0, nil},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			user := newUser(t)
			if tt.issue {
				if err := user.IssueToken(accounts.HashToken("secret"), issuedAt); err != nil {
					t.Fatal(err)
				}
			}
			if tt.confirm {
				if err := user.ConfirmEmail(issuedAt); err != nil {
					t.Fatal(err)
				}
			}
			user.TakeEvents()

			if err := user.RequestConfirmation(issuedAt.Add(tt.after)); !errors.Is(err, tt.want) {
				t.Errorf("RequestConfirmation() = %v, want %v", err, tt.want)
			}
			var want []accounts.Event
			if tt.want == nil {
				want = []accounts.Event{accounts.ConfirmationRequested{UserID: "1"}}
			}
			if got := user.TakeEvents(); !slices.Equal(got, want) {
				t.Errorf("events = %+v, want %+v", got, want)
			}
		})
	}
}

func TestHashToken(t *testing.T) {
	// echo -n abc | sha256sum
	const want = "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad"
	if got := accounts.HashToken("abc"); got != want {
		t.Errorf("HashToken() = %s, want %s", got, want)
	}
}

func TestConfirmEmail(t *testing.T) {
	tests := map[string]struct {
		issued bool
		after  time.Duration // Since the token was issued.
		want   error
	}{
		"at the limit":   {true, accounts.ConfirmWithin, nil},
		"past the limit": {true, accounts.ConfirmWithin + 1, accounts.ErrTokenExpired},
		"never issued":   {false, 0, accounts.ErrTokenExpired},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			user := newUser(t)
			user.TakeEvents()
			if tt.issued {
				// An earlier token must not count.
				for _, at := range []time.Time{issuedAt.Add(-time.Hour), issuedAt} {
					if err := user.IssueToken(accounts.HashToken("secret"), at); err != nil {
						t.Fatal(err)
					}
				}
			}

			if err := user.ConfirmEmail(issuedAt.Add(tt.after)); !errors.Is(err, tt.want) {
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

// Token is an alias today. These two tests fail if it becomes a type of its own
// without the methods of domain.Secret.
func TestTokenIsRedacted(t *testing.T) {
	if got := fmt.Sprintf("%v %#v", accounts.Token("secret"), accounts.Token("secret")); strings.Contains(got, "secret") {
		t.Errorf("printing leaks the token: %s", got)
	}
}

func TestTokenRefusesToMarshal(t *testing.T) {
	if got, err := json.Marshal(accounts.Token("secret")); err == nil {
		t.Errorf("json.Marshal() = %s, want an error", got)
	}
}

func TestUserPrintsOnlyItsID(t *testing.T) {
	user := newUser(t)
	hash := accounts.HashToken("secret")
	if err := user.IssueToken(hash, issuedAt); err != nil {
		t.Fatal(err)
	}
	for _, value := range []any{user, *user} {
		var got bytes.Buffer
		_, _ = fmt.Fprintf(&got, "%v %+v %#v %s", value, value, value, value)
		slog.New(slog.NewTextHandler(&got, nil)).Info("text", "value", value)
		for _, private := range []string{"Ann", "ann@example.com", string(hash)} {
			if strings.Contains(got.String(), private) {
				t.Errorf("printing %T shows %s: %s", value, private, got.String())
			}
		}
	}
}

func newUser(t *testing.T) *accounts.User {
	t.Helper()
	user, err := accounts.NewUser("1", "Ann", "ann@example.com")
	if err != nil {
		t.Fatal(err)
	}
	return user
}
