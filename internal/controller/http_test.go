package controller_test

import (
	"context"
	"errors"
	"io"
	"iter"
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
func (s stub) ConfirmEmail(context.Context, accounts.Token) error { return s.err }
func (s stub) ListUsers(context.Context) iter.Seq2[accountsuc.UserView, error] {
	return func(yield func(accountsuc.UserView, error) bool) {
		if s.err != nil {
			yield(accountsuc.UserView{}, s.err)
		}
	}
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
		"empty list":      {"GET", "/users", "", nil, 200, `[]`},
		"list fails":      {"GET", "/users", "", errors.New("down"), 500, `{"error":"internal error"}`},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			h := controller.New(stub{tt.err}, slog.New(slog.NewTextHandler(io.Discard, nil)))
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
