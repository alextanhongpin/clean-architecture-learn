package controller_test

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/alextanhongpin/clean-architecture-learn/internal/controller"
	"github.com/alextanhongpin/clean-architecture-learn/internal/domain/accounts"
	accountsuc "github.com/alextanhongpin/clean-architecture-learn/internal/usecase/accounts"
)

type stub struct{ err error }

func (s stub) Register(context.Context, string, accounts.Email) (accounts.UserID, error) {
	return "1", s.err
}
func (s stub) RequestConfirmation(context.Context, accounts.Email) error { return s.err }
func (s stub) ConfirmEmail(context.Context, accounts.Token) error        { return s.err }
func (s stub) ListUsers(context.Context, accounts.UserID, int) (accountsuc.UserPage, error) {
	return accountsuc.UserPage{}, s.err
}

func TestRoutes(t *testing.T) {
	const valid = `{"name":"Ann","email":"ann@example.com"}`
	tests := map[string]struct {
		method, path, body string
		err                error
		status             int
		want               string
	}{
		"created":         {"POST", "/users", valid, nil, 201, `{"id":"1"}`},
		"malformed":       {"POST", "/users", `{`, nil, 400, `{"error":"malformed JSON body"}`},
		"missing fields":  {"POST", "/users", `{}`, nil, 400, `{"error":"invalid request","fields":{"email":"required","name":"required"}}`},
		"invalid":         {"POST", "/users", valid, accounts.ErrEmailFormat, 422, `{"error":"invalid: email is malformed"}`},
		"conflict":        {"POST", "/users", valid, accounts.ErrEmailTaken, 409, `{"error":"conflict: email is taken"}`},
		"unknown error":   {"POST", "/users", valid, errors.New("dsn=secret"), 500, `{"error":"internal error"}`},
		"confirmed":       {"POST", "/confirmations", `{"token":"x"}`, nil, 200, `{"confirmed":true}`},
		"token not found": {"POST", "/confirmations", `{"token":"x"}`, accounts.ErrUserNotFound, 404, `{"error":"not found: user"}`},
		"token expired":   {"POST", "/confirmations", `{"token":"x"}`, accounts.ErrTokenExpired, 410, `{"error":"expired: confirmation token is older than 5m0s"}`},
		"mail, no email":  {"POST", "/confirmation-mails", `{}`, nil, 400, `{"error":"invalid request","fields":{"email":"required"}}`},
		"mail, malformed": {"POST", "/confirmation-mails", `{"email":"x"}`, accounts.ErrEmailFormat, 422, `{"error":"invalid: email is malformed"}`},
		"mail, storage":   {"POST", "/confirmation-mails", `{"email":"ann@example.com"}`, errors.New("down"), 500, `{"error":"internal error"}`},
		"empty list":      {"GET", "/users", "", nil, 200, `{"users":[],"next":""}`},
		"unknown cursor":  {"GET", "/users?cursor=x", "", accounts.ErrCursorUnknown, 422, `{"error":"invalid: cursor matches no user"}`},
		"list fails":      {"GET", "/users", "", errors.New("down"), 500, `{"error":"internal error"}`},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			h := controller.New(stub{tt.err}, ready, slog.New(slog.NewTextHandler(io.Discard, nil)))
			w := httptest.NewRecorder()
			h.ServeHTTP(w, httptest.NewRequestWithContext(t.Context(), tt.method, tt.path, strings.NewReader(tt.body)))
			if got := strings.TrimSpace(w.Body.String()); w.Code != tt.status || got != tt.want {
				t.Errorf("got %d %s\nwant %d %s", w.Code, got, tt.status, tt.want)
			}
			if got := w.Header().Get("Content-Type"); got != "application/json" {
				t.Errorf("Content-Type = %q", got)
			}
		})
	}
}

// A stranger must not learn from the answer which addresses are registered.
func TestConfirmationMailAnswersAreTheSame(t *testing.T) {
	const want = `{"message":"if this address needs a new confirmation mail, it is on its way"}`
	for name, err := range map[string]error{
		"mail follows":      nil,
		"not registered":    accounts.ErrUserNotFound,
		"already confirmed": accounts.ErrAlreadyConfirmed,
		"token still valid": accounts.ErrTokenStillValid,
	} {
		t.Run(name, func(t *testing.T) {
			h := controller.New(stub{err}, ready, slog.New(slog.NewTextHandler(io.Discard, nil)))
			w := httptest.NewRecorder()
			h.ServeHTTP(w, httptest.NewRequestWithContext(t.Context(), "POST", "/confirmation-mails", strings.NewReader(`{"email":"ann@example.com"}`)))
			if got := strings.TrimSpace(w.Body.String()); w.Code != 202 || got != want {
				t.Errorf("got %d %s\nwant 202 %s", w.Code, got, want)
			}
		})
	}
}

// lister records the page it was asked for.
type lister struct {
	stub
	calls int
	after accounts.UserID
	limit int
	page  accountsuc.UserPage
}

func (l *lister) ListUsers(_ context.Context, after accounts.UserID, limit int) (accountsuc.UserPage, error) {
	l.calls++
	l.after, l.limit = after, limit
	return l.page, nil
}

func getUsers(t *testing.T, l *lister, query string) (status int, body string) {
	t.Helper()
	w := httptest.NewRecorder()
	h := controller.New(l, ready, slog.New(slog.NewTextHandler(io.Discard, nil)))
	h.ServeHTTP(w, httptest.NewRequestWithContext(t.Context(), "GET", "/users"+query, nil))
	return w.Code, strings.TrimSpace(w.Body.String())
}

func TestListUsersReadsCursorAndLimit(t *testing.T) {
	tests := map[string]struct {
		query string
		after accounts.UserID
		limit int
	}{
		"defaults":         {"", "", 50},
		"empty parameters": {"?limit=&cursor=", "", 50},
		"smallest limit":   {"?limit=1", "", 1},
		"largest limit":    {"?limit=100", "", 100},
		"cursor":           {"?cursor=azAZ09", "azAZ09", 50},
		"both":             {"?cursor=A1&limit=7", "A1", 7},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			var l lister
			if status, body := getUsers(t, &l, tt.query); status != 200 {
				t.Fatalf("got %d %s, want 200", status, body)
			}
			if l.after != tt.after || l.limit != tt.limit {
				t.Errorf("asked for %d users after %q, want %d after %q", l.limit, l.after, tt.limit, tt.after)
			}
		})
	}
}

func TestListUsersRejectsMalformedQuery(t *testing.T) {
	const (
		limit  = `"limit":"must be a whole number from 1 to 100"`
		cursor = `"cursor":"must contain only ASCII letters and digits"`
	)
	fields := func(s string) string { return `{"error":"invalid request","fields":{` + s + `}}` }
	tests := map[string]struct{ query, want string }{
		"limit too small":     {"?limit=0", fields(limit)},
		"limit negative":      {"?limit=-1", fields(limit)},
		"limit too large":     {"?limit=101", fields(limit)},
		"limit not a number":  {"?limit=ten", fields(limit)},
		"limit overflows":     {"?limit=99999999999999999999", fields(limit)},
		"cursor with a dash":  {"?cursor=a-b", fields(cursor)},
		"cursor with a space": {"?cursor=a+b", fields(cursor)},
		"cursor not ASCII":    {"?cursor=%C3%A9", fields(cursor)},
		"cursor not UTF-8":    {"?cursor=%FF", fields(cursor)},
		"cursor with a NUL":   {"?cursor=a%00", fields(cursor)},
		"both":                {"?limit=x&cursor=_", fields(cursor + "," + limit)},
		"bad escape":          {"?cursor=%zz", `{"error":"malformed query string"}`},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			var l lister
			if status, body := getUsers(t, &l, tt.query); status != 400 || body != tt.want {
				t.Errorf("got %d %s\nwant 400 %s", status, body, tt.want)
			}
			if l.calls != 0 {
				t.Error("the use case ran")
			}
		})
	}
}

func TestListUsersRendersPage(t *testing.T) {
	l := &lister{page: accountsuc.UserPage{
		Users: []accountsuc.UserView{{ID: "1", Name: "Ann", Confirmed: true}, {ID: "2", Name: "Bob"}},
		Next:  "2",
	}}
	const want = `{"users":[{"id":"1","name":"Ann","confirmed":true},{"id":"2","name":"Bob","confirmed":false}],"next":"2"}`
	if status, body := getUsers(t, l, ""); status != 200 || body != want {
		t.Errorf("got %d %s\nwant 200 %s", status, body, want)
	}
}
