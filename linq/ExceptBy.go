package linq

import "iter"

// 差集，只存在于 en1 中，但不存在于 en2 中
func ExceptBy[T any, K comparable](
	en1, en2 IEnumerable[T],
	keySelector KeySelector[T, K],
) *Enumerable[T] {
	return NewEnumerable(func() iter.Seq[T] {
		return func(yield func(T) bool) {
			set := ToHashSet(NewEnumerable(en2.GetIter), keySelector)
			for v := range en1.GetIter() {
				key := keySelector(v)
				if !set.Contains(key) {
					if !yield(v) {
						return
					}
				}
			}
		}
	})
}
