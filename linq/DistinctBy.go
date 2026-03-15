package linq

import "iter"

func DistinctBy[T any, K comparable](
	en IEnumerable[T],
	keySelector KeySelector[T, K],
) *Enumerable[T] {
	return NewEnumerable(func() iter.Seq[T] {
		return func(yield func(T) bool) {
			set := NewHashSet[K]()
			for v := range en.GetIter() {
				key := keySelector(v)
				if set.Contains(key) {
					continue
				}
				set.Add(key)
				if !yield(v) {
					return
				}
			}
		}
	})
}
