package payments_test

import (
	"errors"
	"testing"

	"github.com/alextanhongpin/clean-architecture-learn/docs/guide/examples/payments"
)

func TestSettle(t *testing.T) {
	tests := map[string]struct {
		from, outcome payments.Status
		want          error
	}{
		"paid":               {payments.Pending, payments.Paid, nil},
		"declined":           {payments.Pending, payments.Declined, nil},
		"paid twice":         {payments.Paid, payments.Paid, nil},
		"declined twice":     {payments.Declined, payments.Declined, nil},
		"paid, then not":     {payments.Paid, payments.Declined, payments.ErrSettled},
		"declined, then not": {payments.Declined, payments.Paid, payments.ErrSettled},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			p := payments.RestorePayment(payments.PaymentState{Status: tt.from})
			if err := p.Settle(tt.outcome); !errors.Is(err, tt.want) {
				t.Errorf("Settle() = %v, want %v", err, tt.want)
			}
			want := tt.outcome
			if tt.want != nil {
				want = tt.from
			}
			if got := p.State().Status; got != want {
				t.Errorf("status is %s, want %s", got, want)
			}
		})
	}
}

func TestPendingIsNotAnOutcome(t *testing.T) {
	p, err := payments.NewPayment("1", "order 1", 100)
	if err != nil {
		t.Fatal(err)
	}
	if err := p.Settle(payments.Pending); err == nil {
		t.Error("Settle(pending) = nil, want an error")
	}
}

func TestNewPaymentRejectsAmount(t *testing.T) {
	if _, err := payments.NewPayment("1", "order 1", 0); !errors.Is(err, payments.ErrAmount) {
		t.Errorf("NewPayment() = %v, want %v", err, payments.ErrAmount)
	}
}
