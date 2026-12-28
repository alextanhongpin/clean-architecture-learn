package controller_test

import (
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/alextanhongpin/clean-architecture-learn/internal/controller"
	"github.com/alextanhongpin/clean-architecture-learn/internal/domain/accounts"
)

// limited is an API with fresh limits. It runs in a synctest bubble, whose clock
// jumps ahead, so nothing waits.
type limited struct{ http.Handler }

func newLimited(err error) limited {
	return limited{controller.New(stub{err}, ready, slog.New(slog.NewTextHandler(io.Discard, nil)))}
}

func (h limited) ask(t *testing.T, client, email string) *httptest.ResponseRecorder {
	t.Helper()
	w := httptest.NewRecorder()
	r := httptest.NewRequestWithContext(t.Context(), "POST", "/confirmation-mails", strings.NewReader(`{"email":"`+email+`"}`))
	r.RemoteAddr = client
	h.ServeHTTP(w, r)
	return w
}

func (h limited) want(t *testing.T, client, email string, status int) {
	t.Helper()
	if w := h.ask(t, client, email); w.Code != status {
		t.Errorf("%s asking for %s = %d %s, want %d", client, email, w.Code, w.Body, status)
	}
}

// The answer must not depend on who is registered, also when it is a refusal.
func TestOneMailPerAddress(t *testing.T) {
	for name, err := range map[string]error{
		"mail follows":      nil,
		"not registered":    accounts.ErrUserNotFound,
		"already confirmed": accounts.ErrAlreadyConfirmed,
		"token still valid": accounts.ErrTokenStillValid,
	} {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				h := newLimited(err)
				h.want(t, "192.0.2.1:1000", "ann@example.com", 202)
				time.Sleep(500 * time.Millisecond)

				w := h.ask(t, "192.0.2.2:1000", "Ann@example.com") // Another client, the same inbox.
				const want = `{"error":"too many requests: try again in 60 seconds"}`
				if got := strings.TrimSpace(w.Body.String()); w.Code != 429 || got != want {
					t.Errorf("got %d %s\nwant 429 %s", w.Code, got, want)
				}
				if got := w.Header().Get("Retry-After"); got != "60" {
					t.Errorf("Retry-After = %q, want 60", got)
				}
				h.want(t, "192.0.2.1:1000", "bob@example.com", 202)

				time.Sleep(59500*time.Millisecond - 1)
				h.want(t, "192.0.2.1:1000", "ann@example.com", 429)
				time.Sleep(1)
				h.want(t, "192.0.2.1:1000", "ann@example.com", 202)
			})
		})
	}
}

func TestRequestsPerClient(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		h := newLimited(nil)
		n := 0
		// Each request is for another address, so only the limit for clients counts.
		ask := func(client string, status int) {
			t.Helper()
			n++
			h.want(t, client, fmt.Sprintf("user%d@example.com", n), status)
		}
		for port := range 10 {
			ask(fmt.Sprintf("192.0.2.1:%d", 1000+port), 202)
		}
		ask("192.0.2.1:2000", 429)
		ask("192.0.2.2:2000", 202)

		// A refused request does not count, neither for the client nor for the address.
		h.want(t, "192.0.2.1:2000", "ann@example.com", 429)
		h.want(t, "192.0.2.2:2000", "ann@example.com", 202)

		time.Sleep(6 * time.Second)
		ask("192.0.2.1:2000", 202)
		ask("192.0.2.1:2000", 429)

		time.Sleep(time.Hour)
		for range 10 {
			ask("192.0.2.1:2000", 202)
		}
		ask("192.0.2.1:2000", 429)
	})
}

func TestClientsAreToldApart(t *testing.T) {
	const first = "[2001:db8:0:1::1]:1000"
	for client, status := range map[string]int{
		"[2001:db8:0:1:ffff::2]:1000": 429, // The same /64 network.
		"[2001:db8:0:2::1]:1000":      202,
		"192.0.2.1:1000":              202,
	} {
		t.Run(client, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				h := newLimited(nil)
				for i := range 10 {
					h.want(t, first, fmt.Sprintf("user%d@example.com", i), 202)
				}
				h.want(t, client, "ann@example.com", status)
			})
		})
	}
}

// Other routes have no limit.
func TestRegisterIsNotLimited(t *testing.T) {
	h := newLimited(nil)
	for range 20 {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequestWithContext(t.Context(), "POST", "/users", strings.NewReader(`{"name":"Ann","email":"ann@example.com"}`)))
		if w.Code != 201 {
			t.Fatalf("got %d %s, want 201", w.Code, w.Body)
		}
	}
}
