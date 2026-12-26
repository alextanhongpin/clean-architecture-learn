// Package wallets holds the rules for moving money between two wallets.
package wallets

import (
	"fmt"

	"github.com/alextanhongpin/clean-architecture-learn/internal/domain"
)

var (
	ErrAmount           = fmt.Errorf("%w: amount must be more than zero", domain.ErrInvalid)
	ErrSameWallet       = fmt.Errorf("%w: cannot transfer to the same wallet", domain.ErrInvalid)
	ErrWalletNotFound   = fmt.Errorf("%w: wallet", domain.ErrNotFound)
	ErrNotEnoughBalance = fmt.Errorf("%w: balance is too low", domain.ErrConflict)
)

// WalletID identifies a wallet.
type WalletID string

// Cents is an amount of money. Every wallet uses the same currency.
type Cents int64

// Wallet is an aggregate root. Only this package can change its balance.
type Wallet struct{ state WalletState }

// WalletState is the stored form of a Wallet.
type WalletState struct {
	ID      WalletID
	Balance Cents
}

// RestoreWallet rebuilds a Wallet from storage.
func RestoreWallet(s WalletState) *Wallet { return &Wallet{s} }

// State returns a copy of the state for storage.
func (w *Wallet) State() WalletState { return w.state }

// Transfer moves amount between two wallets, or changes neither. The rule belongs
// to both, so it is a function and not a method of one.
func Transfer(from, to *Wallet, amount Cents) error {
	if amount <= 0 {
		return ErrAmount
	}
	if from.state.ID == to.state.ID {
		return ErrSameWallet
	}
	if from.state.Balance < amount {
		return ErrNotEnoughBalance
	}
	from.state.Balance -= amount
	to.state.Balance += amount
	return nil
}
