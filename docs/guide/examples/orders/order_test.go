package orders_test

import (
	"errors"
	"testing"

	"github.com/alextanhongpin/clean-architecture-learn/docs/guide/examples/orders"
)

func TestAddLine(t *testing.T) {
	tests := map[string]struct {
		quantity int
		price    orders.Money
		want     error
	}{
		"fills the order":     {4, money(t, 250, "EUR"), nil},
		"one item too many":   {5, money(t, 250, "EUR"), orders.ErrTooManyItems},
		"no items":            {0, money(t, 250, "EUR"), orders.ErrQuantity},
		"a negative quantity": {-1, money(t, 250, "EUR"), orders.ErrQuantity},
		"another currency":    {1, money(t, 250, "USD"), orders.ErrCurrency},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			order := newOrder(t) // Holds 6 cups.
			if err := order.AddLine("spoon", tt.quantity, tt.price); !errors.Is(err, tt.want) {
				t.Fatalf("AddLine() = %v, want %v", err, tt.want)
			}
			if tt.want != nil && (order.Items() != 6 || len(order.Lines()) != 1 || order.Total() != money(t, 3000, "EUR")) {
				t.Errorf("a refused line changed the order: %+v", order)
			}
		})
	}
}

func TestTotal(t *testing.T) {
	order := newOrder(t)
	if err := order.AddLine("spoon", 2, money(t, 125, "EUR")); err != nil {
		t.Fatal(err)
	}
	if got := order.Total().String(); got != "32.50 EUR" {
		t.Errorf("Total() = %s, want 32.50 EUR", got)
	}
}

func TestPlacedOrderDoesNotChange(t *testing.T) {
	order := newOrder(t)
	if err := order.Place(); err != nil {
		t.Fatal(err)
	}
	if err := order.AddLine("spoon", 1, money(t, 250, "EUR")); !errors.Is(err, orders.ErrPlaced) {
		t.Errorf("AddLine() = %v, want %v", err, orders.ErrPlaced)
	}
	if err := order.Place(); !errors.Is(err, orders.ErrPlaced) {
		t.Errorf("Place() = %v, want %v", err, orders.ErrPlaced)
	}
	if order.Items() != 6 {
		t.Errorf("the order has %d items, want 6", order.Items())
	}
}

func TestPlaceEmptyOrder(t *testing.T) {
	order, err := orders.NewOrder("EUR")
	if err != nil {
		t.Fatal(err)
	}
	if err := order.Place(); !errors.Is(err, orders.ErrEmpty) {
		t.Errorf("Place() = %v, want %v", err, orders.ErrEmpty)
	}
}

func TestLinesReturnsACopy(t *testing.T) {
	order := newOrder(t)
	order.Lines()[0].Quantity = 12
	if got := order.Items(); got != 6 {
		t.Errorf("a caller changed the order to %d items, want 6", got)
	}
}

func TestNewMoney(t *testing.T) {
	for currency, cents := range map[string]int64{"EUR": -1, "": 100, "EURO": 100} {
		if _, err := orders.NewMoney(cents, currency); !errors.Is(err, orders.ErrPrice) {
			t.Errorf("NewMoney(%d, %q) = %v, want %v", cents, currency, err, orders.ErrPrice)
		}
	}
}

// Why Money counts cents.
func TestFloatsAreNotExact(t *testing.T) {
	a, b := 0.1, 0.2
	if a+b == 0.3 {
		t.Error("0.1 + 0.2 == 0.3, so the comment on Money is wrong")
	}
	if sum, err := money(t, 10, "EUR").Add(money(t, 20, "EUR")); err != nil || sum != money(t, 30, "EUR") {
		t.Errorf("0.10 EUR + 0.20 EUR = %s, %v", sum, err)
	}
}

func newOrder(t *testing.T) *orders.Order {
	t.Helper()
	order, err := orders.NewOrder("EUR")
	if err != nil {
		t.Fatal(err)
	}
	if err := order.AddLine("cup", 6, money(t, 500, "EUR")); err != nil {
		t.Fatal(err)
	}
	return order
}

func money(t *testing.T, cents int64, currency string) orders.Money {
	t.Helper()
	m, err := orders.NewMoney(cents, currency)
	if err != nil {
		t.Fatal(err)
	}
	return m
}
