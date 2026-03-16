package linq

import (
	"context"
)

func ToChan[T any](ctx context.Context, en IEnumerable[T]) <-chan T {
	return ToChanWithBuffer(ctx, en, 0)
}

func ToChanWithBuffer[T any](ctx context.Context, en IEnumerable[T], buffer int) <-chan T {
	c := make(chan T, buffer)
	go func() {
		defer close(c)
		for v := range en.GetIter() {
			select {
			case c <- v:
			case <-ctx.Done():
				return
			}
		}
	}()
	return c
}

func (en *Enumerable[T]) ToChan(ctx context.Context) <-chan T {
	return ToChan(ctx, en)
}

func (en *Enumerable[T]) ToChanWithBuffer(ctx context.Context, buffer int) <-chan T {
	return ToChanWithBuffer(ctx, en, buffer)
}
