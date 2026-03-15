package linq

import "iter"

func Reverse[T any](en IEnumerable[T]) *Enumerable[T] {
	return NewEnumerable(func() iter.Seq[T] {
		return func(yield func(T) bool) {
			slice := ToSlice[T](en)
			for i := len(slice) - 1; i >= 0; i-- {
				if !yield(slice[i]) {
					return
				}
			}
		}
	})
}

func (en *Enumerable[T]) Reverse() *Enumerable[T] {
	return Reverse(en)
}
