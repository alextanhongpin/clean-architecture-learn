// Package postgres is the storage adapter for a Postgres database. It maps rows
// to domain types and constraint violations to domain errors, and keeps the
// outbox. It passes the same tests as adapter/memory, in adapter/storagetest.
package postgres

import (
	"context"
	"database/sql"
	"database/sql/driver"
	_ "embed"
	"errors"
	"fmt"
	"math/rand/v2"
	"time"

	"github.com/lib/pq"

	"github.com/alextanhongpin/clean-architecture-learn/internal/domain/accounts"
	accountsuc "github.com/alextanhongpin/clean-architecture-learn/internal/usecase/accounts"
	notificationsuc "github.com/alextanhongpin/clean-architecture-learn/internal/usecase/notifications"
)

// Compile-time checks that the adapter still satisfies its ports.
var (
	_ accountsuc.AccountStore = (*Tx)(nil)
	_ accountsuc.UserLister   = (*DB)(nil)
	_ notificationsuc.Store   = (*DB)(nil)
)

const (
	maxRuns  = 5 // How often InTx runs a callback in total.
	minDelay = 10 * time.Millisecond
	maxDelay = 50 * time.Millisecond

	// connectTimeout limits each new connection, unless the URL sets
	// connect_timeout. The driver ignores the context while it logs in, so a
	// database that does not answer would hang the caller.
	connectTimeout = 5 * time.Second
)

// errConflict means that another transaction changed a user after this one
// loaded it. InTx handles it, so callers only see it when InTx gives up.
var errConflict = errors.New("a user was changed by another transaction")

//go:embed schema.sql
var schema string

// schemaLock makes servers that start at the same time create the tables one
// after the other. IF NOT EXISTS alone does not prevent an error then.
const schemaLock = `SELECT pg_advisory_xact_lock(hashtextextended(current_schema() || ':schema', 0));`

// DB is a pool of connections to one database. All methods are safe for
// concurrent use.
type DB struct {
	pool *sql.DB
}

// Open connects to the database and creates missing tables. It does not change
// tables that exist. Call Close when done.
func Open(ctx context.Context, databaseURL string) (*DB, error) {
	cfg, err := pq.NewConfig(databaseURL)
	if err != nil {
		// The cause can repeat a part of the URL, such as the password.
		return nil, errors.New("postgres: the database URL is not valid. Use postgres://user:password@host:5432/name, and percent-encode special characters in the password")
	}
	if cfg.ConnectTimeout == 0 {
		cfg.ConnectTimeout = connectTimeout
	}
	connector, err := pq.NewConnectorConfig(cfg)
	if err != nil {
		return nil, fmt.Errorf("postgres: configure driver: %w", err)
	}
	pool := sql.OpenDB(connector)
	// Statements sent together run in one transaction, so the lock is held until
	// the tables exist.
	if _, err := pool.ExecContext(ctx, schemaLock+schema); err != nil {
		_ = pool.Close()
		return nil, fmt.Errorf("postgres: create tables: %w", err)
	}
	return &DB{pool}, nil
}

// Ping returns an error if the database cannot be reached.
func (db *DB) Ping(ctx context.Context) error {
	if err := db.pool.PingContext(ctx); err != nil {
		return fmt.Errorf("postgres: ping: %w", err)
	}
	return nil
}

// Close closes all connections.
func (db *DB) Close() error { return db.pool.Close() }

// Tx is one run of a transaction. It must not be used after the callback of InTx
// has returned.
type Tx struct {
	sql      *sql.Tx
	versions map[accounts.UserID]int64 // Of each user loaded or created here.
	err      error                     // The first error that a method returned.
}

// remember keeps the first error, so that InTx can refuse to commit after it.
func (tx *Tx) remember(err *error) {
	if tx.err == nil {
		tx.err = *err
	}
}

// InTx runs fn in a transaction, which it commits only if fn returns nil. If fn
// returns nil although a method of Tx returned an error, InTx returns that error
// and stores nothing.
//
// If another transaction changed a user that fn updates, InTx rolls back and runs
// fn again, up to maxRuns times in total, so fn must be safe to repeat.
func (db *DB) InTx(ctx context.Context, fn func(context.Context, *Tx) error) error {
	for run := 1; ; run++ {
		err := db.runOnce(ctx, fn)
		if !errors.Is(err, errConflict) {
			return err
		}
		if run == maxRuns {
			return fmt.Errorf("postgres: gave up after %d runs: %w", maxRuns, err)
		}
		// The delay is random, so that two transactions do not collide again.
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(minDelay + rand.N(maxDelay-minDelay)):
		}
	}
}

func (db *DB) runOnce(ctx context.Context, fn func(context.Context, *Tx) error) error {
	sqlTx, err := db.pool.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return fmt.Errorf("postgres: begin: %w", err)
	}
	defer func() { _ = sqlTx.Rollback() }() // Does nothing after a commit.

	tx := &Tx{sql: sqlTx, versions: make(map[accounts.UserID]int64)}
	err = fn(ctx, tx)
	if errors.Is(tx.err, errConflict) {
		return tx.err // Run again, even if fn replaced the error.
	}
	if err != nil {
		return err
	}
	if tx.err != nil {
		return tx.err
	}
	if err := sqlTx.Commit(); err != nil {
		return fmt.Errorf("postgres: commit: %w", err)
	}
	return nil
}

// contextError returns err, and makes it match ctx.Err() if err was caused by the
// end of ctx. The driver returns errors of its own then: Postgres reports the
// cancelled statement, and the connection or transaction can no longer be used.
func contextError(ctx context.Context, err error) error {
	if err == nil || ctx.Err() == nil || errors.Is(err, ctx.Err()) {
		return err
	}
	pqErr := new(pq.Error)
	cancelled := errors.As(err, &pqErr) && pqErr.Code == "57014"
	if cancelled || errors.Is(err, driver.ErrBadConn) || errors.Is(err, sql.ErrTxDone) {
		return fmt.Errorf("%w: %w", ctx.Err(), err)
	}
	return err
}

// violates reports whether err is a violation of the named unique constraint.
func violates(err error, constraint string) bool {
	pqErr := new(pq.Error)
	return errors.As(err, &pqErr) && pqErr.Code == "23505" && pqErr.Constraint == constraint
}
