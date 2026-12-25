// Package once runs a function at most once per key and shares its result.
// It coordinates goroutines in one process only.
package once

import (
	"context"
	"errors"
	"sync"
)

// ErrAborted is returned to waiters when the function panicked or exited its
// goroutine instead of returning.
var ErrAborted = errors.New("once: function did not return")

// Group runs one function per key. The zero value is ready to use. Results,
// including errors, are kept for the lifetime of the Group. A Group is safe for
// concurrent use and must not be copied after first use.
type Group[K comparable, V any] struct {
	calls sync.Map // K -> *call[V]
}

type call[V any] struct {
	done chan struct{}
	val  V
	err  error
}

// Do calls fn for the first caller of key and returns its result to every
// caller. fn runs with the first caller's context; a waiter whose own context
// ends first returns early with the cause.
func (g *Group[K, V]) Do(ctx context.Context, key K, fn func(context.Context) (V, error)) (V, error) {
	v, loaded := g.calls.LoadOrStore(key, &call[V]{done: make(chan struct{}), err: ErrAborted})
	c := v.(*call[V])
	if !loaded {
		defer close(c.done) // Deferred so that a panic in fn still frees waiters.
		c.val, c.err = fn(ctx)
		return c.val, c.err
	}

	select {
	case <-c.done:
		return c.val, c.err
	default:
	}
	select {
	case <-c.done:
		return c.val, c.err
	case <-ctx.Done():
		var zero V
		return zero, context.Cause(ctx)
	}
}
