// Package postgres keeps orders in Postgres.
package postgres

import (
	"context"
	"database/sql"
	_ "embed"
	"errors"
	"fmt"

	"github.com/alextanhongpin/clean-architecture-learn/docs/guide/examples/returns"
	"github.com/alextanhongpin/clean-architecture-learn/docs/guide/examples/returns/usecase"
)

var _ usecase.Store = (*DB)(nil)

// Schema creates the table.
//
//go:embed schema.sql
var Schema string

// DB stores orders in a database that has the Schema.
type DB struct{ pool *sql.DB }

// New returns a DB that uses pool.
func New(pool *sql.DB) *DB { return &DB{pool: pool} }

// OrderByID loads an order.
func (db *DB) OrderByID(ctx context.Context, id string) (*returns.Order, error) {
	row := returns.OrderState{ID: id}
	var delivered, returned sql.NullTime
	err := db.pool.QueryRowContext(ctx, `SELECT email, delivered_at, returned_at FROM orders WHERE id = $1`, id).
		Scan(&row.Email, &delivered, &returned)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, returns.ErrOrderNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("postgres: load order %q: %w", id, err)
	}
	row.DeliveredAt, row.ReturnedAt = delivered.Time, returned.Time
	return returns.RestoreOrder(row), nil
}

// SaveReturn stores the time of the return, unless there already is one.
func (db *DB) SaveReturn(ctx context.Context, order *returns.Order) error {
	row := order.State()
	result, err := db.pool.ExecContext(ctx, `UPDATE orders SET returned_at = $2 WHERE id = $1 AND returned_at IS NULL`, row.ID, row.ReturnedAt)
	if err != nil {
		return fmt.Errorf("postgres: return order %q: %w", row.ID, err)
	}
	changed, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("postgres: return order %q: %w", row.ID, err)
	}
	if changed == 0 {
		return returns.ErrAlreadyReturned
	}
	return nil
}
