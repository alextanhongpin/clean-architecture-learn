package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/alextanhongpin/clean-architecture-learn/internal/domain/notifications"
)

// FindNotification returns the result for an event, if there is one.
func (db *DB) FindNotification(ctx context.Context, id notifications.EventID) (n notifications.Notification, found bool, err error) {
	err = db.pool.QueryRowContext(ctx, `SELECT event_id, result, recorded_at FROM notifications WHERE event_id = $1`, id).
		Scan(&n.EventID, &n.Result, &n.RecordedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return notifications.Notification{}, false, nil
	}
	if err != nil {
		return notifications.Notification{}, false, fmt.Errorf("postgres: find result of event %d: %w", id, err)
	}
	n.RecordedAt = n.RecordedAt.UTC()
	return n, true, nil
}

// SaveNotification stores the result for an event. A second result for the same
// event is a bug in the caller, so it is not a domain error.
func (db *DB) SaveNotification(ctx context.Context, n notifications.Notification) error {
	_, err := db.pool.ExecContext(ctx, `INSERT INTO notifications (event_id, result, recorded_at) VALUES ($1, $2, $3)`,
		n.EventID, n.Result, n.RecordedAt)
	if err != nil {
		return fmt.Errorf("postgres: save result of event %d: %w", n.EventID, err)
	}
	return nil
}
