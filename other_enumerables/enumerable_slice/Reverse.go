package enumerableslice

import (
	"iter"

	"github.com/uf-fipper/golinq/linq"
)

func (en *EnumerableSlice[T]) Reverse() *linq.Enumerable[T] {
	return linq.NewEnumerable(func() iter.Seq[T] {
		return func(yield func(T) bool) {
			for i := len(en.slice) - 1; i >= 0; i-- {
				if !yield(en.slice[i]) {
					return
				}
			}
		}
	})
}
