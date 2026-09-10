# Constructor should not have context

Sometimes you see this...this is because constructor is created with context to allow context cancelation.
This is also used with `errgroup`. But `errgroup` uses it to coordinate multiple goroutine. If this is just to terminate a single goroutine running in the background, a single channel is simpler.
```go
func New(ctx context ...)
```

Maybe a better way is to use a `chan struct{}`. Using `chan error` is not recommended, as there can be multiple receiver when indicating when to close the channel.


Use a common error, e.g. `var ErrCanceled = errors.New("your-lib: canceled")` to indicate the channel is closed.
