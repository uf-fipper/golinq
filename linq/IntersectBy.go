package linq

import "iter"

// 交集，同时存在于两个集合中的元素
func IntersectBy[T any, K comparable](
	en1, en2 IEnumerable[T],
	keySelector KeySelector[T, K],
) *Enumerable[T] {
	return NewEnumerable(func() iter.Seq[T] {
		return func(yield func(T) bool) {
			set := ToHashSet(NewEnumerable(en1.GetIter), keySelector)
			for v := range en2.GetIter() {
				key := keySelector(v)
				if set.Contains(key) {
					if !yield(v) {
						return
					}
				}
			}
		}
	})
}
