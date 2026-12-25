# once

## Overview
Runs a function at most once per key and shares its result with every caller.
It coordinates goroutines in one process only. It is a standalone example: no
other package in this module imports it.

## Interface
- `Group[K comparable, V any]`: runs one function per key. The zero value is ready to use. `[once.go:Group]`
- `(*Group[K, V]).Do(ctx, key, fn) (V, error)`: calls `fn` for the first caller of `key` and returns its result to all callers. `[once.go:Group.Do]`
- `ErrAborted`: returned to waiters when `fn` panicked or exited its goroutine. `[once.go:ErrAborted]`

## Invariants
- `fn` runs at most once per key. Later callers' `fn` is ignored. `[once.go:Group.Do]`
- Results, including errors, are kept for the lifetime of the `Group`. A failed key is never retried. `[once.go:Group]`
- `fn` runs with the first caller's context, so cancelling that context can fail the call for everyone. `[once.go:Group.Do]`
- A waiter whose own context ends first returns early with `context.Cause`. A result that is already available is returned even if the context has ended. `[once.go:Group.Do]`
- A panic in `fn` reaches the first caller; waiters and later callers get `ErrAborted`. `[once.go:Group.Do]`
- `fn` must not call `Do` with the same key on the same `Group`, directly or through another key's `fn`. It would wait for itself until the context passed to the inner call ends. `[once.go:Group.Do]`
- `fn` runs even if the first caller's context has already ended, and that caller cannot return before `fn` does. `[once.go:Group.Do]`
- Every caller gets the same value, not a deep copy. Do not modify a returned pointer, slice or map. `[once.go:Group.Do]`
- A `Group` is safe for concurrent use. `[once.go:Group]`
- Do not copy a `Group` after first use, because it contains a `sync.Map`. `[once.go:Group]`

## Side Effects
- Stores one entry per key and never removes it, so memory grows with the number of keys. `[once.go:Group]`
- Runs `fn` in the first caller's goroutine and blocks other callers of the same key until it finishes or their context ends. `[once.go:Group.Do]`

## Verification
- Run: `go test -race ./internal/sync/once`
- Benchmark: `go test -bench . -run '^$' ./internal/sync/once`
- Usage example: `[once_test.go:ExampleGroup_Do]`
