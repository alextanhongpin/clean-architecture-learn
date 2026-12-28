package main

import (
	"bufio"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/alextanhongpin/clean-architecture-learn/internal/adapter/postgres/pgtest"
	"github.com/alextanhongpin/clean-architecture-learn/internal/controller"
)

// runAsServer is the environment variable that turns the test binary into the
// server, so that a test can kill a real process.
const runAsServer = "TEST_RUN_AS_SERVER"

func TestMain(m *testing.M) {
	if os.Getenv(runAsServer) == "" {
		os.Exit(m.Run())
	}
	// Stdin ends when the test process does, even if that was killed and could not
	// clean up. Do not outlive it.
	go func() {
		_, _ = io.Copy(io.Discard, os.Stdin)
		os.Exit(1)
	}()
	main()
}

// C5: an event that was saved but not delivered survives the process.
func TestEventSurvivesKill(t *testing.T) {
	databaseURL := pgtest.Schema(t)
	raw := pgtest.Connect(t, databaseURL)
	release := pgtest.HoldRelayLock(t, databaseURL) // Nothing is delivered until release.

	first := startProcess(t, databaseURL)
	call(t, http.MethodPost, first.url+"/users", `{"name":"Ann","email":"ann@example.com"}`, http.StatusCreated, nil)
	if n := count(t, raw, "outbox"); n != 1 {
		t.Fatalf("the outbox holds %d events, want 1", n)
	}
	if mail := first.kill(t); mail != "" {
		t.Fatalf("the first server sent %q, want no mail before it was killed", mail)
	}
	release()

	second := startProcess(t, databaseURL)
	var token string
	if _, err := fmt.Fscanf(second.mail, "to ann@example.com: your confirmation token is %s\n", &token); err != nil {
		t.Fatalf("read confirmation mail after the restart: %v", err)
	}
	call(t, http.MethodPost, second.url+"/confirmations", `{"token":"`+token+`"}`, http.StatusOK, nil)
	var page struct{ Users []struct{ Confirmed bool } }
	call(t, http.MethodGet, second.url+"/users", "", http.StatusOK, &page)
	if len(page.Users) != 1 || !page.Users[0].Confirmed {
		t.Errorf("GET /users = %+v, want one confirmed user", page.Users)
	}
}

// process is a server in a process of its own.
type process struct {
	cmd  *exec.Cmd
	url  string
	mail *bufio.Reader // Its stdout.
	logs buffer
}

// startProcess starts the server and waits until it listens. It is killed when the
// test ends, or after 15 seconds. That ends its output, so reading cannot hang.
func startProcess(t *testing.T, databaseURL string) *process {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	p := &process{cmd: exec.CommandContext(ctx, os.Args[0])}
	p.cmd.Env = append(os.Environ(), runAsServer+"=1", "ADDR=127.0.0.1:0", "DATABASE_URL="+databaseURL)
	_, stdinErr := p.cmd.StdinPipe() // Closed when this process ends. See TestMain.
	stdout, stdoutErr := p.cmd.StdoutPipe()
	stderr, stderrErr := p.cmd.StderrPipe()
	for _, err := range []error{stdinErr, stdoutErr, stderrErr, p.cmd.Start()} {
		if err != nil {
			cancel()
			t.Fatal(err)
		}
	}
	p.mail = bufio.NewReader(stdout)

	logs := bufio.NewReader(stderr)
	line, readErr := logs.ReadBytes('\n')
	_, _ = p.logs.Write(line)
	logsDone := make(chan struct{})
	go func() {
		defer close(logsDone)
		_, _ = io.Copy(&p.logs, logs) // Keeps the server from blocking on a full pipe.
	}()
	t.Cleanup(func() {
		cancel() // Kills it, unless it has ended.
		<-logsDone
		_ = p.cmd.Wait() // Returns an error, because the process was killed.
		if t.Failed() {
			t.Logf("log of server process %d:\n%s", p.cmd.Process.Pid, p.logs.String())
		}
	})

	var first struct{ Msg, Addr string }
	if err := json.Unmarshal(line, &first); err != nil || first.Msg != "listening" {
		t.Fatalf("first log line is %q (%v), want listening", line, readErr)
	}
	p.url = "http://" + first.Addr
	return p
}

// kill stops the process with SIGKILL and returns the mail it had not read yet.
func (p *process) kill(t *testing.T) (mail string) {
	t.Helper()
	if err := p.cmd.Process.Kill(); err != nil {
		t.Fatalf("the server ended before it was killed: %v", err)
	}
	rest, err := io.ReadAll(p.mail) // Ends when the process has.
	if err != nil {
		t.Fatal(err)
	}
	return string(rest)
}

func TestReadyFollowsDatabase(t *testing.T) {
	db, err := openStorage(t.Context(), pgtest.Schema(t))
	if err != nil {
		t.Fatal(err)
	}
	api := controller.New(nil, db.ping, slog.New(slog.DiscardHandler))
	check := func(want int) {
		t.Helper()
		w := httptest.NewRecorder()
		api.ServeHTTP(w, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/readyz", nil))
		if w.Code != want {
			t.Errorf("GET /readyz = %d, want %d", w.Code, want)
		}
	}
	check(http.StatusOK)
	if err := db.close(); err != nil {
		t.Fatal(err)
	}
	check(http.StatusServiceUnavailable)
}

// Shutdown must not close the database under a request or a delivery that is
// still running.
func TestShutdownFinishesBeforeClosingDatabase(t *testing.T) {
	databaseURL := pgtest.Schema(t)
	raw := pgtest.Connect(t, databaseURL)
	mailReader, mailWriter := io.Pipe() // The delivery hangs until the mail is read.
	limit := time.AfterFunc(10*time.Second, func() { _ = mailReader.Close() })
	defer limit.Stop()
	defer func() { _ = mailReader.Close() }()
	s := startOnPostgres(t, databaseURL, mailWriter)

	call(t, http.MethodPost, s.url+"/users", `{"name":"Ann","email":"ann@example.com"}`, http.StatusCreated, nil)
	first := make([]byte, 1)
	if _, err := io.ReadFull(mailReader, first); err != nil { // The delivery has started.
		t.Fatal(err)
	}

	// A request whose body has not arrived.
	conn, err := net.Dial("tcp", strings.TrimPrefix(s.url, "http://"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close() }()
	if err := conn.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
		t.Fatal(err)
	}
	body := `{"name":"Bob","email":"bob@example.com"}`
	fmt.Fprintf(conn, "POST /users HTTP/1.1\r\nHost: localhost\r\nExpect: 100-continue\r\nContent-Length: %d\r\n\r\n", len(body))
	res := bufio.NewReader(conn)
	if line, err := res.ReadString('\n'); err != nil || !strings.Contains(line, " 100 ") { // The handler waits for the body.
		t.Fatalf("got %q, %v, want 100 Continue", line, err)
	}
	if _, err := res.ReadString('\n'); err != nil {
		t.Fatal(err)
	}

	s.stop()
	select {
	case err := <-s.done:
		t.Fatalf("run() = %v before the request and the delivery finished", err)
	case <-time.After(50 * time.Millisecond):
	}

	fmt.Fprint(conn, body)
	if line, err := res.ReadString('\n'); err != nil || !strings.Contains(line, " 201 ") {
		t.Errorf("the open request got %q, %v, want 201", line, err)
	}
	if n := count(t, raw, "users"); n != 2 {
		t.Errorf("%d users are stored, want 2", n)
	}
	select {
	case err := <-s.done:
		t.Fatalf("run() = %v before the delivery finished", err)
	case <-time.After(50 * time.Millisecond):
	}

	go func() { _, _ = io.Copy(io.Discard, mailReader) }()
	s.waitForCleanStop(t)
}

func TestShutdownDuringStatementLogsNoError(t *testing.T) {
	databaseURL := pgtest.Schema(t)
	s := startOnPostgres(t, databaseURL, io.Discard)
	raw := pgtest.Connect(t, databaseURL)
	lock, err := raw.BeginTx(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = lock.Rollback() }()
	if _, err := lock.ExecContext(t.Context(), `LOCK TABLE outbox`); err != nil {
		t.Fatal(err)
	}
	waitUntil(t, "the relay waits for the outbox", func() bool {
		var n int
		if err := raw.QueryRowContext(t.Context(), `SELECT count(*) FROM pg_locks WHERE NOT granted AND relation = 'outbox'::regclass`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n > 0
	})
	s.stop()
	s.waitForCleanStop(t)
}

// server is run in this process, on Postgres.
type server struct {
	url  string
	stop context.CancelFunc
	done chan error // The result of run.
	logs buffer
}

func startOnPostgres(t *testing.T, databaseURL string, mailOut io.Writer) *server {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	t.Cleanup(cancel)
	s := &server{stop: cancel, done: make(chan error, 1)}
	go func() {
		s.done <- run(ctx, slog.New(slog.NewJSONHandler(&s.logs, nil)), config{addr: "127.0.0.1:0", databaseURL: databaseURL, mailOut: mailOut})
	}()
	waitUntil(t, "the server listens", func() bool { return strings.Contains(s.logs.String(), "\n") })
	var first struct{ Msg, Addr string }
	if err := json.NewDecoder(strings.NewReader(s.logs.String())).Decode(&first); err != nil || first.Msg != "listening" {
		t.Fatalf("logs = %s, want listening first", s.logs.String())
	}
	s.url = "http://" + first.Addr
	return s
}

func (s *server) waitForCleanStop(t *testing.T) {
	t.Helper()
	select {
	case err := <-s.done:
		if err != nil {
			t.Errorf("run() = %v, want nil", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the server did not stop")
	}
	if strings.Contains(s.logs.String(), "ERROR") {
		t.Errorf("a normal shutdown logged an error: %s", s.logs.String())
	}
}

func waitUntil(t *testing.T, what string, done func() bool) {
	t.Helper()
	for deadline := time.Now().Add(10 * time.Second); !done(); time.Sleep(5 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatalf("waited too long until %s", what)
		}
	}
}

func count(t *testing.T, db *sql.DB, table string) (n int) {
	t.Helper()
	if err := db.QueryRowContext(t.Context(), `SELECT count(*) FROM `+table).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}
