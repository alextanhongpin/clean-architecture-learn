package postgres

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/alextanhongpin/clean-architecture-learn/internal/domain/accounts"
	"github.com/alextanhongpin/clean-architecture-learn/internal/domain/notifications"
)

// RelayLockKey is the SQL expression for the key of the advisory lock that Relay
// holds. Advisory locks belong to a whole database, so the key contains the
// schema. It is exported so that a test can hold the same lock.
const RelayLockKey = `hashtextextended(current_schema() || ':outbox', 0)`

// The stored form of an event. Changing it breaks events that are already stored.
const (
	typeUserRegistered        = "user_registered"
	typeConfirmationRequested = "confirmation_requested"
	typeEmailConfirmed        = "email_confirmed"
)

type payload struct {
	UserID accounts.UserID `json:"user_id"`
}

func encodeEvent(event accounts.Event) (eventType string, data []byte, err error) {
	var p payload
	switch e := event.(type) {
	case accounts.UserRegistered:
		eventType, p.UserID = typeUserRegistered, e.UserID
	case accounts.ConfirmationRequested:
		eventType, p.UserID = typeConfirmationRequested, e.UserID
	case accounts.EmailConfirmed:
		eventType, p.UserID = typeEmailConfirmed, e.UserID
	default:
		return "", nil, fmt.Errorf("unknown event %T", event)
	}
	data, err = json.Marshal(p)
	return eventType, data, err
}

func decodeEvent(eventType string, data []byte) (accounts.Event, error) {
	var p payload
	if err := json.Unmarshal(data, &p); err != nil {
		return nil, err
	}
	switch eventType {
	case typeUserRegistered:
		return accounts.UserRegistered{UserID: p.UserID}, nil
	case typeConfirmationRequested:
		return accounts.ConfirmationRequested{UserID: p.UserID}, nil
	case typeEmailConfirmed:
		return accounts.EmailConfirmed{UserID: p.UserID}, nil
	default:
		return nil, fmt.Errorf("unknown event type %q", eventType)
	}
}

// AppendEvents adds events to the outbox. They become visible to Relay when the
// transaction commits.
func (tx *Tx) AppendEvents(ctx context.Context, events ...accounts.Event) (err error) {
	defer tx.remember(&err)
	for _, event := range events {
		eventType, data, err := encodeEvent(event)
		if err != nil {
			return fmt.Errorf("postgres: append event: %w", err)
		}
		if _, err := tx.sql.ExecContext(ctx, `INSERT INTO outbox (type, payload) VALUES ($1, $2)`, eventType, data); err != nil {
			return fmt.Errorf("postgres: append event: %w", err)
		}
	}
	return nil
}

// Relay hands each outbox event and its ID to handle, lowest ID first, and
// removes it once handle succeeds. It stops at the first error, leaving that
// event for the next call, so delivery is at least once and handle must be
// idempotent. Errors from handle are returned as they are, except that an error
// of the driver matches ctx.Err() if it was caused by the end of ctx.
//
// Only one Relay works on an outbox at a time, also across processes. While
// another one does, Relay returns nil without calling handle.
func (db *DB) Relay(ctx context.Context, handle func(context.Context, notifications.EventID, accounts.Event) error) (err error) {
	defer func() { err = contextError(ctx, err) }() // Runs after the lock is released.

	// The lock belongs to the connection. If the connection is lost, so is the
	// lock, and the next statement here fails.
	conn, err := db.pool.Conn(ctx)
	if err != nil {
		return fmt.Errorf("postgres: relay: %w", err)
	}
	defer conn.Close()

	var locked bool
	if err := conn.QueryRowContext(ctx, `SELECT pg_try_advisory_lock(`+RelayLockKey+`)`).Scan(&locked); err != nil {
		discard(conn) // The lock may have been taken before the error.
		return fmt.Errorf("postgres: take relay lock: %w", err)
	}
	if !locked {
		return nil
	}
	defer func() {
		// Release the lock even if ctx has ended.
		_, unlockErr := conn.ExecContext(context.WithoutCancel(ctx), `SELECT pg_advisory_unlock(`+RelayLockKey+`)`)
		if unlockErr != nil {
			discard(conn)
			if err == nil {
				err = fmt.Errorf("postgres: release relay lock: %w", unlockErr)
			}
		}
	}()

	for {
		var id notifications.EventID
		var eventType string
		var data []byte
		err := conn.QueryRowContext(ctx, `SELECT id, type, payload FROM outbox ORDER BY id LIMIT 1`).Scan(&id, &eventType, &data)
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("postgres: read outbox: %w", err)
		}
		event, err := decodeEvent(eventType, data)
		if err != nil {
			return fmt.Errorf("postgres: read event %d: %w", id, err)
		}
		if err := handle(ctx, id, event); err != nil {
			return err
		}
		if _, err := conn.ExecContext(ctx, `DELETE FROM outbox WHERE id = $1`, id); err != nil {
			return fmt.Errorf("postgres: remove event %d: %w", id, err)
		}
	}
}

// discard closes the connection instead of returning it to the pool, so that
// Postgres releases a lock it may still hold.
func discard(conn *sql.Conn) {
	_ = conn.Raw(func(any) error { return driver.ErrBadConn })
}
