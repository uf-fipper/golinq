package linq

import "iter"

func Prepend[T any](en IEnumerable[T], value T) *Enumerable[T] {
	return NewEnumerable(func() iter.Seq[T] {
		return func(yield func(T) bool) {
			if !yield(value) {
				return
			}
			for v := range en.GetIter() {
				if !yield(v) {
					return
				}
			}
		}
	})
}

func (en *Enumerable[T]) Prepend(value T) *Enumerable[T] {
	return Prepend(en, value)
}
