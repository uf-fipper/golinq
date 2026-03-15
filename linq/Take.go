package linq

import "iter"

func Take[T any](en IEnumerable[T], count int) *Enumerable[T] {
	return NewEnumerable(func() iter.Seq[T] {
		return func(yield func(T) bool) {
			for v := range en.GetIter() {
				if count <= 0 {
					break
				}
				if !yield(v) {
					break
				}
				count--
			}
		}
	})
}

func (en *Enumerable[T]) Take(count int) *Enumerable[T] {
	return Take(en, count)
}
