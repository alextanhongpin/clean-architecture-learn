// simple load or create once pattern.
package main

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

func main() {
	o := new(Once)

	ctx := context.Background()
	var wg sync.WaitGroup
	for range 10 {
		wg.Go(func() {
			res, err := o.LoadOrCreate(ctx, "foo", func(ctx context.Context) (any, error) {
				fmt.Println("doing foo")
				time.Sleep(time.Second)
				return "bar", nil
			})
			fmt.Println(res, err)
		})
	}
	wg.Wait()
	fmt.Println("Hello, 世界")
}

type Once struct {
	m sync.Map
}

func (o *Once) LoadOrCreate(ctx context.Context, key string, fn func(context.Context) (any, error)) (any, error) {
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	v, loaded := o.m.LoadOrStore(key, &Task{ctx: ctx})
	t, ok := v.(*Task)
	if !ok {
		panic("invalid type")
	}
	if !loaded {
		t.data, t.err = fn(ctx)
		cancel(errDone)
	}

	<-t.ctx.Done()
	err := context.Cause(t.ctx)
	if errors.Is(err, errDone) {
		return t.data, t.err
	}
	return nil, err
}

var errDone = errors.New("done")

type Task struct {
	ctx  context.Context
	data any
	err  error
}
