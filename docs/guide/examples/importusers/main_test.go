package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alextanhongpin/clean-architecture-learn/internal/adapter/postgres"
	"github.com/alextanhongpin/clean-architecture-learn/internal/adapter/postgres/pgtest"
	"github.com/alextanhongpin/clean-architecture-learn/internal/domain/accounts"
	"github.com/alextanhongpin/clean-architecture-learn/internal/domain/notifications"
)

func TestImportTwice(t *testing.T) {
	url := pgtest.Schema(t)
	path := filepath.Join(t.TempDir(), "users.csv")
	if err := os.WriteFile(path, []byte("Ann,ann@example.com\nBob,bob@example.com\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"2 registered, 0 refused\n",
		"line 1: conflict: email is taken\nline 2: conflict: email is taken\n0 registered, 2 refused\n",
	} {
		var out strings.Builder
		if err := run(t.Context(), url, []string{path}, &out); err != nil {
			t.Fatal(err)
		}
		if out.String() != want {
			t.Errorf("printed %q, want %q", out.String(), want)
		}
	}

	// Each user left one event, for the server to send a mail.
	db, err := postgres.Open(t.Context(), url)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	events := 0
	err = db.Relay(t.Context(), func(_ context.Context, _ notifications.EventID, event accounts.Event) error {
		if _, ok := event.(accounts.UserRegistered); ok {
			events++
		}
		return nil
	})
	if err != nil || events != 2 {
		t.Errorf("found %d UserRegistered events, %v, want 2", events, err)
	}
}

func TestRunNeedsDatabaseAndFile(t *testing.T) {
	for _, tt := range []struct {
		url  string
		args []string
	}{{"", []string{"users.csv"}}, {"postgres://localhost", nil}} {
		if err := run(t.Context(), tt.url, tt.args, new(strings.Builder)); err == nil || !strings.HasPrefix(err.Error(), "usage:") {
			t.Errorf("run(%q, %q) = %v, want the usage", tt.url, tt.args, err)
		}
	}
}
