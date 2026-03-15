package linq

import "iter"

func CountBy[T any, K comparable](
	en IEnumerable[T],
	keySelector KeySelector[T, K],
) *Enumerable2[K, int] {
	return NewEnumerable2(func() iter.Seq[Tuple2[K, int]] {
		return func(yield func(Tuple2[K, int]) bool) {
			result := make(map[K]int)
			keys := make([]K, 0)
			for v := range en.GetIter() {
				key := keySelector(v)
				if _, ok := result[key]; !ok {
					keys = append(keys, key)
				}
				result[key]++
			}
			for _, k := range keys {
				v := result[k]
				if !yield(ToTuple2(k, v)) {
					return
				}
			}
		}
	})
}
