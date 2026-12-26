// Package usecase pays orders through an outside provider.
package usecase

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"

	"github.com/alextanhongpin/clean-architecture-learn/docs/guide/examples/payments"
)

// Store keeps payments. Each method is a transaction of its own, so none is open
// while the provider works.
type Store interface {
	// StartPayment saves payment and returns it. If the order already has a
	// payment, it saves nothing and returns that one.
	StartPayment(context.Context, *payments.Payment) (*payments.Payment, error)
	// SavePayment saves a payment that StartPayment or PendingPayments returned.
	SavePayment(context.Context, *payments.Payment) error
	// PendingPayments returns the payments without an outcome.
	PendingPayments(context.Context) ([]*payments.Payment, error)
}

// Provider moves the money.
type Provider interface {
	// Charge returns payments.Paid or payments.Declined. For a key that it has
	// seen, it returns the first outcome again and does not charge. After an
	// error, nobody knows whether it charged.
	Charge(ctx context.Context, key payments.PaymentID, cents int64) (payments.Status, error)
}

// Checkout groups the use cases for paying.
type Checkout struct {
	store    Store
	provider Provider
}

// NewCheckout returns a Checkout.
func NewCheckout(store Store, provider Provider) *Checkout {
	return &Checkout{store: store, provider: provider}
}

// Pay pays an order once, however often it is called. After an error, the
// payment may be pending, and Resume or another Pay finds out how it ended.
func (c *Checkout) Pay(ctx context.Context, orderID string, cents int64) (payments.Status, error) {
	payment, err := payments.NewPayment(payments.PaymentID(rand.Text()), orderID, cents)
	if err != nil {
		return "", err
	}
	// Save first: if we stop during the call, a record of it is left.
	payment, err = c.store.StartPayment(ctx, payment)
	if err != nil {
		return "", err
	}
	if payment.State().Cents != cents {
		return "", payments.ErrAnotherAmount
	}
	return c.settle(ctx, payment)
}

// Resume asks again for the outcome of every pending payment.
func (c *Checkout) Resume(ctx context.Context) error {
	pending, err := c.store.PendingPayments(ctx)
	if err != nil {
		return err
	}
	var errs []error
	for _, payment := range pending {
		_, err := c.settle(ctx, payment)
		errs = append(errs, err)
	}
	return errors.Join(errs...)
}

func (c *Checkout) settle(ctx context.Context, payment *payments.Payment) (payments.Status, error) {
	row := payment.State()
	if row.Status != payments.Pending {
		return row.Status, nil
	}
	outcome, err := c.provider.Charge(ctx, row.ID, row.Cents)
	if err != nil {
		return payments.Pending, fmt.Errorf("outcome of payment %s is unknown: %w", row.ID, err)
	}
	if err := payment.Settle(outcome); err != nil {
		return payments.Pending, err
	}
	if err := c.store.SavePayment(ctx, payment); err != nil {
		return payments.Pending, err
	}
	return outcome, nil
}
