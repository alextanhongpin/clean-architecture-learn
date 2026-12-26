package returns_test

import (
	"errors"
	"testing"
	"time"

	"github.com/alextanhongpin/clean-architecture-learn/docs/guide/examples/returns"
)

func TestReturn(t *testing.T) {
	delivered := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	tests := map[string]struct {
		order returns.OrderState
		after time.Duration
		want  error
	}{
		"at the limit":   {returns.OrderState{DeliveredAt: delivered}, returns.ReturnWithin, nil},
		"past the limit": {returns.OrderState{DeliveredAt: delivered}, returns.ReturnWithin + 1, returns.ErrTooLate},
		"not delivered":  {returns.OrderState{}, 0, returns.ErrNotDelivered},
		"twice":          {returns.OrderState{DeliveredAt: delivered, ReturnedAt: delivered}, 0, returns.ErrAlreadyReturned},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			order := returns.RestoreOrder(tt.order)
			now := delivered.Add(tt.after)
			if err := order.Return(now); !errors.Is(err, tt.want) {
				t.Errorf("Return() = %v, want %v", err, tt.want)
			}
			if tt.want == nil {
				tt.order.ReturnedAt = now
			}
			if order.State() != tt.order {
				t.Errorf("the order is %+v, want %+v", order.State(), tt.order)
			}
		})
	}
}
