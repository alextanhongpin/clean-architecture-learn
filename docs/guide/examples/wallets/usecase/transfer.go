// Package usecase moves money between wallets.
package usecase

import (
	"context"

	"github.com/alextanhongpin/clean-architecture-learn/docs/guide/examples/wallets"
)

// WalletStore is the storage that Transfers needs inside a transaction.
type WalletStore interface {
	// LockWallets loads two wallets. Until the transaction ends, no other
	// transaction can load or change them through this method. It returns
	// wallets.ErrWalletNotFound when one does not exist.
	LockWallets(ctx context.Context, a, b wallets.WalletID) (*wallets.Wallet, *wallets.Wallet, error)
	// SaveWallet saves a wallet that LockWallets returned in this transaction.
	SaveWallet(context.Context, *wallets.Wallet) error
}

// UnitOfWork runs fn in one transaction: it commits when fn returns nil and rolls
// back otherwise.
type UnitOfWork func(ctx context.Context, fn func(context.Context, WalletStore) error) error

// Transfers groups the use cases that move money.
type Transfers struct{ inTx UnitOfWork }

// NewTransfers returns Transfers that work on the wallets of inTx.
func NewTransfers(inTx UnitOfWork) *Transfers { return &Transfers{inTx: inTx} }

// Transfer moves amount from one wallet to another. Both are saved, or neither.
func (t *Transfers) Transfer(ctx context.Context, fromID, toID wallets.WalletID, amount wallets.Cents) error {
	return t.inTx(ctx, func(ctx context.Context, store WalletStore) error {
		from, to, err := store.LockWallets(ctx, fromID, toID)
		if err != nil {
			return err
		}
		if err := wallets.Transfer(from, to, amount); err != nil {
			return err
		}
		if err := store.SaveWallet(ctx, from); err != nil {
			return err
		}
		return store.SaveWallet(ctx, to)
	})
}
