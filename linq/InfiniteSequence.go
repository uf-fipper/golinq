package linq

import "iter"

func InfiniteSequence[T Integer](start T, step T) *Enumerable[T] {
	return NewEnumerable(func() iter.Seq[T] {
		return func(yield func(T) bool) {
			for i := start; ; i += step {
				if !yield(i) {
					break
				}
			}
		}
	})
}
