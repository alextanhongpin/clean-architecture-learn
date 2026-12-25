package main

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestRunDoesNotLogListeningWhenPortIsTaken(t *testing.T) {
	taken, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = taken.Close() }()

	var logs strings.Builder
	if err := run(t.Context(), slog.New(slog.NewJSONHandler(&logs, nil)), taken.Addr().String()); err == nil {
		t.Error("run() = nil, want an error")
	}
	if strings.Contains(logs.String(), "listening") {
		t.Errorf("logged a port that never opened: %s", logs.String())
	}
}

func TestRunServesOnceListeningIsLogged(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	logs, w := io.Pipe()
	done := make(chan error, 1)
	go func() {
		err := run(ctx, slog.New(slog.NewJSONHandler(w, nil)), "127.0.0.1:0")
		w.CloseWithError(io.EOF)
		done <- err
	}()

	var line struct{ Msg, Addr string }
	if err := json.NewDecoder(logs).Decode(&line); err != nil {
		t.Fatal(err)
	}
	if line.Msg != "listening" {
		t.Fatalf("first log line is %q, want listening", line.Msg)
	}
	res, err := http.Get("http://" + line.Addr + "/users")
	if err != nil {
		t.Fatal(err)
	}
	_ = res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Errorf("GET /users = %d, want 200", res.StatusCode)
	}

	cancel()
	if err := <-done; err != nil {
		t.Errorf("run() after shutdown = %v, want nil", err)
	}
}
