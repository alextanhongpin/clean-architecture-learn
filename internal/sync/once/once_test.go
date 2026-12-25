package once_test

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"

	"github.com/alextanhongpin/clean-architecture-learn/internal/sync/once"
)

func TestDoRunsOncePerKey(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var g once.Group[string, int]
		calls := 0
		results := make(chan int, 10)
		for range cap(results) {
			go func() {
				v, err := g.Do(t.Context(), "k", func(context.Context) (int, error) {
					calls++
					time.Sleep(time.Second)
					return 42, nil
				})
				if err != nil {
					t.Error(err)
				}
				results <- v
			}()
		}
		for range cap(results) {
			if v := <-results; v != 42 {
				t.Errorf("got %d, want 42", v)
			}
		}
		if calls != 1 {
			t.Errorf("fn ran %d times, want 1", calls)
		}
	})
}

func TestDoWaiterStopsWithItsOwnContext(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var g once.Group[string, int]
		go func() {
			_, _ = g.Do(t.Context(), "k", func(ctx context.Context) (int, error) {
				<-ctx.Done() // Runs until the test ends.
				return 1, nil
			})
		}()
		synctest.Wait()

		ctx, cancel := context.WithTimeout(t.Context(), time.Second)
		defer cancel()
		if _, err := g.Do(ctx, "k", nil); !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("got %v, want %v", err, context.DeadlineExceeded)
		}
	})
}

func TestDoPanicReleasesWaiters(t *testing.T) {
	var g once.Group[string, int]
	func() {
		defer func() { _ = recover() }()
		_, _ = g.Do(t.Context(), "k", func(context.Context) (int, error) { panic("boom") })
	}()
	if _, err := g.Do(t.Context(), "k", nil); !errors.Is(err, once.ErrAborted) {
		t.Errorf("got %v, want %v", err, once.ErrAborted)
	}
}
