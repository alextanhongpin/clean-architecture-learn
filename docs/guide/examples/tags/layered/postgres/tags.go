// Package postgres keeps tags in Postgres.
package postgres

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/alextanhongpin/clean-architecture-learn/docs/guide/examples/tags/layered"
	"github.com/alextanhongpin/clean-architecture-learn/docs/guide/examples/tags/layered/usecase"
)

var _ usecase.Store = (*DB)(nil)

// DB stores tags.
type DB struct{ pool *sql.DB }

// New returns a DB that uses pool.
func New(pool *sql.DB) *DB { return &DB{pool: pool} }

// ListTags returns all tags, sorted by name.
func (db *DB) ListTags(ctx context.Context) ([]layered.Tag, error) {
	rows, err := db.pool.QueryContext(ctx, `SELECT id, name FROM tags ORDER BY name`)
	if err != nil {
		return nil, fmt.Errorf("postgres: list tags: %w", err)
	}
	defer rows.Close()
	var tags []layered.Tag
	for rows.Next() {
		var t layered.Tag
		if err := rows.Scan(&t.ID, &t.Name); err != nil {
			return nil, fmt.Errorf("postgres: list tags: %w", err)
		}
		tags = append(tags, t)
	}
	return tags, rows.Err()
}

// RenameTag changes the name of a tag.
func (db *DB) RenameTag(ctx context.Context, id int64, name string) error {
	result, err := db.pool.ExecContext(ctx, `UPDATE tags SET name = $2 WHERE id = $1`, id, name)
	if err != nil {
		return fmt.Errorf("postgres: rename tag: %w", err)
	}
	if n, _ := result.RowsAffected(); n == 0 {
		return layered.ErrTagNotFound
	}
	return nil
}
