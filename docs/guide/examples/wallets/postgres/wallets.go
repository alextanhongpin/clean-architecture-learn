// Package postgres keeps wallets in Postgres and locks them during a transfer.
package postgres

import (
	"context"
	"database/sql"
	_ "embed"
	"fmt"

	"github.com/alextanhongpin/clean-architecture-learn/docs/guide/examples/wallets"
	"github.com/alextanhongpin/clean-architecture-learn/docs/guide/examples/wallets/usecase"
)

var _ usecase.WalletStore = (*Tx)(nil)

// Schema creates the table.
//
//go:embed schema.sql
var Schema string

// DB stores wallets in a database that has the Schema.
type DB struct{ pool *sql.DB }

// New returns a DB that uses pool.
func New(pool *sql.DB) *DB { return &DB{pool: pool} }

// Tx is one transaction.
type Tx struct{ sql *sql.Tx }

// InTx runs fn in a transaction, which it commits only if fn returns nil.
func (db *DB) InTx(ctx context.Context, fn func(context.Context, usecase.WalletStore) error) error {
	tx, err := db.pool.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return fmt.Errorf("postgres: begin: %w", err)
	}
	defer func() { _ = tx.Rollback() }() // Does nothing after a commit.
	if err := fn(ctx, &Tx{tx}); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("postgres: commit: %w", err)
	}
	return nil
}

// LockWallets loads two wallets and locks their rows until the transaction ends.
// It locks in the order of the IDs, whatever the order of the arguments, so two
// transfers cannot deadlock. The second one waits for the first.
func (tx *Tx) LockWallets(ctx context.Context, a, b wallets.WalletID) (*wallets.Wallet, *wallets.Wallet, error) {
	rows, err := tx.sql.QueryContext(ctx, `
		SELECT id, balance
		FROM wallets
		WHERE id IN ($1, $2)
		ORDER BY id
		FOR UPDATE`, a, b)
	if err != nil {
		return nil, nil, fmt.Errorf("postgres: lock wallets: %w", err)
	}
	defer rows.Close()

	found := make(map[wallets.WalletID]*wallets.Wallet)
	for rows.Next() {
		var row wallets.WalletState
		if err := rows.Scan(&row.ID, &row.Balance); err != nil {
			return nil, nil, fmt.Errorf("postgres: lock wallets: %w", err)
		}
		found[row.ID] = wallets.RestoreWallet(row)
	}
	if err := rows.Err(); err != nil {
		return nil, nil, fmt.Errorf("postgres: lock wallets: %w", err)
	}
	if found[a] == nil || found[b] == nil {
		return nil, nil, wallets.ErrWalletNotFound
	}
	return found[a], found[b], nil
}

// SaveWallet writes the balance.
func (tx *Tx) SaveWallet(ctx context.Context, wallet *wallets.Wallet) error {
	row := wallet.State()
	if _, err := tx.sql.ExecContext(ctx, `UPDATE wallets SET balance = $2 WHERE id = $1`, row.ID, row.Balance); err != nil {
		return fmt.Errorf("postgres: save wallet %q: %w", row.ID, err)
	}
	return nil
}
