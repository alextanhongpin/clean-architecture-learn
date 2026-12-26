package wallets_test

import (
	"errors"
	"testing"

	"github.com/alextanhongpin/clean-architecture-learn/docs/guide/examples/wallets"
)

func TestTransfer(t *testing.T) {
	tests := map[string]struct {
		to       wallets.WalletID
		amount   wallets.Cents
		want     error
		ann, bob wallets.Cents // Balances afterwards.
	}{
		"part of the balance": {"bob", 80, nil, 20, 80},
		"whole balance":       {"bob", 100, nil, 0, 100},
		"one cent too much":   {"bob", 101, wallets.ErrNotEnoughBalance, 100, 0},
		"nothing":             {"bob", 0, wallets.ErrAmount, 100, 0},
		"negative":            {"bob", -80, wallets.ErrAmount, 100, 0},
		"to the same wallet":  {"ann", 80, wallets.ErrSameWallet, 100, 0},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			ann := wallets.RestoreWallet(wallets.WalletState{ID: "ann", Balance: 100})
			to := wallets.RestoreWallet(wallets.WalletState{ID: tt.to})
			if err := wallets.Transfer(ann, to, tt.amount); !errors.Is(err, tt.want) {
				t.Errorf("Transfer() = %v, want %v", err, tt.want)
			}
			if got, want := [2]wallets.Cents{ann.State().Balance, to.State().Balance}, [2]wallets.Cents{tt.ann, tt.bob}; got != want {
				t.Errorf("balances are %v, want %v", got, want)
			}
		})
	}
}
