package linq

import "iter"

func Repeat[T any](value T, count int) *Enumerable[T] {
	return NewEnumerable(func() iter.Seq[T] {
		return func(yield func(T) bool) {
			for range count {
				if !yield(value) {
					return
				}
			}
		}
	})
}
