package linq

import "iter"

func Select[T1 any, T2 any](en IEnumerable[T1], selector func(T1) T2) *Enumerable[T2] {
	return NewEnumerable(func() iter.Seq[T2] {
		return func(yield func(T2) bool) {
			for v := range en.GetIter() {
				v2 := selector(v)
				if !yield(v2) {
					return
				}
			}
		}
	})
}

func (en *Enumerable[T]) SelectToSelf(selector func(T) T) *Enumerable[T] {
	return Select(en, selector)
}
