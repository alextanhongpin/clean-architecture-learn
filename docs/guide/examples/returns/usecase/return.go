// Package usecase returns orders.
package usecase

import (
	"context"
	"time"

	"github.com/alextanhongpin/clean-architecture-learn/docs/guide/examples/returns"
)

// Store keeps orders. Each method is a transaction of its own.
type Store interface {
	// OrderByID returns returns.ErrOrderNotFound when no order has the ID.
	OrderByID(ctx context.Context, id string) (*returns.Order, error)
	// SaveReturn returns returns.ErrAlreadyReturned when another request was faster.
	SaveReturn(context.Context, *returns.Order) error
}

// Mailer sends mail.
type Mailer interface {
	SendReturnLabel(ctx context.Context, to, orderID string) error
}

// Returns groups the use cases for returning an order.
type Returns struct {
	store  Store
	mailer Mailer
	now    func() time.Time
}

// NewReturns takes the clock as an argument, so that a test can set the time.
func NewReturns(store Store, mailer Mailer, now func() time.Time) *Returns {
	return &Returns{store: store, mailer: mailer, now: now}
}

// Return takes an order back and mails a return label.
func (r *Returns) Return(ctx context.Context, id string) error {
	order, err := r.store.OrderByID(ctx, id)
	if err != nil {
		return err
	}
	if err := order.Return(r.now()); err != nil {
		return err
	}
	if err := r.store.SaveReturn(ctx, order); err != nil {
		return err
	}
	return r.mailer.SendReturnLabel(ctx, order.State().Email, id)
}
