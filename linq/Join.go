package linq

import "iter"

func Join[TOuter any, TInner any, TKey comparable, TResult any](
	en1 IEnumerable[TOuter],
	en2 IEnumerable[TInner],
	keySelector1 func(item TOuter) TKey,
	keySelector2 func(item TInner) TKey,
	resultSelector func(TOuter, TInner) TResult,
) *Enumerable[TResult] {
	return NewEnumerable(func() iter.Seq[TResult] {
		return func(yield func(TResult) bool) {
			lookup := GroupBy(en2, keySelector2, GetSelf).ToLookup()
			for v1 := range en1.GetIter() {
				key := keySelector1(v1)
				g, ok := lookup.GetGrouping(key)
				if !ok {
					continue
				}
				for v2 := range g.GetIter() {
					if !yield(resultSelector(v1, v2)) {
						return
					}
				}
			}
		}
	})
}
