// Package returns holds the rule for sending back an order. The packages below
// it are the same feature in one function (before) and in layers (the others).
package returns

import (
	"fmt"
	"time"

	"github.com/alextanhongpin/clean-architecture-learn/internal/domain"
)

// ReturnWithin is how long after delivery an order can be returned.
const ReturnWithin = 30 * 24 * time.Hour

var (
	ErrOrderNotFound   = fmt.Errorf("%w: order", domain.ErrNotFound)
	ErrNotDelivered    = fmt.Errorf("%w: order is not delivered yet", domain.ErrConflict)
	ErrAlreadyReturned = fmt.Errorf("%w: order is already returned", domain.ErrConflict)
	ErrTooLate         = fmt.Errorf("%w: order was delivered more than 30 days ago", domain.ErrExpired)
)

// Order is what the rule needs to know about an order.
type Order struct{ state OrderState }

// OrderState is the stored form of an Order.
type OrderState struct {
	ID          string
	Email       string
	DeliveredAt time.Time // Zero until delivered.
	ReturnedAt  time.Time // Zero until returned.
}

// RestoreOrder rebuilds an Order from storage.
func RestoreOrder(s OrderState) *Order { return &Order{s} }

// State returns a copy of the state for storage.
func (o *Order) State() OrderState { return o.state }

// Return marks the order as returned if it was delivered within ReturnWithin.
func (o *Order) Return(now time.Time) error {
	switch {
	case o.state.DeliveredAt.IsZero():
		return ErrNotDelivered
	case !o.state.ReturnedAt.IsZero():
		return ErrAlreadyReturned
	case now.Sub(o.state.DeliveredAt) > ReturnWithin:
		return ErrTooLate
	}
	o.state.ReturnedAt = now
	return nil
}
