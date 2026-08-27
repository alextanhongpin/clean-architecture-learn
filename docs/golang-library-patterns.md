# Writing Good Go Libraries

A practical guide to designing Go libraries that are easy to use, testable, and maintainable. This document consolidates patterns we use across projects and is meant to be a living checklist.

## Principles

1. **Library-first mindset** – The library is the product. The application is a consumer. Optimize for clear API surface, not internal cleverness.
2. **Minimal surface, stable API** – Export only what a consumer needs. Avoid exporting implementation types.
3. **Dependency inversion** – Depend on interfaces defined by the library. Accept dependencies via constructor, not global state.
4. **Zero configuration by default, explicit configuration by choice** – Provide sane defaults with `DefaultConfig` and functional options.
5. **Observability built-in** – Accept `context.Context`, support structured errors, allow hooks for logger/metrics.
6. **Lifecycle explicit** – If a resource needs cleanup, the constructor must return a `Close()`/`Shutdown()` and document it.

## API Design

### Naming and Packages

- Package name is short, lower case, no `go_` prefix.
- Export one logical thing per package. `pkg/foobar` should contain one public type `Foobar`.
- Keep the package tree shallow. Prefer `pkg/ <feature>` over deep nesting.

### Constructors and Config

Define a clear config struct and functional options. Embed config into the library struct so consumers cannot mutate it after construction. Since the public API is exposed via an interface, the internal `cfg` field stays private and immutable.

```go
type Config struct {
    Timeout    time.Duration
    MaxRetries int
    Logger     Logger
}

type Option func(*Config)

func WithTimeout(d time.Duration) Option { ... }
func WithLogger(l Logger) Option { ... }

type Client struct {
    cfg Config
    // private implementation fields
}
```

Dependency vs Config split:
- **Required for initialization** – e.g. a Redis client, DB pool, or external service client – is passed as explicit constructor arguments, not via Config.
- **Tunable behavior** – timeouts, retries, logger, feature flags – goes into `Config`.

```go
func New(ctx context.Context, redisClient RedisClient, opts ...Option) (*Client, error)
```

If `Config` is empty, apply defaults:

```go
func New(ctx context.Context, deps Deps, opts ...Option) (*Client, error) {
    cfg := DefaultConfig()
    for _, o := range opts {
        o(&cfg)
    }
    cfg = validateAndFillDefaults(cfg)
    return &Client{cfg: cfg, ...}, nil
}
```

Rules:
- Validate config in constructor, fail fast.
- Provide `DefaultConfig()` or `Default()` helper. If caller passes a zero-value Config, fill defaults.
- Do not mutate options slice after applying.
- Keep config struct stable. Add fields with defaults, avoid removing.
- Never export the struct with setters. Expose behavior only via interface methods.

### Functional Options vs Builder

- Use functional options for simple libraries with <10 options.
- Use a builder type for complex initialization with validation steps.

### Interfaces

- Define interfaces where consumers need to plug in behavior: `type Store interface { ... }`.
- Keep interfaces small and role-specific. Prefer one-interface-per-role over kitchen sink.
- Library implements its own interfaces internally; expose only the consumer-facing one.

### Context Propagation

- Every long-running or I/O-bound operation accepts `context.Context` as first argument.
- Respect cancellation and deadlines. Do not leak goroutines.
- Do not store context in struct fields.

### Error Handling

- Wrap errors with `fmt.Errorf("...: %w", err)` and define sentinel errors for known cases.
- Export error constructors: `ErrNotFound`, `IsNotFound(err)`.
- Never return `nil, nil` for error paths.

### Cleanup / Finalizers

If the library allocates resources:

```go
type Client struct {
    cancel context.CancelFunc
    wg     sync.WaitGroup
}

func (c *Client) Close() error { ... }

func New(...) (*Client, error) { ... defer? }
```

Guidelines:
- `Close()` must be idempotent and safe to call multiple times.
- Document required cleanup with `defer client.Close()`.
- If background workers exist, use a `context.CancelFunc` and `sync.WaitGroup`.
- Provide `Shutdown(ctx context.Context)` for graceful shutdown with timeout.
- Never rely on `defer` inside library to clean up consumer resources.

### Versioning and Compatibility

- Tag releases semantically.
- Go 1.22+ `go.mod` with `//go:embed` where appropriate.
- Avoid breaking changes in minor releases. Use `NewV2` pattern if needed.

## Package Naming Conventions

Use package prefixes to signal scope and dependencies.

### sync/ vs dsync/ package naming

Use package prefixes to signal safety guarantees.

* `sync/` – per-process, in-memory only. Safe for a single process/VM.
  Examples: `sync/retry`, `sync/ratelimit`, `sync/cache`.
  Implementation relies on `sync.Mutex`, `sync.RWMutex`, `atomic`, channels, `sync.Pool`.

* `dsync/` – distributed-safe. Correct under multiple processes/servers sharing state.
  Examples: `dsync/retry`, `dsync/ratelimit`, `dsync/lock`.
  Implementation uses external coordination: Redis, etcd, DB, etc.

The API surface is the same, but the guarantees differ. Consumers choose the prefix that matches their deployment model.

Pattern to avoid:
```go
// Bad: library hides whether it is local or distributed
type Retry struct { mu sync.Mutex }
```

Pattern to embrace:
- Keep local sync internals private.
- Provide a dsync variant with explicit backend dependency.

```go
// sync/retry
type Retry struct { mu sync.Mutex }
func NewRetry() *Retry

// dsync/retry
type Retry struct { store Distributer }
func NewRetry(store Distributer) *Retry
```

Document which package is local only vs requires a distributed backend, and never mix the two behind a single type.

### types/ package naming

* `types/` – pure, dependency-free implementations using only the Go standard library.
  Examples: `types/stringcase`, `types/sliceutil`, `types/validator`.
  No external dependencies, no I/O, typically small utility helpers.
  Use this prefix when the package contains only logic that can be implemented with stdlib types.

## Resource Management

- Use `context` for cancellation.
- Use `io.Closer` for anything that implements `Close()`.
- Provide `WithContext` where operations are cancellable.
- Avoid global singletons. If required, make it explicit with `SetGlobal` and document thread safety.

## Testing Surface

- Export a `testing` subpackage for test helpers.
- Use table-driven tests with YAML cases via `evaltest` for data-driven units.
- Provide `NewTestClient(t *testing.T, opts ...Option) *Client` helper.
- Allow injection of fake `Store` / `Clock` / `Rand` for determinism.

## Observability

- Accept a `Logger` interface with `Debugf`, `Infof`, `Errorf`.
- Allow metric hooks: `OnEvent(func(event Event))`.
- Export a `WithTracer` option.
- Do not force a logging framework on consumers.

## Documentation

- Every exported type, function, const must have doc comment.
- Provide a `example_test.go` with real usage.
- Include `Quick start` snippet in README.
- Document lifecycle: New → Use → Close.

## Common Patterns Checklist

- [ ] Constructor validates config and returns error, not panic.
- [ ] Config is a struct with functional options and is embedded private in the struct.
- [ ] Required dependencies are passed explicitly to constructor, tunables go via Config/Options.
- [ ] Config defaults are applied when empty; no zero-value surprises.
- [ ] All public methods accept `context.Context`.
- [ ] Close/Shutdown is idempotent and documented.
- [ ] No exported global state.
- [ ] Interfaces are small and named by role.
- [ ] Errors are wrapped and identifiable.
- [ ] Sync primitives are private.
- [ ] `sync/` vs `dsync/` packages are clearly separated and documented.
- [ ] Tests exist for happy path, error path, context cancellation.
- [ ] Benchmarks for hot paths.
- [ ] Examples compile with `go test -run Example`.

## Anti-patterns to Avoid

- **Constructor does work** – Keep New cheap; start workers with `Start()`.
- **Hidden goroutines** – If you start goroutines, document and provide Stop.
- **Leaking implementation** – Do not export `*sql.DB` or concrete types.
- **Over-generic API** – Avoid `interface{}` and reflection.
- **Config by environment variables only** – Provide struct config, allow env loader separately.

## Example Skeleton

```go
package mylib

type Config struct {
    Timeout time.Duration
}

func DefaultConfig() Config { return Config{Timeout: 5 * time.Second} }

type Option func(*Config)

func WithTimeout(d time.Duration) Option { ... }

type Client struct {
    cfg Config
    // private fields, no exported setters
}

type ClientIFace interface {
    Do(ctx context.Context, in Input) (Output, error)
}

func New(ctx context.Context, deps Deps, opts ...Option) (*Client, error) {
    cfg := DefaultConfig()
    for _, o := range opts { o(&cfg) }
    cfg = validateAndFillDefaults(cfg)
    // deps validated here
    return &Client{cfg: cfg, ...}, nil
}

func (c *Client) Do(ctx context.Context, in Input) (Output, error) { ... }

func (c *Client) Close() error { ... }
```

## Relationship to Clean Architecture

Libraries are typically Infrastructure/Adapter layers. Follow clean architecture layering:
- Domain / Usecase code stays free of library specifics.
- Library defines Ports as Go interfaces.
- Applications provide Adapters.

See `go-clean-architecture` skill for layering conventions: `domain`, `usecase`, `ports`, `repository`, `controller`.

---

This document is a brainstorm. Add real examples from the codebase as they emerge.
