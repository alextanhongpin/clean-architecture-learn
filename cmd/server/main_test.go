package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"slices"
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
	cfg := config{addr: taken.Addr().String(), mailOut: io.Discard}
	if err := run(t.Context(), slog.New(slog.NewJSONHandler(&logs, nil)), cfg); err == nil {
		t.Error("run() = nil, want an error")
	}
	if strings.Contains(logs.String(), "listening") {
		t.Errorf("logged a port that never opened: %s", logs.String())
	}
}

// This test needs no database.
func TestRunFailsWithoutDatabase(t *testing.T) {
	var logs strings.Builder
	cfg := config{
		addr:        "127.0.0.1:0",
		databaseURL: "postgres://ann:hunter2@127.0.0.1:1/example?sslmode=disable", // Nothing listens on port 1.
		mailOut:     io.Discard,
	}
	// If the server starts after all, it stops without an error at the deadline.
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	err := run(ctx, slog.New(slog.NewJSONHandler(&logs, nil)), cfg)
	if err == nil {
		t.Fatal("run() = nil, want an error")
	}
	if logs.String() != "" {
		t.Errorf("logged before the database was reached: %s", logs.String())
	}
	if strings.Contains(err.Error(), "hunter2") { // main logs this error.
		t.Errorf("the error contains the password: %v", err)
	}
}

func TestRunServesOnceListeningIsLogged(t *testing.T) {
	url, _ := startServer(t)
	call(t, http.MethodGet, url+"/users", "", http.StatusOK, nil)
	call(t, http.MethodGet, url+"/readyz", "", http.StatusOK, nil)
}

func TestRegisterAndConfirm(t *testing.T) {
	url, mail := startServer(t)

	var registered struct{ ID string }
	call(t, http.MethodPost, url+"/users", `{"name":"Ann","email":"ann@example.com"}`, http.StatusCreated, &registered)

	var token string
	if _, err := fmt.Fscanf(mail, "to ann@example.com: your confirmation token is %s\n", &token); err != nil {
		t.Fatalf("read confirmation mail: %v", err)
	}
	call(t, http.MethodPost, url+"/confirmations", `{"token":"`+token+`"}`, http.StatusOK, nil)

	type user struct {
		ID, Name  string
		Confirmed bool
	}
	var page struct {
		Users []user
		Next  string
	}
	call(t, http.MethodGet, url+"/users", "", http.StatusOK, &page)
	if want := []user{{ID: registered.ID, Name: "Ann", Confirmed: true}}; !slices.Equal(page.Users, want) || page.Next != "" {
		t.Errorf("GET /users = %+v, want %+v on the last page", page, want)
	}
	// A real user ID must pass the controller's check on cursors.
	call(t, http.MethodGet, url+"/users?cursor="+registered.ID, "", http.StatusOK, &page)
	if len(page.Users) != 0 {
		t.Errorf("GET /users after the last user = %+v, want no users", page.Users)
	}
}

// A client that sends nothing more must not keep its connection.
func TestSilentClientIsDisconnected(t *testing.T) {
	const partOfBody = "POST /users HTTP/1.1\r\nHost: localhost\r\nContent-Length: 100\r\n\r\n{"
	const wholeRequest = "GET /users HTTP/1.1\r\nHost: localhost\r\n\r\n"
	for name, sent := range map[string]string{"in a body": partOfBody, "after a request": wholeRequest} {
		t.Run(name, func(t *testing.T) {
			url, _ := startServerWith(t, config{readTimeout: 100 * time.Millisecond})
			conn, err := net.Dial("tcp", strings.TrimPrefix(url, "http://"))
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = conn.Close() }()
			if err := conn.SetDeadline(time.Now().Add(4 * time.Second)); err != nil {
				t.Fatal(err)
			}
			if _, err := io.WriteString(conn, sent); err != nil {
				t.Fatal(err)
			}
			if _, err := io.Copy(io.Discard, conn); err != nil { // Ends when the server disconnects.
				t.Errorf("the connection is still open after 4 seconds: %v", err)
			}
		})
	}
}

// startServer runs the server on a free port until the test ends. It returns the
// base URL and the mail output, which ends if the server runs for too long.
func startServer(t *testing.T) (url string, mail io.Reader) {
	t.Helper()
	return startServerWith(t, config{})
}

func startServerWith(t *testing.T, cfg config) (url string, mail io.Reader) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	logs, logWriter := io.Pipe()
	mailReader, mailWriter := io.Pipe()
	cfg.addr, cfg.mailOut = "127.0.0.1:0", mailWriter
	done := make(chan error, 1)
	go func() {
		err := run(ctx, slog.New(slog.NewJSONHandler(logWriter, nil)), cfg)
		_ = logWriter.Close()
		_ = mailWriter.Close()
		done <- err
	}()
	t.Cleanup(func() {
		cancel()
		_ = mailReader.Close() // Releases the relay if nobody read the mail.
		if err := <-done; err != nil {
			t.Errorf("run() after shutdown = %v, want nil", err)
		}
	})

	// Only the first line matters. Closing the pipe stops later logs from blocking.
	defer func() { _ = logs.Close() }()
	var line struct{ Msg, Addr string }
	if err := json.NewDecoder(logs).Decode(&line); err != nil {
		t.Fatal(err)
	}
	if line.Msg != "listening" {
		t.Fatalf("first log line is %q, want listening", line.Msg)
	}
	return "http://" + line.Addr, mailReader
}

// call sends a request, checks the status and decodes the response into out,
// unless out is nil.
func call(t *testing.T, method, url, body string, wantStatus int, out any) {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), method, url, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	// A spare connection left in the client pool can delay shutdown by 5 seconds.
	req.Close = true
	client := &http.Client{Timeout: 5 * time.Second}
	res, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != wantStatus {
		t.Fatalf("%s %s = %d, want %d", method, url, res.StatusCode, wantStatus)
	}
	if out == nil {
		return
	}
	if err := json.NewDecoder(res.Body).Decode(out); err != nil {
		t.Fatal(err)
	}
}
