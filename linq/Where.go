package linq

import "iter"

func Where[T any](en IEnumerable[T], predicate func(T) bool) *Enumerable[T] {
	return NewEnumerable(func() iter.Seq[T] {
		return func(yield func(T) bool) {
			for v := range en.GetIter() {
				if predicate(v) {
					if !yield(v) {
						break
					}
				}
			}
		}
	})
}

func (en *Enumerable[T]) Where(predicate func(T) bool) *Enumerable[T] {
	return Where(en, predicate)
}
