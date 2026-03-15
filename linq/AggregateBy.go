package linq

import "iter"

func AggregateBy[T any, K comparable, TAccumulate any](
	en IEnumerable[T],
	selector func(T) K,
	seedSelector func(K) TAccumulate,
	accumulator func(acc TAccumulate, val T) TAccumulate,
) *Enumerable2[K, TAccumulate] {
	return NewEnumerable2(func() iter.Seq[Tuple2[K, TAccumulate]] {
		return func(yield func(Tuple2[K, TAccumulate]) bool) {
			mp := make(map[K]TAccumulate)
			// keys的顺序
			keys := make([]K, 0)
			for item := range en.GetIter() {
				key := selector(item)
				acc, ok := mp[key]
				if !ok {
					acc = seedSelector(key)
					keys = append(keys, key)
				}
				mp[key] = accumulator(acc, item)
			}
			for _, key := range keys {
				if !yield(ToTuple2(key, mp[key])) {
					return
				}
			}
		}
	})
}
