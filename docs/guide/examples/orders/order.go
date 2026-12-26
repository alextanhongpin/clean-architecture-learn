// Package orders holds the rules for a shop order and its lines.
package orders

import (
	"fmt"
	"slices"

	"github.com/alextanhongpin/clean-architecture-learn/internal/domain"
)

// MaxItems is how many items one order may hold, over all its lines.
const MaxItems = 10

var (
	ErrPrice        = fmt.Errorf("%w: price is malformed", domain.ErrInvalid)
	ErrCurrency     = fmt.Errorf("%w: all prices must use one currency", domain.ErrInvalid)
	ErrQuantity     = fmt.Errorf("%w: quantity must be at least 1", domain.ErrInvalid)
	ErrTooManyItems = fmt.Errorf("%w: an order holds at most %d items", domain.ErrInvalid, MaxItems)
	ErrEmpty        = fmt.Errorf("%w: order has no lines", domain.ErrInvalid)
	ErrPlaced       = fmt.Errorf("%w: order is already placed", domain.ErrConflict)
)

// Order is an aggregate root: the only way to its lines.
type Order struct {
	lines  []Line
	total  Money
	placed bool
}

// Line is a part of an Order. It cannot tell whether the order is full.
type Line struct {
	Product  string
	Quantity int
	Price    Money // For one item.
}

// NewOrder starts an empty order. All its prices must use currency.
func NewOrder(currency string) (*Order, error) {
	zero, err := NewMoney(0, currency)
	if err != nil {
		return nil, err
	}
	return &Order{total: zero}, nil
}

// AddLine adds a line, or changes nothing and says which rule it breaks.
func (o *Order) AddLine(product string, quantity int, price Money) error {
	if o.placed {
		return ErrPlaced
	}
	if quantity < 1 {
		return ErrQuantity
	}
	if quantity > MaxItems-o.Items() {
		return ErrTooManyItems
	}
	total, err := o.total.Add(price.Times(quantity))
	if err != nil {
		return err
	}
	o.lines = append(o.lines, Line{product, quantity, price})
	o.total = total
	return nil
}

// Place closes the order. Nothing can be added afterwards.
func (o *Order) Place() error {
	if o.placed {
		return ErrPlaced
	}
	if len(o.lines) == 0 {
		return ErrEmpty
	}
	o.placed = true
	return nil
}

// Items returns the number of items over all lines.
func (o *Order) Items() int {
	n := 0
	for _, line := range o.lines {
		n += line.Quantity
	}
	return n
}

// Total returns the price of the whole order.
func (o *Order) Total() Money { return o.total }

// Lines returns a copy, so that changing it does not change the order.
func (o *Order) Lines() []Line { return slices.Clone(o.lines) }
