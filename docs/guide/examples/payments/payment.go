// Package payments holds the rules for paying an order through an outside
// provider.
package payments

import (
	"fmt"

	"github.com/alextanhongpin/clean-architecture-learn/internal/domain"
)

var (
	ErrAmount        = fmt.Errorf("%w: amount must be more than zero", domain.ErrInvalid)
	ErrAnotherAmount = fmt.Errorf("%w: order has a payment for another amount", domain.ErrConflict)
	ErrSettled       = fmt.Errorf("%w: payment already has another outcome", domain.ErrConflict)
)

// Status says what we know about a payment.
type Status string

const (
	Pending  Status = "pending"  // The provider may or may not have charged.
	Paid     Status = "paid"     // The provider charged.
	Declined Status = "declined" // The provider refused, and never charges.
)

// PaymentID identifies a payment. It is also the idempotency key: every attempt
// sends the same one, so the provider can recognise a repeated request.
type PaymentID string

// Payment is an aggregate root.
type Payment struct{ state PaymentState }

// PaymentState is the stored form of a Payment.
type PaymentState struct {
	ID      PaymentID
	OrderID string
	Cents   int64
	Status  Status
}

// NewPayment starts a payment whose outcome is not known yet.
func NewPayment(id PaymentID, orderID string, cents int64) (*Payment, error) {
	if cents <= 0 {
		return nil, ErrAmount
	}
	return &Payment{PaymentState{ID: id, OrderID: orderID, Cents: cents, Status: Pending}}, nil
}

// RestorePayment rebuilds a Payment from storage.
func RestorePayment(s PaymentState) *Payment { return &Payment{s} }

// State returns a copy of the state for storage.
func (p *Payment) State() PaymentState { return p.state }

// Settle records the outcome, Paid or Declined. The same outcome may arrive
// twice, but it never changes.
func (p *Payment) Settle(outcome Status) error {
	if outcome != Paid && outcome != Declined {
		return fmt.Errorf("payments: %q is not an outcome", outcome)
	}
	if p.state.Status != Pending && p.state.Status != outcome {
		return ErrSettled
	}
	p.state.Status = outcome
	return nil
}
