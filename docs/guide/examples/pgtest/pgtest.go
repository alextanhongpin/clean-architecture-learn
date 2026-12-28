// Package pgtest helps tests that need a Postgres database. The database is
// named by TEST_DATABASE_URL.
package pgtest

import (
	"context"
	"crypto/rand"
	"database/sql"
	"net/url"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	_ "github.com/lib/pq" // Registers the "postgres" driver.
)

const timeout = 10 * time.Second

// Schema creates an empty schema for one test and returns a database URL that
// uses it. The schema is dropped when the test ends.
//
// It skips the test when TEST_DATABASE_URL is not set, and fails it when the
// database cannot be reached.
func Schema(t testing.TB) string {
	t.Helper()
	base := os.Getenv("TEST_DATABASE_URL")
	if base == "" {
		t.Skip("skipped: this test needs Postgres. Set TEST_DATABASE_URL")
	}
	u, err := url.Parse(base)
	if err != nil || (u.Scheme != "postgres" && u.Scheme != "postgresql") {
		t.Fatal("TEST_DATABASE_URL must be a URL that starts with postgres://")
	}

	db := Connect(t, base)
	name := "test_" + strings.ToLower(rand.Text()) // Needs no quotes in SQL.
	exec(t, db, "CREATE SCHEMA "+name)
	t.Cleanup(func() { exec(t, db, "DROP SCHEMA "+name+" CASCADE") })

	query := u.Query()
	query.Set("search_path", name)
	u.RawQuery = query.Encode()
	return u.String()
}

// Connect opens databaseURL for SQL that the adapter does not offer. The
// connection is closed when the test ends.
func Connect(t testing.TB, databaseURL string) *sql.DB {
	t.Helper()
	db, err := sql.Open("postgres", databaseURL)
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		t.Fatalf("cannot reach the test database: %v", err)
	}
	return db
}

// HoldLock takes the advisory lock with a key, which is an SQL expression, until
// release is called or the test ends. It fails after waiting for 10 seconds.
func HoldLock(t testing.TB, databaseURL, key string) (release func()) {
	t.Helper()
	db := Connect(t, databaseURL)
	db.SetMaxOpenConns(1) // The lock belongs to one connection.
	exec(t, db, "SELECT pg_advisory_lock("+key+")")

	release = sync.OnceFunc(func() {
		exec(t, db, "SELECT pg_advisory_unlock("+key+")")
	})
	t.Cleanup(release)
	return release
}

// exec does not use t.Context, which has ended when cleanup functions run.
func exec(t testing.TB, db *sql.DB, query string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	if _, err := db.ExecContext(ctx, query); err != nil {
		t.Fatalf("%s: %v", query, err)
	}
}
