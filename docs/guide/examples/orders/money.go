package orders

import "fmt"

// Money is a value object: an amount and its currency. Its fields are unexported,
// so nobody can change one without the other. Cents are whole numbers, because a
// float64 cannot hold most decimal fractions exactly.
type Money struct {
	cents    int64
	currency string
}

// NewMoney returns ErrPrice for a negative amount or a currency that is not three
// letters long.
func NewMoney(cents int64, currency string) (Money, error) {
	if cents < 0 || len(currency) != 3 {
		return Money{}, ErrPrice
	}
	return Money{cents, currency}, nil
}

// Add returns the sum, or ErrCurrency if the currencies differ.
func (m Money) Add(other Money) (Money, error) {
	if m.currency != other.currency {
		return Money{}, ErrCurrency
	}
	return Money{m.cents + other.cents, m.currency}, nil
}

// Times returns the price of n items.
func (m Money) Times(n int) Money { return Money{m.cents * int64(n), m.currency} }

// String prints the amount for people, such as "12.50 EUR".
func (m Money) String() string {
	return fmt.Sprintf("%d.%02d %s", m.cents/100, m.cents%100, m.currency)
}
