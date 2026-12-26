// Package memory keeps payments in memory. It shows the order of the steps, but a
// real program needs a store that survives a crash.
package memory

import (
	"context"
	"sync"

	"github.com/alextanhongpin/clean-architecture-learn/docs/guide/examples/payments"
	"github.com/alextanhongpin/clean-architecture-learn/docs/guide/examples/payments/usecase"
)

var _ usecase.Store = (*DB)(nil)

// DB keeps one payment for each order. The zero value is ready to use.
type DB struct {
	mu   sync.Mutex
	rows map[string]payments.PaymentState // By order ID.
}

// StartPayment saves a payment, unless its order has one.
func (db *DB) StartPayment(_ context.Context, payment *payments.Payment) (*payments.Payment, error) {
	db.mu.Lock()
	defer db.mu.Unlock()
	row := payment.State()
	if existing, ok := db.rows[row.OrderID]; ok {
		return payments.RestorePayment(existing), nil
	}
	if db.rows == nil {
		db.rows = make(map[string]payments.PaymentState)
	}
	db.rows[row.OrderID] = row
	return payment, nil
}

// SavePayment replaces the stored payment.
func (db *DB) SavePayment(_ context.Context, payment *payments.Payment) error {
	db.mu.Lock()
	defer db.mu.Unlock()
	db.rows[payment.State().OrderID] = payment.State()
	return nil
}

// PendingPayments returns the payments without an outcome.
func (db *DB) PendingPayments(context.Context) ([]*payments.Payment, error) {
	db.mu.Lock()
	defer db.mu.Unlock()
	var pending []*payments.Payment
	for _, row := range db.rows {
		if row.Status == payments.Pending {
			pending = append(pending, payments.RestorePayment(row))
		}
	}
	return pending, nil
}
