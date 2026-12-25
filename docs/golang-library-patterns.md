# Writing Go libraries

A checklist for Go packages that other code will import. For application structure, see [Architecture](architecture.md).

## Principles

1. **Small surface.** Export only what a caller needs. Removing something later breaks people.
2. **Defaults that work.** A caller sets only what differs.
3. **No global state.** Take dependencies as constructor arguments.
4. **Explicit lifecycle.** Whatever starts must have a documented way to stop.
5. **No forced choices.** Do not pick the caller's logger, metrics or router.

## Constructors

```go
func New(redis RedisClient, opts ...Option) (*Client, error)
```

- **Required dependencies are arguments.** The compiler then catches a missing one.
- **Tunables are options.** Timeouts, retries, logger and clock.
- **Return a concrete type.** Callers [declare the interface they need](usecase.md#interfaces-belong-here). Do not publish a `ClientInterface` next to `Client`.
- **Validate and return an error.** Do not panic. If nothing can fail, do not return an error.
- **Do no work.** No I/O and no goroutines. Start those in `Run(ctx)` or `Start`.

Skip the constructor if the zero value is useful, as with `sync.Mutex` and this repository's `once.Group`.

### Options

```go
type Option func(*Client)

func WithTimeout(d time.Duration) Option {
	return func(c *Client) { c.timeout = d }
}

func New(redis RedisClient, opts ...Option) (*Client, error) {
	c := &Client{redis: redis, timeout: 5 * time.Second}
	for _, opt := range opts {
		opt(c)
	}
	if c.timeout <= 0 {
		return nil, errors.New("mylib: timeout must be positive")
	}
	return c, nil
}
```

A plain `Config` struct is a good alternative when most callers set most fields. Choose one, not both.

### No context in constructors

`New(ctx, …)` does not say whether the context limits the setup or the lifetime of the object. Pass it to the method that uses it instead, and do not store it in a struct.

To stop background work, prefer a blocking `Run(ctx) error`, and let the caller choose the goroutine. If the library must own one, keep a `context.CancelFunc` and a `sync.WaitGroup`, and offer `Close`.

## Context

- Any method that blocks or does I/O takes `ctx context.Context` first. Pure functions do not need one.
- Stop when it ends. Return `context.Cause(ctx)` if the reason matters.
- Use `context.WithoutCancel` for cleanup that must outlive the request.

## Errors

- Wrap with `fmt.Errorf("mylib: load %s: %w", key, err)`.
- Export a sentinel (`ErrNotFound`) for each case that callers handle. They use `errors.Is`, so an `IsNotFound` helper is not needed.
- Use an error type only when the caller needs its fields.
- Wrapping with `%w` makes the inner error part of your API. Use `%v` to keep it private.
- Do not return `nil, nil` for "not found".

## Cleanup

- `Close` can be called more than once (`sync.Once`), and waits for goroutines to end.
- Add `Shutdown(ctx)` if finishing gracefully can take long.
- Document it on the constructor: `defer client.Close()`.

## Generics and iterators

- Use type parameters for containers and helpers that would otherwise return `any`.
- Accept an interface, not a type parameter, if you only call methods on the value.
- Return `iter.Seq2[T, error]` for long or paged results. State whether it can be ranged over twice.

## Running once per key

| Need | Use |
| --- | --- |
| Fire once, ignore the result | `sync.Map.LoadOrStore` |
| Compute one value lazily | `sync.OnceValue`, `sync.OnceValues` |
| Compute once per key, waiters can give up | [`once.Group`](../internal/sync/once/once.go) |
| Share only calls that run at the same time | `golang.org/x/sync/singleflight` |

`once.Group` keeps every result, errors included, for as long as the group lives. For values that may be dropped, look at the `weak` package.

## Package naming conventions

- Use short, lower-case names without a `go_` prefix, and a shallow tree. Avoid `util` and `common`.

Of the packages named below, only `sync/once` exists in this repository.

- `types/`: pure helpers on the standard library, no I/O. Examples: `types/stringcase`, `types/set`.
- `sync/`: coordination inside **one process**. Examples: `sync/once`, `sync/ratelimit`.
- `dsync/`: coordination **between processes** through Redis, etcd or a database. Examples: `dsync/lock`, `dsync/ratelimit`.

Never hide the last two behind one type. A caller must see which guarantee they get:

```go
limiter := ratelimit.New(10)        // sync/ratelimit
limiter := ratelimit.New(redis, 10) // dsync/ratelimit
```

Put these under `internal/` until another module needs them.

## Observability

- Accept a `*slog.Logger` as an option. Default to `slog.New(slog.DiscardHandler)`.
- Offer hooks (`WithOnRetry(func(attempt int, err error))`) rather than importing a metrics library.
- Implement `slog.LogValuer` on types that hold secrets.

## Testing

- Write table-driven tests. YAML cases through `evaltest` suit units that are mostly data.
- Test cancellation and errors as well as success. Use `testing/synctest` for timers and goroutines.
- Put reusable helpers in a `mylibtest` package.
- Accept a clock and a random source as options.
- Write `Example` functions. They are documentation that `go test` keeps correct.

## Compatibility

- Tag semantic versions. A breaking change after v1 needs a new major version, and its module path ends in `/v2`.
- Set `go` in `go.mod` to the oldest version you test with.
- Adding a method to an exported interface breaks everyone who implements it.

## Checklist

- [ ] Every exported name has a doc comment and a reason to be exported.
- [ ] Constructors return concrete types, take no context and do no work.
- [ ] Defaults are documented.
- [ ] Every goroutine has an owner and a way to stop.
- [ ] `Close` is safe to call twice.
- [ ] Callers can match errors with `errors.Is` or `errors.As`.
- [ ] Docs state what is safe for concurrent use.
- [ ] Hot paths have benchmarks.
