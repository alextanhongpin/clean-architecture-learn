package controller_test

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/alextanhongpin/clean-architecture-learn/internal/controller"
)

func ready(context.Context) error { return nil }

func TestHealth(t *testing.T) {
	down := func(context.Context) error { return errors.New("dsn=secret") }
	tests := map[string]struct {
		path   string
		ready  func(context.Context) error
		status int
		want   string
	}{
		"live":                   {"/livez", ready, 200, `{"status":"ok"}`},
		"live, without database": {"/livez", down, 200, `{"status":"ok"}`},
		"ready":                  {"/readyz", ready, 200, `{"status":"ok"}`},
		"not ready":              {"/readyz", down, 503, `{"error":"not ready"}`},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			var logs bytes.Buffer
			w := httptest.NewRecorder()
			controller.New(stub{}, tt.ready, slog.New(slog.NewTextHandler(&logs, nil))).
				ServeHTTP(w, httptest.NewRequestWithContext(t.Context(), "GET", tt.path, nil))
			if got := strings.TrimSpace(w.Body.String()); w.Code != tt.status || got != tt.want {
				t.Errorf("GET %s = %d %s, want %d %s", tt.path, w.Code, got, tt.status, tt.want)
			}
			if logged := strings.Contains(logs.String(), "dsn=secret"); logged != (tt.status == 503) {
				t.Errorf("the reason is logged = %t: %s", logged, logs.String())
			}
		})
	}
}

func TestReadyCheckHasTimeLimit(t *testing.T) {
	var limited bool
	check := func(ctx context.Context) error {
		_, limited = ctx.Deadline()
		return nil
	}
	controller.New(stub{}, check, slog.New(slog.DiscardHandler)).
		ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(t.Context(), "GET", "/readyz", nil))
	if !limited {
		t.Error("the check has no time limit")
	}
}
