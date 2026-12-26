package usecase_test

import (
	"context"
	"errors"
	"slices"
	"sync"
	"testing"

	"github.com/alextanhongpin/clean-architecture-learn/docs/guide/examples/payments"
	"github.com/alextanhongpin/clean-architecture-learn/docs/guide/examples/payments/memory"
	"github.com/alextanhongpin/clean-architecture-learn/docs/guide/examples/payments/usecase"
)

// provider stands in for the outside system. Like a real one, it remembers the
// outcome of each key.
type provider struct {
	mu        sync.Mutex
	outcome   payments.Status
	loseReply bool // Do the work, but let the next reply get lost.
	calls     int
	seen      map[payments.PaymentID]payments.Status
	charged   []int64
	before    func() // Runs at the start of each call.
}

var (
	errTimeout = errors.New("timeout")
	errBoom    = errors.New("boom")
)

func (p *provider) Charge(_ context.Context, key payments.PaymentID, cents int64) (payments.Status, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.before != nil {
		p.before()
	}
	p.calls++
	if _, ok := p.seen[key]; !ok {
		if p.seen == nil {
			p.seen = make(map[payments.PaymentID]payments.Status)
		}
		p.seen[key] = p.outcome
		if p.outcome == payments.Paid {
			p.charged = append(p.charged, cents)
		}
	}
	if p.loseReply {
		p.loseReply = false
		return "", errTimeout
	}
	return p.seen[key], nil
}

func TestLostReplyChargesOnce(t *testing.T) {
	tests := map[string]func(context.Context, *usecase.Checkout) error{
		"then resume": func(ctx context.Context, c *usecase.Checkout) error { return c.Resume(ctx) },
		"then pay again": func(ctx context.Context, c *usecase.Checkout) error {
			_, err := c.Pay(ctx, "order 1", 500)
			return err
		},
	}
	for name, again := range tests {
		t.Run(name, func(t *testing.T) {
			p := &provider{outcome: payments.Paid, loseReply: true}
			c := usecase.NewCheckout(new(memory.DB), p)

			if status, err := c.Pay(t.Context(), "order 1", 500); status != payments.Pending || !errors.Is(err, errTimeout) {
				t.Errorf("Pay() = %s, %v, want pending and %v", status, err, errTimeout)
			}
			if err := again(t.Context(), c); err != nil {
				t.Fatal(err)
			}
			wantPaidOnce(t, c, p)
		})
	}
}

// failingStore fails to save an outcome once, as if the process stopped there.
type failingStore struct {
	*memory.DB
	fail bool
}

func (s *failingStore) SavePayment(ctx context.Context, p *payments.Payment) error {
	if s.fail {
		s.fail = false
		return errBoom
	}
	return s.DB.SavePayment(ctx, p)
}

func TestLostOutcomeChargesOnce(t *testing.T) {
	p := &provider{outcome: payments.Paid}
	c := usecase.NewCheckout(&failingStore{new(memory.DB), true}, p)
	if status, err := c.Pay(t.Context(), "order 1", 500); status != payments.Pending || !errors.Is(err, errBoom) {
		t.Errorf("Pay() = %s, %v, want pending and %v", status, err, errBoom)
	}
	if err := c.Resume(t.Context()); err != nil {
		t.Fatal(err)
	}
	wantPaidOnce(t, c, p)
}

func TestPayAtTheSameTimeChargesOnce(t *testing.T) {
	p := &provider{outcome: payments.Paid}
	c := usecase.NewCheckout(new(memory.DB), p)
	var wg sync.WaitGroup
	for range 20 {
		wg.Go(func() {
			if status, err := c.Pay(t.Context(), "order 1", 500); status != payments.Paid || err != nil {
				t.Errorf("Pay() = %s, %v, want paid", status, err)
			}
		})
	}
	wg.Wait()
	wantPaidOnce(t, c, p)
}

func TestPaymentIsStoredBeforeTheCall(t *testing.T) {
	db := new(memory.DB)
	p := &provider{outcome: payments.Paid, before: func() {
		if pending, err := db.PendingPayments(t.Context()); err != nil || len(pending) != 1 {
			t.Errorf("%d payments are pending during the call, %v, want 1", len(pending), err)
		}
	}}
	if _, err := usecase.NewCheckout(db, p).Pay(t.Context(), "order 1", 500); err != nil {
		t.Fatal(err)
	}
}

func TestDeclined(t *testing.T) {
	p := &provider{outcome: payments.Declined}
	c := usecase.NewCheckout(new(memory.DB), p)
	for range 2 {
		if status, err := c.Pay(t.Context(), "order 1", 500); status != payments.Declined || err != nil {
			t.Errorf("Pay() = %s, %v, want declined", status, err)
		}
	}
	if err := c.Resume(t.Context()); err != nil {
		t.Fatal(err)
	}
	if p.calls != 1 || len(p.charged) != 0 {
		t.Errorf("%d calls and charges %v, want 1 call and no charge", p.calls, p.charged)
	}
}

func TestPayAnotherAmount(t *testing.T) {
	p := &provider{outcome: payments.Paid}
	c := usecase.NewCheckout(new(memory.DB), p)
	if _, err := c.Pay(t.Context(), "order 1", 500); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Pay(t.Context(), "order 1", 900); !errors.Is(err, payments.ErrAnotherAmount) {
		t.Errorf("Pay() = %v, want %v", err, payments.ErrAnotherAmount)
	}
	wantPaidOnce(t, c, p)
}

// wantPaidOnce checks that order 1 is paid and that the provider charged 500 once.
func wantPaidOnce(t *testing.T, c *usecase.Checkout, p *provider) {
	t.Helper()
	calls := p.calls
	if status, err := c.Pay(t.Context(), "order 1", 500); status != payments.Paid || err != nil {
		t.Errorf("Pay() = %s, %v, want paid", status, err)
	}
	if p.calls != calls {
		t.Error("a paid order was sent to the provider again")
	}
	if !slices.Equal(p.charged, []int64{500}) {
		t.Errorf("the customer was charged %v, want 500 once", p.charged)
	}
}
