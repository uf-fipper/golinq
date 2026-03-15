package linq

import "iter"

func Append[T any](en IEnumerable[T], value T) *Enumerable[T] {
	return NewEnumerable(func() iter.Seq[T] {
		return func(yield func(T) bool) {
			for v := range en.GetIter() {
				if !yield(v) {
					return
				}
			}
			yield(value)
		}
	})
}

func (en *Enumerable[T]) Append(value T) *Enumerable[T] {
	return Append(en, value)
}
