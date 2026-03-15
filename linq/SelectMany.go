package linq

import "iter"

func SelectMany[T any, U any](
	en IEnumerable[T],
	selector func(v T) IEnumerable[U],
) *Enumerable[U] {
	return NewEnumerable(func() iter.Seq[U] {
		return func(yield func(U) bool) {
			for v := range en.GetIter() {
				for u := range selector(v).GetIter() {
					if !yield(u) {
						return
					}
				}
			}
		}
	})
}
