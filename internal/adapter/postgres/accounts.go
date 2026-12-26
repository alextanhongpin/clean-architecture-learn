package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/alextanhongpin/clean-architecture-learn/internal/domain/accounts"
	accountsuc "github.com/alextanhongpin/clean-architecture-learn/internal/usecase/accounts"
)

const selectUser = `SELECT id, name, email, token_hash, token_issued_at, confirmed_at, version FROM users `

// CreateUser inserts a user. The database decides whether the email is taken. A
// duplicate ID is a bug in the caller, so it is not a domain error.
func (tx *Tx) CreateUser(ctx context.Context, user *accounts.User) (err error) {
	defer tx.remember(&err)
	row := user.State()
	var version int64
	err = tx.sql.QueryRowContext(ctx, `
		INSERT INTO users (id, name, email, token_hash, token_issued_at, confirmed_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING version`,
		row.ID, row.Name, row.Email, nullHash(row.TokenHash), nullTime(row.TokenIssuedAt), nullTime(row.ConfirmedAt),
	).Scan(&version)
	if err != nil {
		return userError("create", row.ID, err)
	}
	tx.versions[row.ID] = version
	return nil
}

// UserByID finds the user with an ID.
func (tx *Tx) UserByID(ctx context.Context, id accounts.UserID) (_ *accounts.User, err error) {
	defer tx.remember(&err)
	return tx.loadUser(tx.sql.QueryRowContext(ctx, selectUser+`WHERE id = $1`, id))
}

// UserByEmail finds the user with an email.
func (tx *Tx) UserByEmail(ctx context.Context, email accounts.Email) (_ *accounts.User, err error) {
	defer tx.remember(&err)
	return tx.loadUser(tx.sql.QueryRowContext(ctx, selectUser+`WHERE email = $1`, email))
}

// UserByTokenHash finds the user whose token has the hash. An empty hash finds
// nobody, because users without a token have NULL there.
func (tx *Tx) UserByTokenHash(ctx context.Context, hash accounts.TokenHash) (_ *accounts.User, err error) {
	defer tx.remember(&err)
	return tx.loadUser(tx.sql.QueryRowContext(ctx, selectUser+`WHERE token_hash = $1`, hash))
}

func (tx *Tx) loadUser(row *sql.Row) (*accounts.User, error) {
	var state accounts.UserState
	var hash sql.NullString
	var issued, confirmed sql.NullTime
	var version int64
	err := row.Scan(&state.ID, &state.Name, &state.Email, &hash, &issued, &confirmed, &version)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, accounts.ErrUserNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("postgres: load user: %w", err)
	}
	state.TokenHash = accounts.TokenHash(hash.String)
	state.TokenIssuedAt = issued.Time.UTC()
	state.ConfirmedAt = confirmed.Time.UTC()

	// Keep the version of the first load. If the user has changed since then, an
	// update must fail, because fn may still hold the older copy.
	if _, ok := tx.versions[state.ID]; !ok {
		tx.versions[state.ID] = version
	}
	return accounts.RestoreUser(state), nil
}

// UpdateUser saves a user that was loaded or created in this transaction, if no
// other transaction has changed it since. Otherwise InTx runs again.
func (tx *Tx) UpdateUser(ctx context.Context, user *accounts.User) (err error) {
	defer tx.remember(&err)
	row := user.State()
	version, ok := tx.versions[row.ID]
	if !ok {
		return fmt.Errorf("postgres: user %q was not loaded or created in this transaction", row.ID)
	}
	result, err := tx.sql.ExecContext(ctx, `
		UPDATE users
		SET name = $3, email = $4, token_hash = $5, token_issued_at = $6, confirmed_at = $7, version = version + 1
		WHERE id = $1 AND version = $2`,
		row.ID, version, row.Name, row.Email, nullHash(row.TokenHash), nullTime(row.TokenIssuedAt), nullTime(row.ConfirmedAt),
	)
	if err != nil {
		return userError("update", row.ID, err)
	}
	changed, err := result.RowsAffected()
	if err != nil {
		return userError("update", row.ID, err)
	}
	if changed == 0 {
		return errConflict
	}
	tx.versions[row.ID] = version + 1
	return nil
}

// ListUsers returns up to limit users that come after the user with ID after,
// ordered by name, then ID, both byte by byte. The position is found by looking
// up that user, so users added before it do not shift later pages.
func (db *DB) ListUsers(ctx context.Context, after accounts.UserID, limit int) (accountsuc.UserPage, error) {
	if limit < 1 {
		return accountsuc.UserPage{}, fmt.Errorf("postgres: page limit %d is less than 1", limit)
	}
	// Two statements need no transaction, because users are never renamed or
	// deleted.
	var name string
	if after != "" {
		err := db.pool.QueryRowContext(ctx, `SELECT name FROM users WHERE id = $1`, after).Scan(&name)
		if errors.Is(err, sql.ErrNoRows) {
			return accountsuc.UserPage{}, accounts.ErrCursorUnknown
		}
		if err != nil {
			return accountsuc.UserPage{}, fmt.Errorf("postgres: look up cursor: %w", err)
		}
	}
	page, err := db.listAfter(ctx, name, after, limit)
	if err != nil {
		return accountsuc.UserPage{}, fmt.Errorf("postgres: list users: %w", err)
	}
	return page, nil
}

// listAfter reads one user more than limit, to find out whether there is a next
// page. An empty name and ID sort before every user.
func (db *DB) listAfter(ctx context.Context, name string, id accounts.UserID, limit int) (page accountsuc.UserPage, err error) {
	rows, err := db.pool.QueryContext(ctx, `
		SELECT id, name, confirmed_at IS NOT NULL
		FROM users
		WHERE (name, id) > ($1, $2)
		ORDER BY name, id
		LIMIT $3`,
		name, id, limit+1)
	if err != nil {
		return page, err
	}
	defer rows.Close()

	for rows.Next() {
		if len(page.Users) == limit {
			page.Next = page.Users[limit-1].ID
			break
		}
		var user accountsuc.UserView
		if err := rows.Scan(&user.ID, &user.Name, &user.Confirmed); err != nil {
			return page, err
		}
		page.Users = append(page.Users, user)
	}
	return page, rows.Err()
}

func userError(action string, id accounts.UserID, err error) error {
	if violates(err, "users_email_key") {
		return accounts.ErrEmailTaken
	}
	return fmt.Errorf("postgres: %s user %q: %w", action, id, err)
}

// In Go, "no token" and "not confirmed" are zero values. They are stored as NULL.

func nullHash(hash accounts.TokenHash) sql.NullString {
	return sql.NullString{String: string(hash), Valid: hash != ""}
}

func nullTime(t time.Time) sql.NullTime { return sql.NullTime{Time: t, Valid: !t.IsZero()} }
