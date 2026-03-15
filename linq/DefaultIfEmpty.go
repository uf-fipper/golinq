package linq

import "iter"

func DefaultIfEmpty[T any](en IEnumerable[T], defaultValue T) *Enumerable[T] {
	return NewEnumerable(func() iter.Seq[T] {
		return func(yield func(T) bool) {
			isEmpty := true
			for v := range en.GetIter() {
				isEmpty = false
				if !yield(v) {
					return
				}
			}
			if isEmpty {
				yield(defaultValue)
			}
		}
	})
}
